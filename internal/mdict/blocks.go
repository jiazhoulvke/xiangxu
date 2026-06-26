package mdict

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
)

const (
	compNone = 0
	compZlib = 2
)

func readCompressedBlock(r io.Reader) ([]byte, error) {
	var compType uint32
	if err := binary.Read(r, binary.BigEndian, &compType); err != nil {
		return nil, fmt.Errorf("mdict: read comp type: %w", err)
	}
	if compType > 2 {
		return nil, fmt.Errorf("mdict: LZO not implemented")
	}
	var adler uint32
	binary.Read(r, binary.BigEndian, &adler)
	_ = adler
	data, _ := io.ReadAll(r)
	return decompressBlock(data, int(compType))
}

func decompressBlock(data []byte, compType int) ([]byte, error) {
	switch compType {
	case compNone:
		return data, nil
	case compZlib:
		zr, err := zlib.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("zlib: %w", err)
		}
		defer zr.Close()
		return io.ReadAll(zr)
	default:
		return nil, fmt.Errorf("unsupported compression %d", compType)
	}
}
// fastDecrypt implements MDX v2 fast encryption/decryption (symmetric XOR cipher).
func fastDecrypt(data []byte, key []byte) {
	if len(key) < 16 {
		return
	}
	var prev byte = 0x36
	for i := 0; i < len(data); i++ {
		b := data[i]
		t := (b>>4 | b<<4) & 0xff
		t = t ^ prev ^ byte(i&0xff) ^ key[i%16]
		prev = b
		data[i] = t
	}
}
