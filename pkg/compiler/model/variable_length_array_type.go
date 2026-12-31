package model

import (
	"errors"
	"io"
	"math/big"
)

type variableLengthArrayType struct {
	base                Type
	maximumSizeElements Value
}

// NewVariableLengthArrayType creates a type that corresponds to a
// variable-length array, as described in RFC 4506, section 4.13. It
// translates to a struct in Go that can be used to iterate over its
// elements.
func NewVariableLengthArrayType(base Type, maximumSizeElements Value) Type {
	return &variableLengthArrayType{
		base:                base,
		maximumSizeElements: maximumSizeElements,
	}
}

func (t *variableLengthArrayType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Array constants are not supported")
}

func (t *variableLengthArrayType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return nil, nil
}
