package floating_point_test

import (
	"math"
	"testing"

	"github.com/buildbarn/go-xdr/pkg/compiler/tests/floating_point"
	"github.com/buildbarn/go-xdr/pkg/wire"
	"github.com/stretchr/testify/require"
)

func TestSample(t *testing.T) {
	e := wire.NewEncoder(nil)
	w := floating_point.NewSampleWriter(e)
	w.SetSingle(1.5)
	w.SetPrecise(-0.1)
	w.History().Add(math.Inf(1), 2)
	w.AfterHistory().SetCoordinates([...]float32{0, -2})
	require.Equal(t, []byte{
		0x3f, 0xc0, 0x00, 0x00,
		0xbf, 0xb9, 0x99, 0x99, 0x99, 0x99, 0x99, 0x9a,
		0x00, 0x00, 0x00, 0x02,
		0x7f, 0xf0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x40, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0xc0, 0x00, 0x00, 0x00,
	}, e.Bytes())

	d := wire.NewDecoder(e.Bytes())
	sample := floating_point.DecodeSample(&d)
	require.NoError(t, d.Finish())
	require.Equal(t, float32(1.5), sample.Single)
	require.Equal(t, -0.1, sample.Precise)
	require.Equal(t, 2, sample.History.Len())
	require.Equal(t, math.Inf(1), sample.History.At(0))
	require.Equal(t, 2.0, sample.History.At(1))
	require.Equal(t, [...]float32{0, -2}, sample.Coordinates)
}
