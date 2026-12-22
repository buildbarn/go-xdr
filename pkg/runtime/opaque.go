package runtime

import (
	"fmt"
	"io"
)

func readPadding(r io.Reader, n uint32) (int64, error) {
	if paddingLength := (4 - n) & 3; paddingLength > 0 {
		var padding [3]byte
		paddingSlice := padding[:paddingLength]
		nPadding, err := io.ReadFull(r, paddingSlice)
		if err != nil {
			if err == io.EOF {
				return int64(nPadding), io.ErrUnexpectedEOF
			}
			return int64(nPadding), err
		}
		for _, b := range paddingSlice {
			if b != 0 {
				return int64(nPadding), fmt.Errorf("padding contains non-zero values %v", paddingSlice)
			}
		}
		return int64(nPadding), nil
	}
	return 0, nil
}

func writePadding(w io.Writer, n int) (int64, error) {
	if paddingLength := (4 - n) & 3; paddingLength > 0 {
		var padding [3]byte
		nPadding, err := w.Write(padding[:paddingLength])
		return int64(nPadding), err
	}
	return 0, nil
}

const (
	stagedOpaqueInitialCap    = 512
	stagedOpaqueMaxInitialCap = 256 * 1024
)

// BufferedBytesReader is an optional interface that an io.Reader may
// implement to hint how many unread bytes are already buffered in
// memory. The returned count is strictly a hint and may include bytes
// beyond the current XDR record; callers must clamp it to the declared
// field length and a safe upper bound.
type BufferedBytesReader interface {
	BufferedBytes() int
}

// ReadFixedLengthOpaque reads a fixed-length opaque value from an XDR
// stream.
func ReadFixedLengthOpaque(r io.Reader, b []byte) (int64, error) {
	nBody, err := io.ReadFull(r, b)
	if err != nil {
		if err == io.EOF && nBody > 0 {
			return int64(nBody), io.ErrUnexpectedEOF
		}
		return int64(nBody), err
	}
	nPadding, err := readPadding(r, uint32(len(b)))
	return int64(nBody) + nPadding, err
}

// WriteFixedLengthOpaque writes a fixed-length opaque value to an XDR
// stream.
func WriteFixedLengthOpaque(w io.Writer, b []byte) (int64, error) {
	nBody, err := w.Write(b)
	if err != nil {
		return int64(nBody), err
	}
	nPadding, err := writePadding(w, len(b))
	return int64(nBody) + nPadding, err
}

// ReadVariableLengthOpaque reads a variable-length opaque value from an
// XDR stream.
func ReadVariableLengthOpaque(r io.Reader, maximumSizeBytes uint32) ([]byte, int64, error) {
	length, nLength, err := ReadUnsignedInt(r)
	if err != nil {
		return nil, nLength, err
	}
	if length > maximumSizeBytes {
		return nil, nLength, fmt.Errorf("size of %d bytes exceeds field's maximum of %d bytes", length, maximumSizeBytes)
	}
	if length == 0 {
		return nil, nLength, nil
	}

	// Grow the backing slice in bounded stages instead of routing through
	// bytes.Buffer + io.CopyN. This avoids bytes.Buffer's up-to-2x excess
	// capacity while preventing an unverified length prefix from causing
	// a full upfront allocation. When the reader already has bytes
	// buffered in memory, pre-size up to that hint (capped at 256 KiB) to
	// decode common payloads in a single allocation.
	size := int(length)
	initialSize := stagedOpaqueInitialCap
	if br, ok := r.(BufferedBytesReader); ok {
		if buffered := br.BufferedBytes(); buffered > initialSize {
			initialSize = min(buffered, stagedOpaqueMaxInitialCap)
		}
	}
	buf := make([]byte, min(size, initialSize))
	used := 0
	for used < size {
		if used == len(buf) {
			nextLen := min(size, len(buf)*4)
			nextBuf := make([]byte, nextLen)
			copy(nextBuf, buf)
			buf = nextBuf
		}
		nRead, readErr := r.Read(buf[used:])
		used += nRead
		if used == size {
			break
		}
		if readErr != nil {
			if readErr == io.EOF {
				return nil, nLength + int64(used), io.ErrUnexpectedEOF
			}
			return nil, nLength + int64(used), readErr
		}
	}

	nPadding, err := readPadding(r, length)
	if err != nil {
		return nil, nLength + int64(used) + nPadding, err
	}
	return buf, nLength + int64(used) + nPadding, nil
}

// WriteVariableLengthOpaque writes a variable-length opaque value to an
// XDR stream.
func WriteVariableLengthOpaque(w io.Writer, maximumSizeBytes uint32, b []byte) (int64, error) {
	if uint64(len(b)) > uint64(maximumSizeBytes) {
		return 0, fmt.Errorf("size of %d bytes exceeds field's maximum of %d bytes", len(b), maximumSizeBytes)
	}
	nLength, err := WriteUnsignedInt(w, uint32(len(b)))
	if err != nil {
		return nLength, err
	}
	nBody, err := WriteFixedLengthOpaque(w, b)
	return nLength + nBody, err
}


func copyVariableLengthOpaque(r io.Reader, w io.Writer, maximumSizeBytes uint32) (int64, error) {
	length, nLength, err := ReadUnsignedInt(r)
	if err != nil {
		return nLength, err
	}
	if length > maximumSizeBytes {
		return nLength, fmt.Errorf("size of %d bytes exceeds field's maximum of %d bytes", length, maximumSizeBytes)
	}
	nBody, err := io.CopyN(w, r, int64(length))
	if err != nil {
		if err == io.EOF {
			return nLength + nBody, io.ErrUnexpectedEOF
		}
		return nLength + nBody, err
	}
	nPadding, err := readPadding(r, length)
	return nLength + nBody + nPadding, err
}
