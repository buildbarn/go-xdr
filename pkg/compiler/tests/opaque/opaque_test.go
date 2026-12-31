package opaque_test

import (
	"testing"

	"github.com/buildbarn/go-xdr/pkg/compiler/tests/opaque"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func testFixedLengthOpaque[T any](t *testing.T, decode func(d *wire.Decoder) T, encode func(e *wire.Encoder, v T), value T, expected []byte) {
	t.Run("Encode", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		encode(e, value)
		require.Equal(t, expected, e.Bytes())
	})

	t.Run("Decode", func(t *testing.T) {
		d := wire.NewDecoder(expected)
		actual := decode(&d)
		require.NoError(t, d.Finish())
		require.Equal(t, value, actual)
	})

	t.Run("DecodeTruncated", func(t *testing.T) {
		for n := range expected {
			d := wire.NewDecoder(expected[:n])
			decode(&d)
			require.Error(t, d.Err())
		}
	})
}

func TestFixedLengthOpaque(t *testing.T) {
	// Opaque data should be padded to a multiple of four bytes.
	t.Run("BeforeBoundary", func(t *testing.T) {
		testFixedLengthOpaque(t, opaque.DecodeOpaque3, opaque.EncodeOpaque3, [3]byte{1, 2, 3}, []byte{1, 2, 3, 0})
	})

	t.Run("OnBoundary", func(t *testing.T) {
		testFixedLengthOpaque(t, opaque.DecodeOpaque4, opaque.EncodeOpaque4, [4]byte{1, 2, 3, 4}, []byte{1, 2, 3, 4})
	})

	t.Run("AfterBoundary", func(t *testing.T) {
		testFixedLengthOpaque(t, opaque.DecodeOpaque5, opaque.EncodeOpaque5, [5]byte{1, 2, 3, 4, 5}, []byte{1, 2, 3, 4, 5, 0, 0, 0})
	})

	t.Run("NonZeroPadding", func(t *testing.T) {
		d := wire.NewDecoder([]byte{1, 2, 3, 4})
		opaque.DecodeOpaque3(&d)
		require.Error(t, d.Err())

		d = wire.NewDecoder([]byte{1, 2, 3, 4, 5, 0, 6, 0})
		opaque.DecodeOpaque5(&d)
		require.Error(t, d.Err())
	})
}
