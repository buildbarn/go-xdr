package wire

import (
	"encoding/binary"
	"math"
)

// Encoder of XDR messages, which appends to a buffer. By calling
// Reset(), the buffer can be reused to encode multiple messages without
// allocating memory.
type Encoder struct {
	b []byte
}

// NewEncoder creates an Encoder that appends to an existing buffer.
func NewEncoder(b []byte) *Encoder {
	return &Encoder{b: b}
}

// Reset the encoder, so that it can be used to encode another message.
func (e *Encoder) Reset() {
	e.b = e.b[:0]
}

// Bytes returns all data encoded so far. The slice is only valid until
// the next time the encoder is used.
func (e *Encoder) Bytes() []byte {
	return e.b
}

// Len returns the number of bytes encoded so far.
func (e *Encoder) Len() int {
	return len(e.b)
}

// Truncate discards all data past a given offset.
func (e *Encoder) Truncate(n int) {
	if n > len(e.b) {
		panic("attempted to truncate encoder to a size exceeding the current one")
	}
	e.b = e.b[:n]
}

// Zero appends a number of zero bytes, returning the offset at which
// they are placed.
func (e *Encoder) Zero(n int) int {
	start := len(e.b)
	clear(e.Reserve(n))
	return start
}

// Reserve appends a number of bytes that are to be filled in by the
// caller. As buffers are reused, the initial contents are unspecified.
// The slice is only valid until the next time the encoder is used.
func (e *Encoder) Reserve(n int) []byte {
	start := len(e.b)
	if cap(e.b)-start >= n {
		e.b = e.b[:start+n]
	} else {
		e.b = append(e.b, make([]byte, n)...)
	}
	return e.b[start:]
}

// Patch returns an encoder that overwrites previously encoded data.
func (e *Encoder) Patch(start, n int) Encoder {
	return Encoder{b: e.b[start : start : start+n]}
}

// Increment a previously encoded 32-bit unsigned integer. This is used
// to update the lengths of arrays when adding elements.
func (e *Encoder) Increment(start int, n uint32) {
	b := e.b[start : start+4]
	binary.BigEndian.PutUint32(b, binary.BigEndian.Uint32(b)+n)
}

// Uint32 encodes a 32-bit unsigned integer.
func (e *Encoder) Uint32(v uint32) {
	e.b = binary.BigEndian.AppendUint32(e.b, v)
}

// Int32 encodes a 32-bit signed integer.
func (e *Encoder) Int32(v int32) {
	e.Uint32(uint32(v))
}

// Uint64 encodes a 64-bit unsigned integer.
func (e *Encoder) Uint64(v uint64) {
	e.b = binary.BigEndian.AppendUint64(e.b, v)
}

// Int64 encodes a 64-bit signed integer.
func (e *Encoder) Int64(v int64) {
	e.Uint64(uint64(v))
}

// Float32 encodes a single-precision floating point value.
func (e *Encoder) Float32(v float32) {
	e.Uint32(math.Float32bits(v))
}

// Float64 encodes a double-precision floating point value.
func (e *Encoder) Float64(v float64) {
	e.Uint64(math.Float64bits(v))
}

// Bool encodes a boolean value.
func (e *Encoder) Bool(v bool) {
	if v {
		e.Uint32(1)
	} else {
		e.Uint32(0)
	}
}

func (e *Encoder) padding(n int) {
	var zero [3]byte
	e.b = append(e.b, zero[:-n&3]...)
}

// FixedLengthOpaque encodes a fixed length opaque value.
func (e *Encoder) FixedLengthOpaque(b []byte) {
	e.b = append(e.b, b...)
	e.padding(len(b))
}

// VariableLengthOpaque encodes a variable length opaque value, or a
// string.
func (e *Encoder) VariableLengthOpaque(b []byte) {
	e.Uint32(uint32(len(b)))
	e.FixedLengthOpaque(b)
}

// CommitVariableLengthOpaque completes a variable length opaque value
// whose contents were written into the encoder directly. The value's
// length is stored at offset start, and is followed by its contents.
// Any contents past the provided size are discarded.
func (e *Encoder) CommitVariableLengthOpaque(start, sizeBytes int) {
	e.Truncate(start + 4 + sizeBytes)
	binary.BigEndian.PutUint32(e.b[start:], uint32(sizeBytes))
	e.padding(sizeBytes)
}
