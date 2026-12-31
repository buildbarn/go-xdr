package rpcserver

import (
	"context"

	"github.com/buildbarn/go-xdr/pkg/protocols/rpcv2"
)

// Authenticator of requests against an RPC server.
//
// The credentials and verifier, including their bodies, are only valid
// until the request completes. They must be cloned if they need to be
// preserved. The body of the returned verifier is copied into the reply
// immediately, meaning that it may refer to them.
type Authenticator interface {
	Authenticate(ctx context.Context, credentials, verifier *rpcv2.OpaqueAuth) (context.Context, rpcv2.OpaqueAuth, rpcv2.AuthStat)
}
