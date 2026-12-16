package runtime

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
	"unsafe"
)

var errBadUTF8 = errors.New("string is not valid UTF-8")

func writeVariableLengthString(w io.Writer, maximumSizeBytes uint32, s string) (int64, error) {
	if uint64(len(s)) > uint64(maximumSizeBytes) {
		return 0, fmt.Errorf("size of %d bytes exceeds field's maximum of %d bytes", len(s), maximumSizeBytes)
	}
	nLength, err := WriteUnsignedInt(w, uint32(len(s)))
	if err != nil {
		return nLength, err
	}
	nData, err := io.WriteString(w, s)
	if err != nil {
		return nLength + int64(nData), err
	}
	return writePadding(w, nLength+int64(nData))
}

// ReadUTF8String reads an XDR encoded UTF-8 string value.
//
// UTF-8 strings aren't part of RFC 4506, but are used by protocols such
// as NFSv4, that it warrants supporting it as a native type.
func ReadUTF8String(r io.Reader, maximumSizeBytes uint32) (string, int64, error) {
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
		if !utf8.Valid(buf) {
			return "", nTotal, errBadUTF8
		}
		return unsafe.String(unsafe.SliceData(buf), len(buf)), nTotal, nil
	}
	var builder strings.Builder
	nTotal, err = copyOpaqueBody(r, &builder, length, nTotal)
	if err != nil {
		return "", nTotal, err
	}
	s := builder.String()
	if !utf8.ValidString(s) {
		return "", nTotal, errBadUTF8
	}
	return s, nTotal, nil
}

// WriteUTF8String writes an XDR encoded UTF-8 string value.
func WriteUTF8String(w io.Writer, maximumSizeBytes uint32, s string) (int64, error) {
	if !utf8.ValidString(s) {
		return 0, errBadUTF8
	}
	return writeVariableLengthString(w, maximumSizeBytes, s)
}
