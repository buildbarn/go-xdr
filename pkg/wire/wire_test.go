package wire_test

import (
	"io"
	"testing"

	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func TestRoundTrip(t *testing.T) {
	e := wire.NewEncoder(nil)
	e.Uint32(0xdeadbeef)
	e.Int32(-2)
	e.Uint64(0x0123456789abcdef)
	e.Int64(-3)
	e.Bool(true)
	e.Bool(false)
	e.FixedLengthOpaque([]byte{1, 2, 3, 4, 5})
	e.VariableLengthOpaque([]byte("abc"))
	require.Equal(t, []byte{
		0xde, 0xad, 0xbe, 0xef,
		0xff, 0xff, 0xff, 0xfe,
		0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef,
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xfd,
		0x00, 0x00, 0x00, 0x01,
		0x00, 0x00, 0x00, 0x00,
		0x01, 0x02, 0x03, 0x04, 0x05, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x03, 'a', 'b', 'c', 0x00,
	}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	require.Equal(t, uint32(0xdeadbeef), d.Uint32())
	require.Equal(t, int32(-2), d.Int32())
	require.Equal(t, uint64(0x0123456789abcdef), d.Uint64())
	require.Equal(t, int64(-3), d.Int64())
	require.True(t, d.Bool())
	require.False(t, d.Bool())
	var fixed [5]byte
	d.FixedLengthOpaque(fixed[:])
	require.Equal(t, [5]byte{1, 2, 3, 4, 5}, fixed)
	require.Equal(t, []byte("abc"), d.UTF8String(3))
	require.NoError(t, d.Finish())
}

func TestDecoderErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		data   []byte
		decode func(d *wire.Decoder)
	}{
		"Uint32":             {[]byte{0, 0, 0}, func(d *wire.Decoder) { d.Uint32() }},
		"Uint64":             {[]byte{0, 0, 0, 0, 0, 0, 0}, func(d *wire.Decoder) { d.Uint64() }},
		"Bool":               {[]byte{0, 0, 0, 2}, func(d *wire.Decoder) { d.Bool() }},
		"FixedOpaque":        {[]byte{0, 0, 0}, func(d *wire.Decoder) { d.FixedLengthOpaque(make([]byte, 4)) }},
		"FixedOpaquePadding": {[]byte{0, 0, 0, 1}, func(d *wire.Decoder) { d.FixedLengthOpaque(make([]byte, 3)) }},
		"MissingPadding":     {[]byte{0, 0, 0, 1, 1, 0, 0}, func(d *wire.Decoder) { d.VariableLengthOpaque(10) }},
		"NonZeroPadding":     {[]byte{0, 0, 0, 1, 1, 0, 0, 1}, func(d *wire.Decoder) { d.VariableLengthOpaque(10) }},
		"HugeOpaque":         {[]byte{0xff, 0xff, 0xff, 0xff}, func(d *wire.Decoder) { d.VariableLengthOpaque(0xffffffff) }},
		"OpaqueMaximum":      {[]byte{0, 0, 0, 4, 1, 2, 3, 4}, func(d *wire.Decoder) { d.VariableLengthOpaque(3) }},
		"ASCII":              {[]byte{0, 0, 0, 2, 0xc3, 0xab, 0, 0}, func(d *wire.Decoder) { d.ASCIIString(10) }},
		"UTF8":               {[]byte{0, 0, 0, 2, 0xc3, 0xc3, 0, 0}, func(d *wire.Decoder) { d.UTF8String(10) }},
		"TrailingData":       {[]byte{0, 0, 0, 2, 0}, func(d *wire.Decoder) { d.Uint32() }},
	} {
		t.Run(name, func(t *testing.T) {
			d := wire.NewDecoder(tc.data)
			tc.decode(&d)
			require.Error(t, d.Finish())
		})
	}

	// The first error should be preserved.
	d := wire.NewDecoder([]byte{0, 0})
	d.Uint32()
	d.Fail(io.ErrNoProgress)
	require.Equal(t, io.ErrUnexpectedEOF, d.Err())
}

func TestEncoderReuse(t *testing.T) {
	// Data from previous messages should not leak into subsequent
	// ones, even though the buffer is reused.
	e := wire.NewEncoder(nil)
	e.FixedLengthOpaque([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
	e.Reset()
	e.Zero(4)
	copy(e.Reserve(8), "x")
	e.CommitVariableLengthOpaque(0, 1)
	require.Equal(t, []byte{0, 0, 0, 1, 'x', 0, 0, 0}, e.Bytes())

	// Committing more data than was reserved is a bug.
	require.Panics(t, func() { e.CommitVariableLengthOpaque(0, 100) })
}
