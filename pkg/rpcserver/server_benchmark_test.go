package rpcserver_test

import (
	"context"
	"io"
	"testing"

	"github.com/buildbarn/go-xdr/pkg/protocols/nfsv4"
	"github.com/buildbarn/go-xdr/pkg/rpcserver"
	"github.com/buildbarn/go-xdr/pkg/wire"
)

const benchmarkReadSizeBytes = 32768

// readProgram returns data for every READ operation in the request.
type readProgram struct{}

func (readProgram) NfsV4Nfsproc4Null(ctx context.Context) error { return nil }

func (readProgram) NfsV4Nfsproc4Compound(ctx context.Context, arguments nfsv4.Compound4args, w nfsv4.Compound4resWriter) error {
	w.Tag(arguments.Tag)
	results := w.AfterTag().Resarray()
	for {
		op, ok := arguments.Argarray.Next()
		if !ok {
			return nil
		}
		args, _ := op.AsOP_READ()
		resok := results.Add().OP_READ().NFS4_OK()
		clear(resok.DataBuffer(int(args.Count)))
		resok.CommitData(int(args.Count))
	}
}

// repeatingReader returns the same request a fixed number of times. The
// next request is only returned once the previous one has been answered,
// like a client that does not pipeline requests.
type repeatingReader struct {
	request  []byte
	count    int
	answered chan struct{}
}

func (r *repeatingReader) Read(p []byte) (int, error) {
	<-r.answered
	if r.count == 0 {
		return 0, io.EOF
	}
	r.count--
	return copy(p, r.request), nil
}

func (r *repeatingReader) Write(p []byte) (int, error) {
	r.answered <- struct{}{}
	return len(p), nil
}

func newBenchmarkServer() *rpcserver.Server {
	return rpcserver.NewServer(map[uint32]rpcserver.Service{
		nfsv4.NFS4_PROGRAM_PROGRAM_NUMBER: nfsv4.NewNfs4ProgramService(readProgram{}),
	}, rpcserver.AllowAuthenticator, 1<<20)
}

func writeReadCompound(e *wire.Encoder) {
	w := nfsv4.NewCompound4argsWriter(e)
	w.Tag(nil)
	w.AfterTag().Argarray().Add().OP_READ(nfsv4.Read4args{Count: benchmarkReadSizeBytes})
}

func BenchmarkServer(b *testing.B) {
	server := newBenchmarkServer()
	for name, writeArguments := range map[string]func(e *wire.Encoder){
		"Empty": writeCompound("tag", 0),
		"Read":  writeReadCompound,
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			rw := &repeatingReader{
				request:  newCall(1, 1, writeArguments, 1<<20),
				count:    b.N,
				answered: make(chan struct{}, 1),
			}
			rw.answered <- struct{}{}
			b.ResetTimer()
			if err := server.HandleConnection(rw, rw); err != nil {
				b.Fatal(err)
			}
		})
	}
}
