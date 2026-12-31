package model

import (
	"errors"
	"io"
	"math/big"
)

type fixedLengthArrayType struct {
	specifier    Type
	sizeElements Value
}

// NewFixedLengthArrayType creates a type that corresponds to a
// fixed-length array, as described in RFC 4506, section 4.12. It
// translates to a fixed-length array in Go.
func NewFixedLengthArrayType(specifier Type, sizeElements Value) Type {
	return &fixedLengthArrayType{
		specifier:    specifier,
		sizeElements: sizeElements,
	}
}

func (t *fixedLengthArrayType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Array constants are not supported")
}

func (t *fixedLengthArrayType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	elementSizeBytes, err := t.specifier.getFixedEncodedSizeBytes(r)
	if err != nil || elementSizeBytes == nil {
		return elementSizeBytes, err
	}
	vv := newConstantResolvingValueVisitor(r)
	if err := t.sizeElements.visit(vv); err != nil {
		return nil, err
	}
	var size big.Int
	return size.Mul(elementSizeBytes, vv.constant), nil
}
