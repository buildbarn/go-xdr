package model

import (
	"math/big"
)

// Declaration of a named type, or void.
type Declaration interface {
	getFixedEncodedSizeBytes(r Resolver) (*big.Int, error)
}
