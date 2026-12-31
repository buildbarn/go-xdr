package rfc4506_test

import (
	"bytes"
	"testing"

	"github.com/buildbarn/go-xdr/pkg/compiler/tests/rfc4506"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func TestEggs(t *testing.T) {
	eggs := rfc4506.Eggs{
		Fresheggs1: rfc4506.Eggbox{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		Fresheggs2: [rfc4506.DOZEN]rfc4506.Egg{-1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 13},
	}
	expected := []byte{
		0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 4,
		0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0, 7, 0, 0, 0, 8,
		0, 0, 0, 9, 0, 0, 0, 10, 0, 0, 0, 11, 0, 0, 0, 12,
		0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 13,
	}

	e := wire.NewEncoder(nil)
	rfc4506.EncodeEggs(e, eggs)
	require.Equal(t, expected, e.Bytes())

	d := wire.NewDecoder(expected)
	require.Equal(t, eggs, rfc4506.DecodeEggs(&d))
	require.NoError(t, d.Finish())

	for n := range expected {
		d := wire.NewDecoder(expected[:n])
		rfc4506.DecodeEggs(&d)
		require.Error(t, d.Err())
	}
}

func TestStringlist1(t *testing.T) {
	// Linked list using optional data.
	e := wire.NewEncoder(nil)
	w := rfc4506.NewStringlist1Writer(e)
	w.Add().Item([]byte("a"))
	w.Add().Item([]byte("b"))
	w.End()
	require.Equal(t, []byte{
		0, 0, 0, 1, 0, 0, 0, 1, 'a', 0, 0, 0,
		0, 0, 0, 1, 0, 0, 0, 1, 'b', 0, 0, 0,
		0, 0, 0, 0,
	}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	list := rfc4506.DecodeStringlist1(&d)
	require.NoError(t, d.Finish())
	for _, expected := range []string{"a", "b"} {
		entry, ok := list.Next()
		require.True(t, ok)
		require.Equal(t, expected, string(entry.Item))
	}
	_, ok := list.Next()
	require.False(t, ok)
}

func TestStringlist2(t *testing.T) {
	// Recursive union with an anonymous struct.
	e := wire.NewEncoder(nil)
	element := rfc4506.NewStringlist2Writer(e).TRUE()
	element.Item([]byte("a"))
	element.AfterItem().Next().FALSE()
	require.Equal(t, []byte{0, 0, 0, 1, 0, 0, 0, 1, 'a', 0, 0, 0, 0, 0, 0, 0}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	list := rfc4506.DecodeStringlist2(&d)
	require.NoError(t, d.Finish())
	entry, ok := list.AsTRUE()
	require.True(t, ok)
	require.Equal(t, "a", string(entry.Item))
	require.False(t, entry.Next.GetOpted())
}

func TestStringlist3(t *testing.T) {
	// Recursive array with a maximum length.
	e := wire.NewEncoder(nil)
	list := rfc4506.NewStringlist3Writer(e)
	entry := list.Add()
	entry.Item([]byte("a"))
	entry.AfterItem().Next()
	require.Equal(t, []byte{0, 0, 0, 1, 0, 0, 0, 1, 'a', 0, 0, 0, 0, 0, 0, 0}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	array := rfc4506.DecodeStringlist3(&d)
	require.NoError(t, d.Finish())
	require.Equal(t, 1, array.Len())
	decodedEntry, ok := array.Next()
	require.True(t, ok)
	require.Equal(t, "a", string(decodedEntry.Item))
	require.Equal(t, 0, decodedEntry.Next.Len())
	require.Equal(t, 0, array.Len())

	entry = list.Add()
	entry.Item([]byte("b"))
	entry.AfterItem().Next()
	d = wire.NewDecoder(e.Bytes())
	rfc4506.DecodeStringlist3(&d)
	require.ErrorContains(t, d.Err(), "length 2 exceeds maximum of 1")
}

func TestRFC4506Chapter7(t *testing.T) {
	// Example taken from RFC 4506, chapter 7.
	expected := []byte{
		0x00, 0x00, 0x00, 0x09, // length of filename = 9
		0x73, 0x69, 0x6c, 0x6c, // filename characters
		0x79, 0x70, 0x72, 0x6f, // ... and more characters ...
		0x67, 0x00, 0x00, 0x00, // ... and 3 zero-bytes of fill
		0x00, 0x00, 0x00, 0x02, // filekind is EXEC = 2
		0x00, 0x00, 0x00, 0x04, // length of interpretor = 4
		0x6c, 0x69, 0x73, 0x70, // interpretor characters
		0x00, 0x00, 0x00, 0x04, // length of owner = 4
		0x6a, 0x6f, 0x68, 0x6e, // owner characters
		0x00, 0x00, 0x00, 0x06, // length of file data = 6
		0x28, 0x71, 0x75, 0x69, // file data bytes ...
		0x74, 0x29, 0x00, 0x00, // ... and 2 zero-bytes of fill
	}

	t.Run("Encode", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		file := rfc4506.NewFileWriter(e)
		file.Filename([]byte("sillyprog"))
		afterFilename := file.AfterFilename()
		afterFilename.Type().EXEC([]byte("lisp"))
		afterType := afterFilename.AfterType()
		afterType.Owner([]byte("john"))
		afterType.AfterOwner().Data([]byte("(quit)"))
		require.Equal(t, expected, e.Bytes())
	})

	t.Run("EncodeOverwrite", func(t *testing.T) {
		// Writing a field repeatedly should cause the last
		// value to be used.
		e := wire.NewEncoder(nil)
		file := rfc4506.NewFileWriter(e)
		file.Filename([]byte("some other filename"))
		file.Filename([]byte("sillyprog"))
		afterFilename := file.AfterFilename()
		afterFilename.Type().DATA([]byte("creator"))
		filetype := afterFilename.Type()
		filetype.TEXT()
		filetype.EXEC([]byte("lisp"))
		afterType := afterFilename.AfterType()
		afterType.Owner([]byte("someone else"))
		afterType.Owner([]byte("john"))
		afterOwner := afterType.AfterOwner()
		afterOwner.Data([]byte("some other data"))
		afterOwner.Data([]byte("(quit)"))
		require.Equal(t, expected, e.Bytes())
	})

	t.Run("EncodeInPlace", func(t *testing.T) {
		// Opaque data may also be written into the buffer
		// directly, if its size is not known up front.
		for name, writeData := range map[string]func(w rfc4506.FileAfterOwnerWriter){
			"DataBuffer": func(w rfc4506.FileAfterOwnerWriter) {
				w.Data([]byte("some other data"))
				w.CommitData(copy(w.DataBuffer(100), "(quit)"))
			},
			"BeginData": func(w rfc4506.FileAfterOwnerWriter) {
				w.Data([]byte("some other data"))
				copy(w.BeginData().Reserve(6), "(quit)")
				w.EndData()
			},
		} {
			t.Run(name, func(t *testing.T) {
				e := wire.NewEncoder(nil)
				file := rfc4506.NewFileWriter(e)
				file.Filename([]byte("sillyprog"))
				afterFilename := file.AfterFilename()
				afterFilename.Type().EXEC([]byte("lisp"))
				afterType := afterFilename.AfterType()
				afterType.Owner([]byte("john"))
				writeData(afterType.AfterOwner())
				require.Equal(t, expected, e.Bytes())
			})
		}
	})

	t.Run("Decode", func(t *testing.T) {
		d := wire.NewDecoder(expected)
		file := rfc4506.DecodeFile(&d)
		require.NoError(t, d.Finish())
		require.Equal(t, "sillyprog", string(file.Filename))
		interpretor, ok := file.Type.AsEXEC()
		require.True(t, ok)
		require.Equal(t, "lisp", string(interpretor))
		require.Equal(t, "john", string(file.Owner))
		require.Equal(t, "(quit)", string(file.Data))
	})

	t.Run("DecodeTruncated", func(t *testing.T) {
		for n := range expected {
			d := wire.NewDecoder(expected[:n])
			rfc4506.DecodeFile(&d)
			require.Error(t, d.Err())
		}
	})

	t.Run("DecodeCorrupted", func(t *testing.T) {
		for name, tc := range map[string]struct {
			offset int
			value  byte
			err    string
		}{
			"FilenamePadding":     {15, 1, "padding contains non-zero values"},
			"FilenameASCII":       {4, 0x80, "string contains non-ASCII characters"},
			"FilenameLength":      {2, 1, "length 265 exceeds maximum of 255"},
			"UnknownDiscriminant": {19, 3, "discriminant of filetype has unknown value 3"},
			"InterpretorLength":   {22, 1, "length 260 exceeds maximum of 255"},
			"OwnerLength":         {31, 33, "length 33 exceeds maximum of 32"},
			"DataLength":          {37, 1, "length 65542 exceeds maximum of 65535"},
			"DataPadding":         {46, 1, "padding contains non-zero values"},
		} {
			t.Run(name, func(t *testing.T) {
				corrupted := bytes.Clone(expected)
				corrupted[tc.offset] = tc.value
				d := wire.NewDecoder(corrupted)
				rfc4506.DecodeFile(&d)
				require.EqualError(t, d.Err(), tc.err)
			})
		}
	})
}

type filetypeVisitor struct {
	calls []string
}

func (v *filetypeVisitor) TEXT()         { v.calls = append(v.calls, "TEXT") }
func (v *filetypeVisitor) DATA(a []byte) { v.calls = append(v.calls, "DATA "+string(a)) }
func (v *filetypeVisitor) EXEC(a []byte) { v.calls = append(v.calls, "EXEC "+string(a)) }

func TestFiletype(t *testing.T) {
	for name, tc := range map[string]struct {
		write    func(w rfc4506.FiletypeWriter)
		expected []byte
		kind     rfc4506.Filekind
		call     string
	}{
		"TEXT": {
			write:    func(w rfc4506.FiletypeWriter) { w.TEXT() },
			expected: []byte{0, 0, 0, 0},
			kind:     rfc4506.TEXT,
			call:     "TEXT",
		},
		"DATA": {
			write:    func(w rfc4506.FiletypeWriter) { w.DATA([]byte("x")) },
			expected: []byte{0, 0, 0, 1, 0, 0, 0, 1, 'x', 0, 0, 0},
			kind:     rfc4506.DATA,
			call:     "DATA x",
		},
		"EXEC": {
			write:    func(w rfc4506.FiletypeWriter) { w.EXEC([]byte("lisp")) },
			expected: []byte{0, 0, 0, 2, 0, 0, 0, 4, 'l', 'i', 's', 'p'},
			kind:     rfc4506.EXEC,
			call:     "EXEC lisp",
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := wire.NewEncoder(nil)
			tc.write(rfc4506.NewFiletypeWriter(e))
			require.Equal(t, tc.expected, e.Bytes())

			d := wire.NewDecoder(tc.expected)
			filetype := rfc4506.DecodeFiletype(&d)
			require.NoError(t, d.Finish())
			require.Equal(t, tc.kind, filetype.GetKind())
			var visitor filetypeVisitor
			filetype.Visit(&visitor)
			require.Equal(t, []string{tc.call}, visitor.calls)
		})
	}
}
