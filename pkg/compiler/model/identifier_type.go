package model

import (
	"io"
	"math/big"
)

type identifierType struct {
	identifier string
}

// NewIdentifierType creates a type that corresponds to an identifier.
// It merely forwards all methods to the underlying type of that
// identifier after resolving it. This can be used to simply alias
// types, or to compose them:
//
//	typedef int t1;
//	        ^^^ IntType
//	typedef t1 t2;
//	        ^^ NewIdentifierType("t1")
func NewIdentifierType(identifier string) Type {
	return &identifierType{
		identifier: identifier,
	}
}

func (t *identifierType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	_, tNext, err := r.ResolveType(t.identifier)
	if err != nil {
		return nil, err
	}
	return tNext.getEmittingValueVisitor(w, r)
}

func (t *identifierType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	_, tNext, err := r.ResolveType(t.identifier)
	if err != nil {
		return nil, err
	}
	return tNext.getFixedEncodedSizeBytes(r)
}
