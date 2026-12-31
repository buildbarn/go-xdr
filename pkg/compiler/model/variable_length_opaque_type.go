package model

import (
	"errors"
	"io"
	"math/big"
)

type variableLengthOpaqueType struct {
	maximumSizeBytes Value
}

// NewVariableLengthOpaqueType creates a variable-length opaque data
// type, as described in RFC 4506, section 4.10. It translates to a byte
// slice in Go.
func NewVariableLengthOpaqueType(maximumSizeBytes Value) Type {
	return &variableLengthOpaqueType{
		maximumSizeBytes: maximumSizeBytes,
	}
}

func (t *variableLengthOpaqueType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Opaque constants are not supported")
}

func (t *variableLengthOpaqueType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return nil, nil
}
