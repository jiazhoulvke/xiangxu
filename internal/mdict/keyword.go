package mdict

import (
	"bytes"
	"encoding/binary"
	"bufio"
	"fmt"
	"io"
	"unicode/utf16"
	"strings"
)

type EntryIndex struct {
	Keyword      string
	KeywordLower string
	RecordOffset uint64
}

func ReadIndex(r io.ReadSeeker) ([]EntryIndex, error) {
	var numBlocks, numEntries uint64
	var idxDecompLen, idxCompLen, blocksLen uint64
	var cksum uint32

	binary.Read(r, binary.BigEndian, &numBlocks)
	binary.Read(r, binary.BigEndian, &numEntries)
	binary.Read(r, binary.BigEndian, &idxDecompLen)
	binary.Read(r, binary.BigEndian, &idxCompLen)
	binary.Read(r, binary.BigEndian, &blocksLen)
	binary.Read(r, binary.BigEndian, &cksum)

	idxData := make([]byte, idxCompLen)
	if _, err := io.ReadFull(r, idxData); err != nil {
		return nil, fmt.Errorf("read key_index: %w", err)
	}

	idxDecomp, err := tryDecryptDecompress(idxData)
	if err != nil {
		return nil, fmt.Errorf("key_index: %w", err)
	}

	type blockMeta struct {
		entryCount uint64
		startWord  string
		endWord    string
		compSize   uint64
		decompSize uint64
	}

	buf := bytes.NewReader(idxDecomp)
	meta := make([]blockMeta, 0, numBlocks)
	for i := uint64(0); i < numBlocks; i++ {
		var m blockMeta
		var startLen, endLen uint16

		binary.Read(buf, binary.BigEndian, &m.entryCount)
		binary.Read(buf, binary.BigEndian, &startLen)
		startRaw := make([]byte, startLen)
		buf.Read(startRaw)
		m.startWord = decodeMdictString(startRaw)
		buf.ReadByte()

		binary.Read(buf, binary.BigEndian, &endLen)
		endRaw := make([]byte, endLen)
		buf.Read(endRaw)
		m.endWord = decodeMdictString(endRaw)
		buf.ReadByte()

		binary.Read(buf, binary.BigEndian, &m.compSize)
		binary.Read(buf, binary.BigEndian, &m.decompSize)
		meta = append(meta, m)
	}

	entries := make([]EntryIndex, 0, numEntries)
	for _, m := range meta {
		data := make([]byte, m.compSize)
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, fmt.Errorf("read key block: %w", err)
		}
		decomp, err := tryDecryptDecompress(data)
		if err != nil {
			return nil, fmt.Errorf("decompress key block: %w", err)
		}

		bb := bufio.NewReader(bytes.NewReader(decomp))
		for j := uint64(0); j < m.entryCount; j++ {
			var offset uint64
			binary.Read(bb, binary.BigEndian, &offset)
			kw, err := bb.ReadBytes(0)
			if err != nil {
				return nil, fmt.Errorf("read keyword: %w", err)
			}
			kw = kw[:len(kw)-1]
			entries = append(entries, EntryIndex{
				Keyword:      decodeMdictString(kw),
				KeywordLower: strings.ToLower(decodeMdictString(kw)),
				RecordOffset: offset,
			})
		}
	}

	_ = idxDecompLen
	return entries, nil
}

func tryDecryptDecompress(block []byte) ([]byte, error) {
	if len(block) < 8 {
		return nil, fmt.Errorf("block too small: %d", len(block))
	}

	compType := binary.LittleEndian.Uint32(block[0:4])
	decomp, err := decompressBlock(block[8:], int(compType))
	if err == nil && len(decomp) > 10 {
		return decomp, nil
	}

	// Try decrypt
	key := deriveKeyFromBlock(block)
	decrypted := make([]byte, len(block)-8)
	copy(decrypted, block[8:])
	fastDecrypt(decrypted, key)

	decomp, err = decompressBlock(decrypted, int(compType))
	if err != nil {
		return nil, fmt.Errorf("decrypt+decompress failed: %w", err)
	}
	return decomp, nil
}

func decodeMdictString(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if len(raw)%2 == 0 {
		u16 := make([]uint16, len(raw)/2)
		for i := 0; i < len(raw); i += 2 {
			u16[i/2] = uint16(raw[i]) | uint16(raw[i+1])<<8
		}
		return string(utf16.Decode(u16))
	}
	return string(raw)
}
