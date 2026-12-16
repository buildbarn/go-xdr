package runtime_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/buildbarn/go-xdr/internal/mock"
	"github.com/buildbarn/go-xdr/pkg/runtime"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestReadInt(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		r := mock.NewMockReader(ctrl)
		r.EXPECT().Read(gomock.Any()).Return(0, errors.New("disk failure"))

		_, n, err := runtime.ReadInt(r)
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("EOF", func(t *testing.T) {
		_, n, err := runtime.ReadInt(bytes.NewBuffer(nil))
		require.Equal(t, io.EOF, err)
		require.Equal(t, int64(0), n)
	})

	t.Run("UnexpectedEOF", func(t *testing.T) {
		input := [...]byte{1, 2, 3}
		for i := 1; i <= len(input); i++ {
			_, n, err := runtime.ReadInt(bytes.NewBuffer(input[:i]))
			require.Equal(t, io.ErrUnexpectedEOF, err)
			require.Equal(t, int64(i), n)
		}
	})

	t.Run("Success", func(t *testing.T) {
		v, n, err := runtime.ReadInt(bytes.NewBuffer([]byte{0x2d, 0x11, 0x8b, 0xa4}))
		require.NoError(t, err)
		require.Equal(t, int64(4), n)
		require.Equal(t, int32(0x2d118ba4), v)
	})
}

func TestWriteInt(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write(gomock.Any()).Return(0, errors.New("disk failure"))

		n, err := runtime.WriteInt(w, 0x6e3895ee)
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("Success", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteInt(b, 0x7475cd45)
		require.NoError(t, err)
		require.Equal(t, int64(4), n)
		require.Equal(t, []byte{0x74, 0x75, 0xcd, 0x45}, b.Bytes())
	})
}

type fastPathReader struct {
	*bytes.Reader
}

func (r *fastPathReader) ReadFixed4() ([4]byte, int, error) {
	var out [4]byte
	n, err := io.ReadFull(r, out[:])
	return out, n, err
}

func (r *fastPathReader) ReadFixed8() ([8]byte, int, error) {
	var out [8]byte
	n, err := io.ReadFull(r, out[:])
	return out, n, err
}

func (r *fastPathReader) ReadZeroPadding(n int) (int, error) {
	var p [3]byte
	nRead, err := io.ReadFull(r, p[:n])
	if err != nil {
		if err == io.EOF {
			return nRead, io.ErrUnexpectedEOF
		}
		return nRead, err
	}
	for _, b := range p[:n] {
		if b != 0 {
			return nRead, fmt.Errorf("padding contains non-zero values %v", p[:n])
		}
	}
	return nRead, nil
}

func TestFastPathReaders(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	_, err := runtime.WriteInt(buf, -42)
	require.NoError(t, err)
	_, err = runtime.WriteUnsignedInt(buf, 0xdeadbeef)
	require.NoError(t, err)
	_, err = runtime.WriteHyper(buf, -0x0102030405060708)
	require.NoError(t, err)
	_, err = runtime.WriteUnsignedHyper(buf, 0x1122334455667788)
	require.NoError(t, err)
	_, err = runtime.WriteBool(buf, true)
	require.NoError(t, err)

	r := &fastPathReader{bytes.NewReader(buf.Bytes())}
	v1, n, err := runtime.ReadInt(r)
	require.NoError(t, err)
	require.Equal(t, int64(4), n)
	require.Equal(t, int32(-42), v1)
	v2, n, err := runtime.ReadUnsignedInt(r)
	require.NoError(t, err)
	require.Equal(t, int64(4), n)
	require.Equal(t, uint32(0xdeadbeef), v2)
	v3, n, err := runtime.ReadHyper(r)
	require.NoError(t, err)
	require.Equal(t, int64(8), n)
	require.Equal(t, int64(-0x0102030405060708), v3)
	v4, n, err := runtime.ReadUnsignedHyper(r)
	require.NoError(t, err)
	require.Equal(t, int64(8), n)
	require.Equal(t, uint64(0x1122334455667788), v4)
	v5, n, err := runtime.ReadBool(r)
	require.NoError(t, err)
	require.Equal(t, int64(4), n)
	require.True(t, v5)

	// PaddingReader must propagate exact bytes consumed on both non-zero and truncated padding.
	_, n, err = runtime.ReadUTF8String(&fastPathReader{bytes.NewReader([]byte{0, 0, 0, 1, 'a', 0, 0, 1})}, 16)
	require.Error(t, err)
	require.Equal(t, int64(8), n)
	_, n, err = runtime.ReadUTF8String(&fastPathReader{bytes.NewReader([]byte{0, 0, 0, 1, 'a', 0})}, 16)
	require.Equal(t, io.ErrUnexpectedEOF, err)
	require.Equal(t, int64(6), n)
}
