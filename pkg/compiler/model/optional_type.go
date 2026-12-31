package model

import (
	"errors"
	"io"
	"math/big"
)

type optionalType struct {
	base Type
}

// NewOptionalType creates an optional-data type as described in RFC
// 4506, section 4.19. It translates to a struct in Go
// that provides access to the value, or to the elements of a linked list.
func NewOptionalType(base Type) Type {
	return &optionalType{
		base: base,
	}
}

func (t *optionalType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Optional constants are not supported")
}

func (t *optionalType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return nil, nil
}
