package common

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"io"
)

var ErrDecompressionFailed = errors.New("failed to decompress data: all methods failed")

// Decompress attempts to decompress data using multiple methods (gzip, raw deflate, zlib)
// This is compatible with fflate library used by RisuAI
func Decompress(data []byte) ([]byte, error) {
	// Method 1: gzip
	if result, err := decompressGzip(data); err == nil {
		return result, nil
	}

	// Method 2: raw deflate
	if result, err := decompressRawDeflate(data); err == nil {
		return result, nil
	}

	// Method 3: zlib
	if result, err := decompressZlib(data); err == nil {
		return result, nil
	}

	return nil, ErrDecompressionFailed
}

func decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

func decompressRawDeflate(data []byte) ([]byte, error) {
	reader := flate.NewReader(bytes.NewReader(data))
	defer reader.Close()

	return io.ReadAll(reader)
}

func decompressZlib(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

// CompressGzip compresses data using gzip
func CompressGzip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)

	if _, err := writer.Write(data); err != nil {
		return nil, err
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
