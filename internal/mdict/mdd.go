package mdict

import (
	"os"
	"strings"
)

type MDDEntry struct {
	Path string
	Data []byte
}

type MDD struct {
	entries []MDDEntry
	file    *os.File
}

func OpenMDD(path string) (*MDD, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	hdr, err := ReadHeader(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	_ = hdr
	entries, err := ReadIndex(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	rr, err := OpenRecordReader(f)
	if err != nil {
		f.Close()
		return nil, err
	}

	mddEntries := make([]MDDEntry, 0, len(entries))
	for _, ei := range entries {
		data, err := rr.Read(ei.RecordOffset)
		if err != nil {
			continue
		}
		p := strings.ReplaceAll(ei.Keyword, `\`, "/")
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		mddEntries = append(mddEntries, MDDEntry{
			Path: strings.ToLower(p),
			Data: data,
		})
	}
	return &MDD{entries: mddEntries, file: f}, nil
}

func (m *MDD) Lookup(path string) ([]byte, bool) {
	path = strings.ToLower(path)
	for _, e := range m.entries {
		if e.Path == path {
			return e.Data, true
		}
	}
	return nil, false
}

func (m *MDD) Close() error { return m.file.Close() }
