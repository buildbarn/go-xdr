package model

import (
	"errors"
	"io"
	"math/big"
)

type floatingPointType struct {
	// The equivalent type in Go. Empty if Go lacks one.
	nativeType            string
	xdrType               string
	fixedEncodedSizeBytes *big.Int
}

func (t *floatingPointType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Floating point constants are not supported")
}

func (t *floatingPointType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return t.fixedEncodedSizeBytes, nil
}

// FloatType corresponds to a single-precision floating-point type as
// described in RFC 4506, section 4.6.
var FloatType Type = &floatingPointType{
	nativeType:            "float32",
	xdrType:               "Float",
	fixedEncodedSizeBytes: big.NewInt(4),
}

// DoubleType corresponds to a double-precision floating-point type as
// described in RFC 4506, section 4.7.
var DoubleType Type = &floatingPointType{
	nativeType:            "float64",
	xdrType:               "Double",
	fixedEncodedSizeBytes: big.NewInt(8),
}

// QuadrupleType corresponds to a quadruple-precision floating-point
// type as described in RFC 4506, section 4.8. As Go lacks such a type,
// schemas that use it cannot be compiled.
var QuadrupleType Type = &floatingPointType{
	xdrType:               "Quadruple",
	fixedEncodedSizeBytes: big.NewInt(16),
}
