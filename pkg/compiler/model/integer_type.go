package model

import (
	"io"
	"math/big"
)

type integerType struct {
	nativeType            string
	xdrType               string
	fixedEncodedSizeBytes *big.Int
}

func (t *integerType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return newIntegerEmittingValueVisitor(w, r), nil
}

func (t *integerType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return t.fixedEncodedSizeBytes, nil
}

// IntType corresponds to a 32-bit signed integer type as described in
// RFC 4506, section 4.1.
var IntType Type = &integerType{
	nativeType:            "int32",
	xdrType:               "Int",
	fixedEncodedSizeBytes: big.NewInt(4),
}

// UnsignedIntType corresponds to a 32-bit unsigned integer type as
// described in RFC 4506, section 4.2.
var UnsignedIntType Type = &integerType{
	nativeType:            "uint32",
	xdrType:               "UnsignedInt",
	fixedEncodedSizeBytes: big.NewInt(4),
}

// HyperType corresponds to a 64-bit signed integer type as described in
// RFC 4506, section 4.5.
var HyperType Type = &integerType{
	nativeType:            "int64",
	xdrType:               "Hyper",
	fixedEncodedSizeBytes: big.NewInt(8),
}

// UnsignedHyperType corresponds to a 64-bit unsigned integer type as
// described in RFC 4506, section 4.5.
var UnsignedHyperType Type = &integerType{
	nativeType:            "uint64",
	xdrType:               "UnsignedHyper",
	fixedEncodedSizeBytes: big.NewInt(8),
}
