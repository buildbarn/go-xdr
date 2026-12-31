package model

import (
	"math/big"
)

type programDefinition struct {
	name          string
	versions      []Version
	programNumber *big.Int
}

// NewProgramDefinition creates a definition of an RPC program, as
// described in RFC 5531, chapter 12.
func NewProgramDefinition(name string, versions []Version, programNumber *big.Int) Definition {
	return programDefinition{
		name:          name,
		versions:      versions,
		programNumber: programNumber,
	}
}

func (d programDefinition) register(r Registry, pkg string) error {
	// TODO: This should iterate over versions!
	return nil
}
