package model

import (
	"errors"
	"io"
	"math/big"
)

type structType struct {
	declarations []NamedDeclaration
}

// NewStructType creates a structure type, as described in RFC 4506,
// section 4.14. It translates to a struct in Go.
func NewStructType(declarations []NamedDeclaration) Type {
	return &structType{
		declarations: declarations,
	}
}

func (t *structType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Struct constants are not supported")
}

func (t *structType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	var total big.Int
	for _, nd := range t.declarations {
		size, err := nd.declarationType.getFixedEncodedSizeBytes(r)
		if err != nil || size == nil {
			return nil, err
		}
		total.Add(&total, size)
	}
	return &total, nil
}
