package nested_test

import (
	"testing"

	"github.com/buildbarn/go-xdr/pkg/compiler/tests/nested"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func TestA(t *testing.T) {
	encodedABRA := []byte{
		0x00, 0x00, 0x00, 0x02, // b.c.d = BAR
		0x00, 0x00, 0x00, 0x03, // b.c.e.i = ABRA
		0x00, 0x00, 0x00, 0x02, // b.c.e.j = BOAT
	}
	encodedCADABRA := []byte{
		0x00, 0x00, 0x00, 0x01, // b.c.d = FOO
		0x00, 0x00, 0x00, 0x04, // b.c.e.i = CADABRA
		0xff, 0xff, 0xff, 0xfb, // b.c.e.k.l = -5
	}

	t.Run("Encode", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		c := nested.NewAWriter(e).B().C()
		c.SetD(nested.BAR)
		c.E().ABRA(nested.BOAT)
		require.Equal(t, encodedABRA, e.Bytes())

		e = wire.NewEncoder(nil)
		c = nested.NewAWriter(e).B().C()
		c.SetD(nested.FOO)
		c.E().CADABRA(nested.ABCEK{L: -5})
		require.Equal(t, encodedCADABRA, e.Bytes())
	})

	t.Run("EncodeReplaceArm", func(t *testing.T) {
		// Writing another arm of a union should replace the
		// previous one, while preserving the preceding fields.
		e := wire.NewEncoder(nil)
		c := nested.NewAWriter(e).B().C()
		c.SetD(nested.BAR)
		union := c.E()
		union.CADABRA(nested.ABCEK{L: 12})
		union.ABRA(nested.BOAT)
		require.Equal(t, encodedABRA, e.Bytes())
	})

	t.Run("Decode", func(t *testing.T) {
		d := wire.NewDecoder(encodedABRA)
		c := nested.DecodeA(&d).B.C
		require.NoError(t, d.Finish())
		require.Equal(t, nested.BAR, c.D)
		require.Equal(t, nested.ABRA, c.E.GetI())
		j, ok := c.E.AsABRA()
		require.True(t, ok)
		require.Equal(t, nested.BOAT, j)
		_, ok = c.E.AsCADABRA()
		require.False(t, ok)

		d = wire.NewDecoder(encodedCADABRA)
		c = nested.DecodeA(&d).B.C
		require.NoError(t, d.Finish())
		require.Equal(t, nested.FOO, c.D)
		require.Equal(t, nested.CADABRA, c.E.GetI())
		k, ok := c.E.AsCADABRA()
		require.True(t, ok)
		require.Equal(t, nested.ABCEK{L: -5}, k)
		_, ok = c.E.AsABRA()
		require.False(t, ok)
	})

	t.Run("DecodeTruncated", func(t *testing.T) {
		for n := range encodedABRA {
			d := wire.NewDecoder(encodedABRA[:n])
			nested.DecodeA(&d)
			require.Error(t, d.Err())
		}
	})

	t.Run("DecodeUnknownDiscriminant", func(t *testing.T) {
		d := wire.NewDecoder([]byte{
			0x00, 0x00, 0x00, 0x02,
			0x00, 0x00, 0x00, 0x05,
			0x00, 0x00, 0x00, 0x02,
		})
		nested.DecodeA(&d)
		require.EqualError(t, d.Err(), "discriminant of a_b_c_e has unknown value 5")
	})

	t.Run("DecodeUnknownEnumValue", func(t *testing.T) {
		// Enumerations that are not used as a discriminant may
		// have values that are not part of the schema.
		d := wire.NewDecoder([]byte{
			0x00, 0x00, 0x00, 0x09,
			0x00, 0x00, 0x00, 0x03,
			0x00, 0x00, 0x00, 0x02,
		})
		a := nested.DecodeA(&d)
		require.NoError(t, d.Finish())
		require.Equal(t, nested.ABCD(9), a.B.C.D)
	})
}

func TestPointerToEnum(t *testing.T) {
	t.Run("Set", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		w := nested.NewPointerToEnumWriter(e)
		w.Unset()
		w.Set(nested.CAT)
		require.Equal(t, []byte{0, 0, 0, 1, 0, 0, 0, 1}, e.Bytes())

		d := wire.NewDecoder(e.Bytes())
		optional := nested.DecodePointerToEnum(&d)
		require.NoError(t, d.Finish())
		v, ok := optional.Get()
		require.True(t, ok)
		require.Equal(t, nested.CAT, v)
	})

	t.Run("Unset", func(t *testing.T) {
		e := wire.NewEncoder(nil)
		w := nested.NewPointerToEnumWriter(e)
		w.Set(nested.CAT)
		w.Unset()
		require.Equal(t, []byte{0, 0, 0, 0}, e.Bytes())

		d := wire.NewDecoder(e.Bytes())
		optional := nested.DecodePointerToEnum(&d)
		require.NoError(t, d.Finish())
		_, ok := optional.Get()
		require.False(t, ok)
	})

	t.Run("Malformed", func(t *testing.T) {
		for name, data := range map[string][]byte{
			"InvalidBoolean": {0, 0, 0, 2, 0, 0, 0, 1},
			"MissingValue":   {0, 0, 0, 1},
		} {
			t.Run(name, func(t *testing.T) {
				d := wire.NewDecoder(data)
				nested.DecodePointerToEnum(&d)
				require.Error(t, d.Err())
			})
		}
	})
}
