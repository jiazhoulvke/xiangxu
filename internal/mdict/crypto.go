package mdict

import (
	"encoding/binary"
	"math/bits"
)

// deriveKeyFromBlock derives the decryption key from a compressed block's 8-byte header.
// key = ripemd128(block[4:8] || [0x95, 0x36, 0x00, 0x00])
func deriveKeyFromBlock(blockHeader []byte) []byte {
	if len(blockHeader) < 8 {
		blockHeader = make([]byte, 8)
	}
	input := make([]byte, 8)
	input[0] = blockHeader[4]
	input[1] = blockHeader[5]
	input[2] = blockHeader[6]
	input[3] = blockHeader[7]
	input[4] = 0x95
	input[5] = 0x36
	input[6] = 0x00
	input[7] = 0x00
	return ripemd128(input)
}

// ripemd128 computes the RIPEMD-128 hash of the input data.
func ripemd128(data []byte) []byte {
	s := [4]uint32{0x67452301, 0xEFCDAB89, 0x98BADCFE, 0x10325476}

	n0 := [64]uint{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
		7, 4, 13, 1, 10, 6, 15, 3, 12, 0, 9, 5, 2, 14, 11, 8,
		3, 10, 14, 4, 9, 15, 8, 1, 2, 7, 0, 6, 13, 11, 5, 12,
		1, 9, 11, 10, 0, 8, 12, 4, 13, 3, 7, 15, 14, 5, 6, 2}
	r0 := [64]uint{11, 14, 15, 12, 5, 8, 7, 9, 11, 13, 14, 15, 6, 7, 9, 8,
		7, 6, 8, 13, 11, 9, 7, 15, 7, 12, 15, 9, 11, 7, 13, 12,
		11, 13, 6, 7, 14, 9, 13, 15, 14, 8, 13, 6, 5, 12, 7, 5,
		11, 12, 14, 15, 14, 15, 9, 8, 9, 14, 5, 6, 8, 6, 5, 12}
	n1 := [64]uint{5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3, 12,
		6, 11, 3, 7, 0, 13, 5, 10, 14, 15, 8, 12, 4, 9, 1, 2,
		15, 5, 1, 3, 7, 14, 6, 9, 11, 8, 12, 2, 10, 0, 4, 13,
		8, 6, 4, 1, 3, 11, 15, 0, 5, 12, 2, 13, 9, 7, 10, 14}
	r1 := [64]uint{8, 9, 9, 11, 13, 15, 15, 5, 7, 7, 8, 11, 14, 14, 12, 6,
		9, 13, 15, 7, 12, 8, 9, 11, 7, 7, 12, 7, 6, 15, 13, 11,
		9, 7, 15, 11, 8, 6, 6, 14, 12, 13, 5, 14, 13, 13, 7, 5,
		15, 5, 8, 11, 14, 14, 6, 14, 6, 9, 12, 9, 12, 5, 15, 8}

	origLen := uint64(len(data)) * 8
	data = append(data, 0x80)
	for len(data)%64 != 56 {
		data = append(data, 0)
	}
	lenBuf := make([]byte, 8)
	binary.LittleEndian.PutUint64(lenBuf, origLen)
	data = append(data, lenBuf...)

	for off := 0; off < len(data); off += 64 {
		var x [16]uint32
		block := data[off : off+64]
		for i := 0; i < 16; i++ {
			x[i] = binary.LittleEndian.Uint32(block[i*4:])
		}

		a, b, c, d := s[0], s[1], s[2], s[3]
		aa, bb, cc, dd := a, b, c, d

		var alpha uint32
		i := 0
		for i < 16 {
			alpha = a + (b ^ c ^ d) + x[n0[i]]
			alpha = bits.RotateLeft32(alpha, int(r0[i]))
			a, b, c, d = d, alpha, b, c

			alpha = aa + (cc ^ (dd & (bb ^ cc))) + x[n1[i]] + 0x50a28be6
			alpha = bits.RotateLeft32(alpha, int(r1[i]))
			aa, bb, cc, dd = dd, alpha, bb, cc
			i++
		}
		for i < 32 {
			alpha = a + (d ^ (b & (c ^ d))) + x[n0[i]] + 0x5a827999
			alpha = bits.RotateLeft32(alpha, int(r0[i]))
			a, b, c, d = d, alpha, b, c

			alpha = aa + (dd ^ (bb | ^cc)) + x[n1[i]] + 0x5c4dd124
			alpha = bits.RotateLeft32(alpha, int(r1[i]))
			aa, bb, cc, dd = dd, alpha, bb, cc
			i++
		}
		for i < 48 {
			alpha = a + (d ^ (b | ^c)) + x[n0[i]] + 0x6ed9eba1
			alpha = bits.RotateLeft32(alpha, int(r0[i]))
			a, b, c, d = d, alpha, b, c

			alpha = aa + (dd ^ (bb & (cc ^ dd))) + x[n1[i]] + 0x6d703ef3
			alpha = bits.RotateLeft32(alpha, int(r1[i]))
			aa, bb, cc, dd = dd, alpha, bb, cc
			i++
		}
		for i < 64 {
			alpha = a + (c ^ (d & (b ^ c))) + x[n0[i]] + 0x8f1bbcdc
			alpha = bits.RotateLeft32(alpha, int(r0[i]))
			a, b, c, d = d, alpha, b, c

			alpha = aa + (bb ^ cc ^ dd) + x[n1[i]]
			alpha = bits.RotateLeft32(alpha, int(r1[i]))
			aa, bb, cc, dd = dd, alpha, bb, cc
			i++
		}

		c = s[1] + c + dd
		s[1] = s[2] + d + aa
		s[2] = s[3] + a + bb
		s[3] = s[0] + b + cc
		s[0] = c
	}

	result := make([]byte, 16)
	for i, sv := range s {
		result[i*4] = byte(sv)
		result[i*4+1] = byte(sv >> 8)
		result[i*4+2] = byte(sv >> 16)
		result[i*4+3] = byte(sv >> 24)
	}
	return result
}
