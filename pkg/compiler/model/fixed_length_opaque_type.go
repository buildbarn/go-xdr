package model

import (
	"errors"
	"io"
	"math/big"
)

type fixedLengthOpaqueType struct {
	sizeBytes Value
}

// NewFixedLengthOpaqueType creates a fixed-length opaque data type, as
// described in RFC 4506, section 4.9. It translates to a fixed-length byte
// array in Go.
func NewFixedLengthOpaqueType(sizeBytes Value) Type {
	return &fixedLengthOpaqueType{
		sizeBytes: sizeBytes,
	}
}

func (t *fixedLengthOpaqueType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Opaque constants are not supported")
}

var paddingMask = big.NewInt(0x3)

func (t *fixedLengthOpaqueType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	vv := newConstantResolvingValueVisitor(r)
	if err := t.sizeBytes.visit(vv); err != nil {
		return nil, err
	}
	var withPadding big.Int
	withPadding.Add(vv.constant, paddingMask)
	return withPadding.AndNot(&withPadding, paddingMask), nil
}
