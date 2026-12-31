package nfsv4_test

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/buildbarn/go-xdr/pkg/protocols/nfsv4"
	"github.com/buildbarn/go-xdr/pkg/protocols/rpcv2"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

// program is a simple implementation of NFSv4 that uses the same kind
// of calls as a real one.
type program struct {
	file []byte
}

func (program) NfsV4Nfsproc4Null(ctx context.Context) error { return nil }

func (p *program) NfsV4Nfsproc4Compound(ctx context.Context, arguments nfsv4.Compound4args, w nfsv4.Compound4resWriter) error {
	w.Tag(arguments.Tag)
	results := w.AfterTag().Resarray()
	status := nfsv4.NFS4_OK
	for status == nfsv4.NFS4_OK {
		op, ok := arguments.Argarray.Next()
		if !ok {
			break
		}
		switch op.GetArgop() {
		case nfsv4.OP_SEQUENCE:
			args, _ := op.AsOP_SEQUENCE()
			results.Add().OP_SEQUENCE().NFS4_OK(nfsv4.Sequence4resok{
				SrSessionid:  args.SaSessionid,
				SrSequenceid: args.SaSequenceid,
			})
		case nfsv4.OP_PUTFH:
			results.Add().OP_PUTFH(nfsv4.Putfh4res{})
		case nfsv4.OP_GETATTR:
			args, _ := op.AsOP_GETATTR()
			attributes := results.Add().OP_GETATTR().NFS4_OK().ObjAttributes()
			mask := attributes.Attrmask()
			for i := range args.AttrRequest.Len() {
				mask.Add(args.AttrRequest.At(i))
			}
			values := attributes.AfterAttrmask()
			e := values.BeginAttrVals()
			nfsv4.EncodeLength4(e, uint64(len(p.file)))
			values.EndAttrVals()
		case nfsv4.OP_READ:
			args, _ := op.AsOP_READ()
			result := results.Add().OP_READ()
			resok := result.NFS4_OK()
			b := resok.DataBuffer(int(args.Count))
			if args.Offset > uint64(len(p.file)) {
				// Discards the successful result.
				status = nfsv4.NFS4ERR_INVAL
				result.Default(status)
				break
			}
			n := copy(b, p.file[args.Offset:])
			resok.SetEof(true)
			resok.CommitData(n)
		case nfsv4.OP_READDIR:
			reply := results.Add().OP_READDIR().NFS4_OK().Reply()
			list := reply.Entries()
			for i, name := range []string{"a", "bc"} {
				entry := list.Add()
				entry.SetCookie(uint64(i))
				entry.Name([]byte(name))
				attributes := entry.AfterName().Attrs()
				attributes.Attrmask()
				attributes.AfterAttrmask().AttrVals(nil)
			}
			// An entry that turned out not to fit.
			mark := list.Mark()
			list.Add().Name([]byte("removed"))
			list.Rewind(mark)
			list.End()
			reply.AfterEntries().SetEof(true)
		}
	}
	w.SetStatus(status)
	return nil
}

var testFile = bytes.Repeat([]byte("Hello"), 20000)

// newCompound creates a request that starts with operations SEQUENCE and
// PUTFH, optionally followed by others.
func newCompound(writeOperations func(operations nfsv4.NfsArgop4ArrayWriter)) []byte {
	var e wire.Encoder
	w := nfsv4.NewCompound4argsWriter(&e)
	w.Tag([]byte("tag"))
	remainder := w.AfterTag()
	remainder.SetMinorversion(1)
	operations := remainder.Argarray()
	operations.Add().OP_SEQUENCE(nfsv4.Sequence4args{SaSequenceid: 7})
	operations.Add().OP_PUTFH().Object([]byte("12345678"))
	if writeOperations != nil {
		writeOperations(operations)
	}
	return e.Bytes()
}

func TestService(t *testing.T) {
	service := nfsv4.NewNfs4ProgramService(&program{file: testFile})
	requireResults := func(t *testing.T, status nfsv4.Nfsstat4, writeResults func(results nfsv4.NfsResop4ArrayWriter), parameters []byte) {
		var expected, actual wire.Encoder
		expected.Uint32(uint32(rpcv2.SUCCESS))
		w := nfsv4.NewCompound4resWriter(&expected)
		w.SetStatus(status)
		w.Tag([]byte("tag"))
		results := w.AfterTag().Resarray()
		results.Add().OP_SEQUENCE().NFS4_OK(nfsv4.Sequence4resok{SrSequenceid: 7})
		results.Add().OP_PUTFH(nfsv4.Putfh4res{})
		writeResults(results)

		require.NoError(t, service(context.Background(), 4, 1, parameters, &actual))
		require.Equal(t, expected.Bytes(), actual.Bytes())
	}

	t.Run("Success", func(t *testing.T) {
		requireResults(t, nfsv4.NFS4_OK, func(results nfsv4.NfsResop4ArrayWriter) {
			results.Add().OP_READ().NFS4_OK().WriteValue(nfsv4.Read4resok{Eof: true, Data: testFile[len(testFile)-3:]})

			reply := results.Add().OP_READDIR().NFS4_OK().Reply()
			entries := reply.Entries()
			for i, name := range []string{"a", "bc"} {
				entry := entries.Add()
				entry.SetCookie(uint64(i))
				entry.Name([]byte(name))
				attributes := entry.AfterName().Attrs()
				attributes.Attrmask()
				attributes.AfterAttrmask().AttrVals(nil)
			}
			entries.End()
			reply.AfterEntries().SetEof(true)

			attributes := results.Add().OP_GETATTR().NFS4_OK().ObjAttributes()
			attributes.Attrmask().Add(1 << nfsv4.FATTR4_SIZE)
			attributes.AfterAttrmask().AttrVals([]byte{0, 0, 0, 0, 0, 1, 0x86, 0xa0})
		}, newCompound(func(operations nfsv4.NfsArgop4ArrayWriter) {
			operations.Add().OP_READ(nfsv4.Read4args{Offset: uint64(len(testFile) - 3), Count: 1000})
			writeReaddir(operations)
			writeGetattr(operations)
		}))
	})

	t.Run("PartialResultReplaced", func(t *testing.T) {
		requireResults(t, nfsv4.NFS4ERR_INVAL, func(results nfsv4.NfsResop4ArrayWriter) {
			results.Add().OP_READ().Default(nfsv4.NFS4ERR_INVAL)
		}, newCompound(func(operations nfsv4.NfsArgop4ArrayWriter) {
			operations.Add().OP_READ(nfsv4.Read4args{Offset: 1 << 40, Count: 1000})
			writeReaddir(operations)
		}))
	})

	t.Run("Void", func(t *testing.T) {
		var e wire.Encoder
		require.NoError(t, service(context.Background(), 4, 0, nil, &e))
		require.Equal(t, []byte{0, 0, 0, 0}, e.Bytes())
	})

	t.Run("ProgramError", func(t *testing.T) {
		service := nfsv4.NewNfs4ProgramService(&brokenProgram{err: io.ErrNoProgress})
		require.Equal(t, io.ErrNoProgress, service(context.Background(), 4, 1, newCompound(nil), &wire.Encoder{}))
	})

	t.Run("UnknownVersionOrProcedure", func(t *testing.T) {
		var e wire.Encoder
		require.NoError(t, service(context.Background(), 5, 1, nil, &e))
		require.Equal(t, []byte{0, 0, 0, 2, 0, 0, 0, 4, 0, 0, 0, 4}, e.Bytes())
		e.Reset()
		require.NoError(t, service(context.Background(), 4, 2, nil, &e))
		require.Equal(t, []byte{0, 0, 0, 3}, e.Bytes())
	})

	t.Run("MalformedArguments", func(t *testing.T) {
		parameters := newCompound(nil)
		err := service(context.Background(), 4, 1, parameters[:len(parameters)-1], &wire.Encoder{})
		require.Equal(t, io.ErrUnexpectedEOF, err)
	})
}

// brokenProgram returns an error, or fails to write some of its results.
type brokenProgram struct {
	program
	write func(w nfsv4.Compound4resWriter)
	err   error
}

func (p *brokenProgram) NfsV4Nfsproc4Compound(ctx context.Context, arguments nfsv4.Compound4args, w nfsv4.Compound4resWriter) error {
	if p.err == nil {
		p.write(w)
	}
	return p.err
}

func TestArrayCopying(t *testing.T) {
	// Write some results, and preserve a copy of them. This is what
	// servers may do to implement reply caching.
	var original, cache, replay wire.Encoder
	results := nfsv4.NewCompound4resWriter(&original).AfterTag().Resarray()
	require.Equal(t, 0, results.Elements().Len())
	results.Add().OP_PUTFH(nfsv4.Putfh4res{})
	results.Add().OP_GETFH().NFS4_OK().Object([]byte("handle"))
	require.Equal(t, 2, results.Elements().Len())
	cached := nfsv4.NewCompound4resWriter(&cache).AfterTag().Resarray()
	cached.AddAll(results.Elements())
	require.Equal(t, original.Bytes(), cache.Bytes())

	// Append part of the copied results to another array.
	elements := cached.Elements()
	first, ok := elements.Next()
	require.True(t, ok)
	require.Equal(t, nfsv4.OP_PUTFH, first.GetResop())
	replayed := nfsv4.NewCompound4resWriter(&replay).AfterTag().Resarray()
	replayed.Add().OP_SAVEFH(nfsv4.Savefh4res{})
	replayed.AddAll(elements)
	replayed.Add().OP_RESTOREFH(nfsv4.Restorefh4res{})

	elements = replayed.Elements()
	require.Equal(t, 3, elements.Len())
	for _, expected := range []nfsv4.NfsOpnum4{nfsv4.OP_SAVEFH, nfsv4.OP_GETFH, nfsv4.OP_RESTOREFH} {
		element, ok := elements.Next()
		require.True(t, ok)
		require.Equal(t, expected, element.GetResop())
		if res, ok := element.AsOP_GETFH(); ok {
			resok, ok := res.AsNFS4_OK()
			require.True(t, ok)
			require.Equal(t, "handle", string(resok.Object))
		}
	}
	_, ok = elements.Next()
	require.False(t, ok)
}

func TestServiceIncompleteReturnValue(t *testing.T) {
	for name, write := range map[string]func(w nfsv4.Compound4resWriter){
		"Nothing":    func(w nfsv4.Compound4resWriter) {},
		"NoResults":  func(w nfsv4.Compound4resWriter) { w.Tag(nil) },
		"NoUnionArm": func(w nfsv4.Compound4resWriter) { w.Tag(nil); w.AfterTag().Resarray().Add() },
		"NoReadData": func(w nfsv4.Compound4resWriter) { w.Tag(nil); w.AfterTag().Resarray().Add().OP_READ().NFS4_OK() },
		"WrongMethod": func(w nfsv4.Compound4resWriter) {
			w.Tag(nil)
			w.AfterTag().Resarray().Add().OP_READ().Default(nfsv4.NFS4_OK)
		},
	} {
		t.Run(name, func(t *testing.T) {
			service := nfsv4.NewNfs4ProgramService(&brokenProgram{write: write})
			err := service(context.Background(), 4, 1, newCompound(nil), &wire.Encoder{})
			require.ErrorContains(t, err, "malformed return value")
		})
	}
}

func writeGetattr(operations nfsv4.NfsArgop4ArrayWriter) {
	operations.Add().OP_GETATTR().AttrRequest().Add(1 << nfsv4.FATTR4_SIZE)
}

func writeRead(operations nfsv4.NfsArgop4ArrayWriter) {
	operations.Add().OP_READ(nfsv4.Read4args{Count: 32768})
}

func writeReaddir(operations nfsv4.NfsArgop4ArrayWriter) {
	operations.Add().OP_READDIR().AttrRequest()
}

var benchmarkCases = map[string][]byte{
	"GETATTR": newCompound(writeGetattr),
	"READ":    newCompound(writeRead),
	"READDIR": newCompound(writeReaddir),
}

func TestServiceDoesNotAllocate(t *testing.T) {
	service := nfsv4.NewNfs4ProgramService(&program{file: testFile})
	for name, parameters := range benchmarkCases {
		t.Run(name, func(t *testing.T) {
			var e wire.Encoder
			require.Zero(t, testing.AllocsPerRun(100, func() {
				e.Reset()
				if err := service(context.Background(), 4, 1, parameters, &e); err != nil {
					panic(err)
				}
			}))
		})
	}
}

func BenchmarkService(b *testing.B) {
	service := nfsv4.NewNfs4ProgramService(&program{file: testFile})
	for name, parameters := range benchmarkCases {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			var e wire.Encoder
			for b.Loop() {
				e.Reset()
				if err := service(context.Background(), 4, 1, parameters, &e); err != nil {
					panic(err)
				}
			}
		})
	}
}
