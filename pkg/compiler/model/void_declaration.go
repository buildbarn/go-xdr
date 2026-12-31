package model

import (
	"math/big"
)

type voidDeclaration struct{}

var voidFixedEncodingSizeBytes = big.NewInt(0)

func (d voidDeclaration) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return voidFixedEncodingSizeBytes, nil
}

// VoidDeclaration is declaration of type void, as described in RFC
// 4506, section 4.16. It is typically only used inside discriminated
// unions to denote arms that do not accept a value.
var VoidDeclaration Declaration = voidDeclaration{}
