package runtime

import (
	"fmt"
	"io"
	"strings"
	"unicode"
	"unsafe"
)

func validateASCII(s string) error {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c > unicode.MaxASCII {
			return fmt.Errorf("character at offset %d has non-ASCII value %#x", i, c)
		}
	}
	return nil
}

func validateASCIIBytes(b []byte) error {
	for i, c := range b {
		if c > unicode.MaxASCII {
			return fmt.Errorf("character at offset %d has non-ASCII value %#x", i, c)
		}
	}
	return nil
}

// ReadASCIIString reads an XDR encoded ASCII string value.
func ReadASCIIString(r io.Reader, maximumSizeBytes uint32) (string, int64, error) {
	length, nTotal, err := readOpaqueLength(r, maximumSizeBytes)
	if err != nil || length == 0 {
		return "", nTotal, err
	}
	if length <= 256 {
		buf := make([]byte, length)
		nData, err := io.ReadFull(r, buf)
		nTotal += int64(nData)
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return "", nTotal, err
		}
		nTotal, err = readPadding(r, nTotal)
		if err != nil {
			return "", nTotal, err
		}
		if err := validateASCIIBytes(buf); err != nil {
			return "", nTotal, err
		}
		return unsafe.String(unsafe.SliceData(buf), len(buf)), nTotal, nil
	}
	var builder strings.Builder
	nTotal, err = copyOpaqueBody(r, &builder, length, nTotal)
	if err != nil {
		return "", nTotal, err
	}
	s := builder.String()
	if err := validateASCII(s); err != nil {
		return "", nTotal, err
	}
	return s, nTotal, nil
}

// WriteASCIIString writes an XDR encoded ASCII string value.
func WriteASCIIString(w io.Writer, maximumSizeBytes uint32, s string) (int64, error) {
	if err := validateASCII(s); err != nil {
		return 0, err
	}
	return writeVariableLengthString(w, maximumSizeBytes, s)
}
