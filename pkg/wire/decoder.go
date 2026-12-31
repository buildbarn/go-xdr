// Package wire contains the runtime of the bindings that are generated
// by xdr_compiler. These bindings operate directly on buffers containing
// complete messages, so that messages can be decoded and encoded without
// allocating memory.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"unicode"
	"unicode/utf8"
)

var (
	errInvalidBoolean = errors.New("boolean value not zero or one")
	errInvalidPadding = errors.New("padding contains non-zero values")
	errInvalidASCII   = errors.New("string contains non-ASCII characters")
	errInvalidUTF8    = errors.New("string is not valid UTF-8")
	errTrailingData   = errors.New("message contains trailing data")
)

// Decoder of XDR messages that are fully stored in memory.
//
// Errors are sticky: once decoding fails, all data that remains is
// discarded, and all methods return zero values. This means that it is
// sufficient to call Err() or Finish() once, after decoding.
//
// Any byte slices returned by the decoder refer to the buffer provided
// to NewDecoder(). They need to be cloned if they need to outlive it.
type Decoder struct {
	b   []byte
	err error
}

// NewDecoder creates a Decoder that reads from the start of a buffer.
func NewDecoder(b []byte) Decoder {
	return Decoder{b: b}
}

// Err returns the first error that occurred while decoding.
func (d *Decoder) Err() error {
	return d.err
}

// Finish returns the first error that occurred while decoding. If none
// occurred, it returns an error if not all data has been consumed.
func (d *Decoder) Finish() error {
	if d.err == nil && len(d.b) > 0 {
		return errTrailingData
	}
	return d.err
}

// Rest returns all data that has not been consumed.
func (d *Decoder) Rest() []byte {
	return d.b
}

// ConsumedSince returns the data that was consumed since a previous call
// to Rest(), given its return value.
func (d *Decoder) ConsumedSince(rest []byte) []byte {
	n := len(rest) - len(d.b)
	return rest[:n:n]
}

// Fail causes the decoder to enter the error state.
func (d *Decoder) Fail(err error) {
	if d.err == nil {
		d.err = err
	}
	d.b = nil
}

// FailUnknownDiscriminant causes the decoder to enter the error state,
// due to a union not having an arm for a given discriminant.
func (d *Decoder) FailUnknownDiscriminant(union string, discriminant int64) {
	if d.err == nil {
		d.Fail(fmt.Errorf("discriminant of %s has unknown value %d", union, discriminant))
	}
}

func (d *Decoder) take(n int) []byte {
	if n > len(d.b) {
		d.Fail(io.ErrUnexpectedEOF)
		return nil
	}
	b := d.b[:n:n]
	d.b = d.b[n:]
	return b
}

// Uint32 decodes a 32-bit unsigned integer.
func (d *Decoder) Uint32() uint32 {
	if len(d.b) < 4 {
		d.Fail(io.ErrUnexpectedEOF)
		return 0
	}
	v := binary.BigEndian.Uint32(d.b)
	d.b = d.b[4:]
	return v
}

// Int32 decodes a 32-bit signed integer.
func (d *Decoder) Int32() int32 {
	return int32(d.Uint32())
}

// Uint64 decodes a 64-bit unsigned integer.
func (d *Decoder) Uint64() uint64 {
	if len(d.b) < 8 {
		d.Fail(io.ErrUnexpectedEOF)
		return 0
	}
	v := binary.BigEndian.Uint64(d.b)
	d.b = d.b[8:]
	return v
}

// Int64 decodes a 64-bit signed integer.
func (d *Decoder) Int64() int64 {
	return int64(d.Uint64())
}

// Float32 decodes a single-precision floating point value.
func (d *Decoder) Float32() float32 {
	return math.Float32frombits(d.Uint32())
}

// Float64 decodes a double-precision floating point value.
func (d *Decoder) Float64() float64 {
	return math.Float64frombits(d.Uint64())
}

// Bool decodes a boolean value.
func (d *Decoder) Bool() bool {
	switch d.Uint32() {
	case 0:
		return false
	case 1:
		return true
	default:
		d.Fail(errInvalidBoolean)
		return false
	}
}

func (d *Decoder) padding(n int) {
	for _, c := range d.take(-n & 3) {
		if c != 0 {
			d.Fail(errInvalidPadding)
			return
		}
	}
}

// FixedLengthOpaque decodes a fixed length opaque value by copying it
// into a caller provided buffer.
func (d *Decoder) FixedLengthOpaque(b []byte) {
	copy(b, d.take(len(b)))
	d.padding(len(b))
}

// VariableLengthOpaque decodes a variable length opaque value. The
// slice that is returned refers to the decoder's buffer.
func (d *Decoder) VariableLengthOpaque(maximumSizeBytes uint32) []byte {
	n := d.Length(maximumSizeBytes)
	if uint64(n) > uint64(len(d.b)) {
		d.Fail(io.ErrUnexpectedEOF)
		return nil
	}
	b := d.take(int(n))
	d.padding(int(n))
	return b
}

// ASCIIString decodes an ASCII string. The slice that is returned
// refers to the decoder's buffer.
func (d *Decoder) ASCIIString(maximumSizeBytes uint32) []byte {
	b := d.VariableLengthOpaque(maximumSizeBytes)
	for _, c := range b {
		if c > unicode.MaxASCII {
			d.Fail(errInvalidASCII)
			return nil
		}
	}
	return b
}

// UTF8String decodes a UTF-8 string. The slice that is returned refers
// to the decoder's buffer.
func (d *Decoder) UTF8String(maximumSizeBytes uint32) []byte {
	b := d.VariableLengthOpaque(maximumSizeBytes)
	if !utf8.Valid(b) {
		d.Fail(errInvalidUTF8)
		return nil
	}
	return b
}

// Length decodes the length of an array, string or opaque value.
func (d *Decoder) Length(maximum uint32) uint32 {
	n := d.Uint32()
	if n > maximum {
		d.Fail(fmt.Errorf("length %d exceeds maximum of %d", n, maximum))
		return 0
	}
	return n
}
