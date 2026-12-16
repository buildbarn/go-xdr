package runtime_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/buildbarn/go-xdr/internal/mock"
	"github.com/buildbarn/go-xdr/pkg/runtime"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func TestReadASCIIString(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		r := mock.NewMockReader(ctrl)
		r.EXPECT().Read(gomock.Any()).Return(0, errors.New("disk failure"))

		_, n, err := runtime.ReadASCIIString(r, 10)
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("InvalidCharacters", func(t *testing.T) {
		_, n, err := runtime.ReadASCIIString(
			bytes.NewBuffer([]byte{0, 0, 0, 5, 0x48, 0x65, 0x8a, 0x6c, 0x6f, 0, 0, 0}),
			10)
		require.Equal(t, errors.New("character at offset 2 has non-ASCII value 0x8a"), err)
		require.Equal(t, int64(12), n)
	})

	t.Run("Success", func(t *testing.T) {
		s, n, err := runtime.ReadASCIIString(
			bytes.NewBuffer([]byte{0, 0, 0, 5, 0x48, 0x65, 0x6c, 0x6c, 0x6f, 0, 0, 0}),
			10)
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, "Hello", s)
	})
}

func TestWriteASCIIString(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("IOFailure", func(t *testing.T) {
		w := mock.NewMockWriter(ctrl)
		w.EXPECT().Write(gomock.Any()).Return(0, errors.New("disk failure"))

		n, err := runtime.WriteASCIIString(w, 10, "Hello")
		require.Equal(t, errors.New("disk failure"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("InvalidCharacters", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteASCIIString(b, 30, "Hello, 世界")
		require.Equal(t, errors.New("character at offset 7 has non-ASCII value 0xe4"), err)
		require.Equal(t, int64(0), n)
	})

	t.Run("Success", func(t *testing.T) {
		b := bytes.NewBuffer(nil)
		n, err := runtime.WriteASCIIString(b, 10, "Hello")
		require.NoError(t, err)
		require.Equal(t, int64(12), n)
		require.Equal(t, []byte{0, 0, 0, 5, 0x48, 0x65, 0x6c, 0x6c, 0x6f, 0, 0, 0}, b.Bytes())
	})
}

func TestReadASCIIStringFastPathAndFallback(t *testing.T) {
	for _, want := range []string{"ok!", strings.Repeat("b", 260)} {
		var wire bytes.Buffer
		_, err := runtime.WriteASCIIString(&wire, 512, want)
		require.NoError(t, err)
		got, n, err := runtime.ReadASCIIString(bytes.NewReader(wire.Bytes()), 512)
		require.NoError(t, err)
		require.Equal(t, int64(wire.Len()), n)
		require.Equal(t, want, got)
	}
	_, n, err := runtime.ReadASCIIString(bytes.NewReader([]byte{0, 0, 0, 1, 0x80, 0, 0, 0}), 16)
	require.Error(t, err)
	require.Equal(t, int64(8), n)
}
