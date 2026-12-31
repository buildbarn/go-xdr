package model

import (
	"errors"
	"io"
	"math/big"
)

type stringType struct {
	maximumSizeBytes Value
	stringType       string
}

// NewASCIIStringType creates a new ASCII string type as described in
// RFC 4506, section 4.11.
func NewASCIIStringType(maximumSizeBytes Value) Type {
	return &stringType{
		maximumSizeBytes: maximumSizeBytes,
		stringType:       "ASCII",
	}
}

// NewUTF8StringType creates a new UTF-8 string type. This is an
// extension to RFC 4506, which only supports ASCII strings.
func NewUTF8StringType(maximumSizeBytes Value) Type {
	return &stringType{
		maximumSizeBytes: maximumSizeBytes,
		stringType:       "UTF8",
	}
}

func (t *stringType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("String constants are not supported")
}

func (t *stringType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return nil, nil
}
