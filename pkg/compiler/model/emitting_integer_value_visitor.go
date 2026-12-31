package model

import (
	"io"
	"math/big"
)

type integerEmittingValueVisitor struct {
	w io.StringWriter
	r Resolver
}

func newIntegerEmittingValueVisitor(w io.StringWriter, r Resolver) valueVisitor {
	return &integerEmittingValueVisitor{
		w: w,
		r: r,
	}
}

func (vv *integerEmittingValueVisitor) visitConstant(constant *big.Int) error {
	vv.w.WriteString(constant.String())
	return nil
}

func (vv *integerEmittingValueVisitor) visitIdentifier(name string) error {
	v, err := vv.r.ResolveConstant(name)
	if err != nil {
		return err
	}
	vv.w.WriteString(v.String())
	return nil
}
