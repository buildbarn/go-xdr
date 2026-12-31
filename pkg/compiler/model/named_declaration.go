package model

import (
	"math/big"
)

// NamedDeclaration corresponds to a declaration of a type under a given
// name. Named declarations are either top-level type definitions, or
// declarations of named fields inside structs or unions.
type NamedDeclaration struct {
	name            string
	declarationType Type
}

// NewNamedDeclaration creates a new named declaration.
func NewNamedDeclaration(name string, declarationType Type) NamedDeclaration {
	return NamedDeclaration{
		name:            name,
		declarationType: declarationType,
	}
}

func (nd NamedDeclaration) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return nd.declarationType.getFixedEncodedSizeBytes(r)
}
