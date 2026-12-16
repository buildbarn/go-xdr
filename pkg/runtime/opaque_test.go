package runtime_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/buildbarn/go-xdr/internal/mock"
	"github.com/buildbarn/go-xdr/pkg/runtime"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestReadFixedLengthOpaque(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		r := mock.NewMockReader(ctrl)
		r.EXPECT().Read(gomock.Any()).Return(0, errors.New("disk failure"))

		var b [10]byte
		n, err := runtime.ReadFixedLengthOpaque(r, b[:])
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("EOF", func(t *testing.T) {
		var b [10]byte
		n, err := runtime.ReadFixedLengthOpaque(bytes.NewBuffer(nil), b[:])
		require.Equal(t, io.EOF, err)
		require.Equal(t, int64(0), n)
	})

	t.Run("UnexpectedEOF", func(t *testing.T) {
		input := [...]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
		for i := 1; i <= len(input); i++ {
			var b [10]byte
			n, err := runtime.ReadFixedLengthOpaque(bytes.NewBuffer(input[:i]), b[:])
			require.Equal(t, io.ErrUnexpectedEOF, err)
			require.Equal(t, int64(i), n)
		}
	})

	t.Run("InvalidPadding", func(t *testing.T) {
		var b [2]byte
		n, err := runtime.ReadFixedLengthOpaque(bytes.NewBuffer([]byte{5, 2, 3, 7}), b[:])
		require.Equal(t, errors.New("padding contains non-zero values [3 7]"), err)
		require.Equal(t, int64(4), n)
	})

	t.Run("SuccessPadding0Bytes", func(t *testing.T) {
		var b [4]byte
		n, err := runtime.ReadFixedLengthOpaque(
			bytes.NewBuffer([]byte{0x2d, 0x11, 0x8b, 0xa4}),
			b[:])
		require.NoError(t, err)
		require.Equal(t, int64(4), n)
		require.Equal(t, [...]byte{0x2d, 0x11, 0x8b, 0xa4}, b)
	})

	t.Run("SuccessPadding1Byte", func(t *testing.T) {
		var b [5]byte
		n, err := runtime.ReadFixedLengthOpaque(
			bytes.NewBuffer([]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x00, 0x00, 0x00}),
			b[:])
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, [...]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72}, b)
	})

	t.Run("SuccessPadding2Bytes", func(t *testing.T) {
		var b [6]byte
		n, err := runtime.ReadFixedLengthOpaque(
			bytes.NewBuffer([]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0x00, 0x00}),
			b[:])
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, [...]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35}, b)
	})

	t.Run("SuccessPadding3Bytes", func(t *testing.T) {
		var b [7]byte
		n, err := runtime.ReadFixedLengthOpaque(
			bytes.NewBuffer([]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0xaa, 0x00}),
			b[:])
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, [...]byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0xaa}, b)
	})
}

func TestWriteFixedLengthOpaque(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write(gomock.Any()).Return(0, errors.New("disk failure"))

		n, err := runtime.WriteFixedLengthOpaque(
			w,
			[]byte{1, 2, 3, 4, 5, 6, 7, 8})
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("SuccessPadding0Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteFixedLengthOpaque(
			b,
			[]byte{1, 2, 3, 4})
		require.NoError(t, err)
		require.Equal(t, int64(4), n)
		require.Equal(t, []byte{1, 2, 3, 4}, b.Bytes())
	})

	t.Run("SuccessPadding1Byte", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteFixedLengthOpaque(
			b,
			[]byte{1, 2, 3, 4, 5})
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, []byte{1, 2, 3, 4, 5, 0, 0, 0}, b.Bytes())
	})

	t.Run("SuccessPadding2Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteFixedLengthOpaque(
			b,
			[]byte{1, 2, 3, 4, 5, 6})
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, []byte{1, 2, 3, 4, 5, 6, 0, 0}, b.Bytes())
	})

	t.Run("SuccessPadding3Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteFixedLengthOpaque(
			b,
			[]byte{1, 2, 3, 4, 5, 6, 7})
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, []byte{1, 2, 3, 4, 5, 6, 7, 0}, b.Bytes())
	})
}

func TestReadVariableLengthOpaque(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		r := mock.NewMockReader(ctrl)
		r.EXPECT().Read(gomock.Any()).Return(0, errors.New("disk failure"))

		_, n, err := runtime.ReadVariableLengthOpaque(r, 20)
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("EOF", func(t *testing.T) {
		_, n, err := runtime.ReadVariableLengthOpaque(bytes.NewBuffer(nil), 20)
		require.Equal(t, io.EOF, err)
		require.Equal(t, int64(0), n)
	})

	t.Run("UnexpectedEOF", func(t *testing.T) {
		input := [...]byte{0, 0, 0, 12, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
		for i := 1; i <= len(input); i++ {
			_, n, err := runtime.ReadVariableLengthOpaque(bytes.NewBuffer(input[:i]), 20)
			require.Equal(t, io.ErrUnexpectedEOF, err)
			require.Equal(t, int64(i), n)
		}
	})

	t.Run("TooSmall", func(t *testing.T) {
		_, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 11, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}),
			10)
		require.Equal(t, errors.New("size of 11 bytes exceeds field's maximum of 10 bytes"), err)
		require.Equal(t, int64(4), n)
	})

	t.Run("InvalidPadding", func(t *testing.T) {
		_, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 2, 5, 2, 3, 7}),
			20)
		require.Equal(t, errors.New("padding contains non-zero values [3 7]"), err)
		require.Equal(t, int64(8), n)
	})

	t.Run("SuccessZero", func(t *testing.T) {
		// Reads of empty buffers should not cause allocations.
		b, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 0}),
			20)
		require.NoError(t, err)
		require.Equal(t, int64(4), n)
		require.Nil(t, b)
	})

	t.Run("SuccessPadding0Bytes", func(t *testing.T) {
		b, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 4, 0x2d, 0x11, 0x8b, 0xa4}),
			20)
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, []byte{0x2d, 0x11, 0x8b, 0xa4}, b)
	})

	t.Run("SuccessPadding1Byte", func(t *testing.T) {
		b, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 5, 0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x00, 0x00, 0x00}),
			20)
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0x2d, 0x11, 0x8b, 0xa4, 0x72}, b)
	})

	t.Run("SuccessPadding2Bytes", func(t *testing.T) {
		b, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 6, 0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0x00, 0x00}),
			20)
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35}, b)
	})

	t.Run("SuccessPadding3Bytes", func(t *testing.T) {
		b, n, err := runtime.ReadVariableLengthOpaque(
			bytes.NewBuffer([]byte{0, 0, 0, 7, 0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0xaa, 0x00}),
			20)
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0x2d, 0x11, 0x8b, 0xa4, 0x72, 0x35, 0xaa}, b)
	})

	t.Run("StagedGrowth", func(t *testing.T) {
		for _, size := range []int{512, 513, 4095, 262144, 300000} {
			payload := bytes.Repeat([]byte{0x13, 0x37, 0xa5}, size/3+1)[:size]
			wire := encodeOpaque(payload)
			r := bytes.NewReader(append(append([]byte(nil), wire...), 0xfe))
			got, n, err := runtime.ReadVariableLengthOpaque(r, 300000)
			require.NoError(t, err)
			require.Equal(t, int64(len(wire)), n)
			require.Equal(t, 1, r.Len())
			require.Equal(t, payload, got)
		}
	})

	t.Run("ChunkedReaders", func(t *testing.T) {
		payload := bytes.Repeat([]byte{0x13, 0x37, 0xa5}, 4095/3)
		wire := encodeOpaque(payload)
		for _, wrap := range []func(io.Reader) io.Reader{iotest.OneByteReader, iotest.DataErrReader} {
			got, n, err := runtime.ReadVariableLengthOpaque(wrap(bytes.NewReader(wire)), 4096)
			require.NoError(t, err)
			require.Equal(t, int64(len(wire)), n)
			require.Equal(t, payload, got)
		}
	})

	t.Run("TruncatedAndIOError", func(t *testing.T) {
		for _, tc := range []struct{ size, cut int }{{513, 0}, {2048, 512}, {513, 513}, {300000, 64}} {
			wire := make([]byte, 4+tc.cut)
			binary.BigEndian.PutUint32(wire, uint32(tc.size))
			got, n, err := runtime.ReadVariableLengthOpaque(bytes.NewReader(wire), 300000)
			require.Equal(t, io.ErrUnexpectedEOF, err)
			require.Equal(t, int64(len(wire)), n)
			require.Nil(t, got)
		}
		diskErr := errors.New("disk failure")
		wire := make([]byte, 4+64)
		binary.BigEndian.PutUint32(wire, 2048)
		got, n, err := runtime.ReadVariableLengthOpaque(io.MultiReader(bytes.NewReader(wire), iotest.ErrReader(diskErr)), 4096)
		require.Equal(t, diskErr, err)
		require.Equal(t, int64(len(wire)), n)
		require.Nil(t, got)
	})

	t.Run("BufferedBytesHint", func(t *testing.T) {
		payload := bytes.Repeat([]byte{0xab}, 64<<10)
		wire := encodeOpaque(payload)
		for _, hint := range []int{1024, len(wire), 1 << 20} {
			got, n, err := runtime.ReadVariableLengthOpaque(&hintedReader{Reader: bytes.NewReader(wire), hint: hint}, 256<<10)
			require.NoError(t, err)
			require.Equal(t, int64(len(wire)), n)
			require.Equal(t, payload, got)
		}
		// Verify the hint allows decoding a 64 KiB payload without staged copies.
		var hr hintedReader
		hr.hint = len(wire)
		allocs := testing.AllocsPerRun(10, func() {
			hr.Reader = bytes.NewReader(wire)
			got, _, err := runtime.ReadVariableLengthOpaque(&hr, 256<<10)
			if err != nil || len(got) != len(payload) {
				t.Fatalf("unexpected result: len=%d err=%v", len(got), err)
			}
		})
		// bytes.NewReader(wire) + ReadUnsignedInt scratch + 1 payload slice (<= 3 allocs; no staged growth).
		require.LessOrEqual(t, allocs, 3.0)
	})
}

type hintedReader struct {
	*bytes.Reader
	hint int
}

func (r *hintedReader) BufferedBytes() int { return r.hint }

func encodeOpaque(payload []byte) []byte {
	wire := make([]byte, 4+((len(payload)+3)&^3))
	binary.BigEndian.PutUint32(wire, uint32(len(payload)))
	copy(wire[4:], payload)
	return wire
}

func TestWriteVariableLengthOpaque(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write(gomock.Any()).Return(0, errors.New("disk failure"))

		n, err := runtime.WriteVariableLengthOpaque(
			w,
			16,
			[]byte{1, 2, 3, 4, 5, 6, 7, 8})
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("TooLarge", func(t *testing.T) {
		w := mock.NewMockWriter(ctrl)

		n, err := runtime.WriteVariableLengthOpaque(
			w,
			7,
			[]byte{1, 2, 3, 4, 5, 6, 7, 8})
		require.Equal(t, errors.New("size of 8 bytes exceeds field's maximum of 7 bytes"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("SuccessPadding0Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteVariableLengthOpaque(
			b,
			16,
			[]byte{1, 2, 3, 4})
		require.NoError(t, err)
		require.Equal(t, int64(8), n)
		require.Equal(t, []byte{0, 0, 0, 4, 1, 2, 3, 4}, b.Bytes())
	})

	t.Run("SuccessPadding1Byte", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteVariableLengthOpaque(
			b,
			16,
			[]byte{1, 2, 3, 4, 5})
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0, 0, 0, 5, 1, 2, 3, 4, 5, 0, 0, 0}, b.Bytes())
	})

	t.Run("SuccessPadding2Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteVariableLengthOpaque(
			b,
			16,
			[]byte{1, 2, 3, 4, 5, 6})
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0, 0, 0, 6, 1, 2, 3, 4, 5, 6, 0, 0}, b.Bytes())
	})

	t.Run("SuccessPadding3Bytes", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteVariableLengthOpaque(
			b,
			16,
			[]byte{1, 2, 3, 4, 5, 6, 7})
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0, 0, 0, 7, 1, 2, 3, 4, 5, 6, 7, 0}, b.Bytes())
	})
}
