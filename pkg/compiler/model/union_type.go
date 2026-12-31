package model

import (
	"errors"
	"io"
	"math/big"
)

type rawEmittingValueVisitor struct {
	w io.StringWriter
}

func (vv *rawEmittingValueVisitor) visitConstant(constant *big.Int) error {
	vv.w.WriteString(constant.String())
	return nil
}

func (vv *rawEmittingValueVisitor) visitIdentifier(name string) error {
	vv.w.WriteString(name)
	return nil
}

func newRawEmittingValueVisitor(w io.StringWriter) valueVisitor {
	return &rawEmittingValueVisitor{w: w}
}

// CaseSpec corresponds to an arm of a discriminated union.
type CaseSpec struct {
	values      []Value
	declaration Declaration
}

// NewCaseSpec creates a new arm of a discriminated union.
func NewCaseSpec(values []Value, declaration Declaration) CaseSpec {
	return CaseSpec{
		values:      values,
		declaration: declaration,
	}
}

type unionType struct {
	discriminant NamedDeclaration
	cases        []CaseSpec
	defaultCase  Declaration
}

// NewUnionType creates a discriminated union type, as described in RFC
// 4506, section 4.15. It translates to a struct in Go that has
// methods for accessing every arm.
func NewUnionType(discriminant NamedDeclaration, cases []CaseSpec, defaultCase Declaration) Type {
	return &unionType{
		discriminant: discriminant,
		cases:        cases,
		defaultCase:  defaultCase,
	}
}

func (t *unionType) getEmittingValueVisitor(w io.StringWriter, r Resolver) (valueVisitor, error) {
	return nil, errors.New("Union constants are not supported")
}

func (t *unionType) getFixedEncodedSizeBytes(r Resolver) (*big.Int, error) {
	discriminantSize, err := t.discriminant.declarationType.getFixedEncodedSizeBytes(r)
	if err != nil || discriminantSize == nil {
		return nil, err
	}
	armSize, err := t.cases[0].declaration.getFixedEncodedSizeBytes(r)
	if err != nil || armSize == nil {
		return nil, err
	}
	for _, caseSpec := range t.cases[1:] {
		otherArmSize, err := caseSpec.declaration.getFixedEncodedSizeBytes(r)
		if err != nil || otherArmSize == nil {
			return nil, err
		}
		if armSize.Cmp(otherArmSize) != 0 {
			return nil, nil
		}
	}
	if t.defaultCase != nil {
		otherArmSize, err := t.defaultCase.getFixedEncodedSizeBytes(r)
		if err != nil || otherArmSize == nil {
			return nil, err
		}
		if armSize.Cmp(otherArmSize) != 0 {
			return nil, nil
		}
	}
	var total big.Int
	return total.Add(discriminantSize, armSize), nil
}
