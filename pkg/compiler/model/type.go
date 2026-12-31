package model

import (
	"io"
	"math/big"
)

// Type that is used as part of a type or program definition.
type Type interface {
	getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error)
	getFixedEncodedSizeBytes(r Resolver) (*big.Int, error)
}
