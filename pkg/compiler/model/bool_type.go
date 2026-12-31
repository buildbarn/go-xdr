package model

import (
	"errors"
	"io"
	"math/big"
)

type emittingBoolValueVisitor struct {
	w io.StringWriter
}

func (vv *emittingBoolValueVisitor) visitConstant(constant *big.Int) error {
	return errors.New("Booleans can only be compared against identifiers FALSE and TRUE")
}

func (vv *emittingBoolValueVisitor) visitIdentifier(name string) error {
	switch name {
	case "FALSE":
		vv.w.WriteString("false")
		return nil
	case "TRUE":
		vv.w.WriteString("true")
		return nil
	default:
		return errors.New("Booleans can only be compared against identifiers FALSE and TRUE")
	}
}

type boolType struct {
	sizeBits int
}

func (t *boolType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return &emittingBoolValueVisitor{w: w}, nil
}

var boolFixedEncodingSizeBytes = big.NewInt(4)

func (t *boolType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return boolFixedEncodingSizeBytes, nil
}

// BoolType corresponds to the boolean type as described in RFC 4506,
// section 4.4. It gets translated to Go's 'bool' type.
var BoolType Type = &boolType{}
