package model

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"sort"
)

type enumEmittingValueVisitor struct {
	w        io.StringWriter
	r        Resolver
	elements map[string]Value
}

func (vv *enumEmittingValueVisitor) visitConstant(constant *big.Int) error {
	return errors.New("Enumerations can only be compared against enumeration values")
}

func (vv *enumEmittingValueVisitor) visitIdentifier(name string) error {
	v, ok := vv.elements[name]
	if !ok {
		return fmt.Errorf("%#v is not a valid enumeration value", name)
	}
	return v.visit(newIntegerEmittingValueVisitor(vv.w, vv.r))
}

type enumType struct {
	elements map[string]Value
	names    []string
}

// NewEnumType creates an enumeration type, as described in RFC 4506,
// section 4.3. It translates to a type definition of an integer in Go.
// A constant is declared for every enumeration value.
func NewEnumType(elements map[string]Value) Type {
	names := make([]string, 0, len(elements))
	for name := range elements {
		names = append(names, name)
	}
	sort.Strings(names)

	return &enumType{
		elements: elements,
		names:    names,
	}
}

func (t *enumType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return &enumEmittingValueVisitor{
		w:        w,
		r:        r,
		elements: t.elements,
	}, nil
}

var enumFixedEncodingSizeBytes = big.NewInt(4)

func (t *enumType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	return enumFixedEncodingSizeBytes, nil
}
