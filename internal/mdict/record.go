package mdict

import (
	"encoding/binary"
	"fmt"
	"io"
)

type RecordReader struct {
	r            io.ReadSeeker
	blocks       []recordBlock
	blocksOffset int64
}

type recordBlock struct {
	compSize   uint64
	decompSize uint64
	decompData []byte
}

func OpenRecordReader(r io.ReadSeeker) (*RecordReader, error) {
	var numBlocks, numEntries, indexLen, blocksLen uint64

	binary.Read(r, binary.BigEndian, &numBlocks)
	binary.Read(r, binary.BigEndian, &numEntries)
	binary.Read(r, binary.BigEndian, &indexLen)
	binary.Read(r, binary.BigEndian, &blocksLen)

	blocks := make([]recordBlock, numBlocks)
	for i := uint64(0); i < numBlocks; i++ {
		binary.Read(r, binary.BigEndian, &blocks[i].compSize)
		binary.Read(r, binary.BigEndian, &blocks[i].decompSize)
	}

	blocksOffset, _ := r.Seek(0, io.SeekCurrent)

	_ = indexLen
	_ = blocksLen
	_ = numEntries

	return &RecordReader{
		r:            r,
		blocks:       blocks,
		blocksOffset: blocksOffset,
	}, nil
}

func (rr *RecordReader) Read(offset uint64) ([]byte, error) {
	var cumOffset uint64
	for i, b := range rr.blocks {
		if offset < cumOffset+b.decompSize {
			if b.decompData == nil {
				rr.blocks[i].decompData = rr.loadBlock(i)
			}
			data := rr.blocks[i].decompData
			if data == nil {
				return nil, fmt.Errorf("failed to load block %d", i)
			}
			inBlock := offset - cumOffset
			if inBlock >= uint64(len(data)) {
				return nil, fmt.Errorf("offset %d beyond block", offset)
			}
			end := inBlock
			for end < uint64(len(data)) && data[end] != 0 {
				end++
			}
			if end > uint64(len(data)) {
				end = uint64(len(data))
			}
			return data[inBlock:end], nil
		}
		cumOffset += b.decompSize
	}
	return nil, fmt.Errorf("offset %d beyond all blocks", offset)
}

func (rr *RecordReader) loadBlock(i int) []byte {
	var fileOffset int64 = rr.blocksOffset
	for j := 0; j < i; j++ {
		fileOffset += int64(rr.blocks[j].compSize)
	}
	data := make([]byte, rr.blocks[i].compSize)
	if _, err := rr.r.Seek(fileOffset, io.SeekStart); err != nil {
		return nil
	}
	if _, err := io.ReadFull(rr.r, data); err != nil {
		return nil
	}
	decomp, err := tryDecryptDecompress(data)
	if err != nil {
		return nil
	}
	return decomp
}
