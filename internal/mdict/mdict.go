package mdict

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type MDict struct {
	Header  *Header
	entries []EntryIndex
	rr      *RecordReader
	file    *os.File
}

type Entry struct {
	Keyword string
	Record  []byte
}

func Open(path string) (*MDict, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	hdr, err := ReadHeader(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	entries, err := ReadIndex(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("index: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].KeywordLower < entries[j].KeywordLower
	})
	rr, err := OpenRecordReader(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("records: %w", err)
	}
	return &MDict{
		Header:  hdr,
		entries: entries,
		rr:      rr,
		file:    f,
	}, nil
}

func (d *MDict) Lookup(keyword string) (*Entry, bool) {
	lower := strings.ToLower(keyword)
	idx := sort.Search(len(d.entries), func(i int) bool {
		return d.entries[i].KeywordLower >= lower
	})
	if idx < len(d.entries) && strings.EqualFold(d.entries[idx].Keyword, keyword) {
		rec, err := d.rr.Read(d.entries[idx].RecordOffset)
		if err != nil {
			return nil, false
		}
		return &Entry{
			Keyword: d.entries[idx].Keyword,
			Record:  rec,
		}, true
	}
	return nil, false
}

func (d *MDict) LookupSubstring(query string, limit int) []*Entry {
	lower := strings.ToLower(query)
	if limit <= 0 {
		limit = 20
	}
	var results []*Entry
	for i := 0; i < len(d.entries) && len(results) < limit; i++ {
		if strings.Contains(d.entries[i].KeywordLower, lower) {
			rec, err := d.rr.Read(d.entries[i].RecordOffset)
			if err != nil {
				continue
			}
			if isRedirect(rec) {
				continue
			}
			results = append(results, &Entry{
				Keyword: d.entries[i].Keyword,
				Record:  rec,
			})
		}
	}
	return results
}

func isRedirect(rec []byte) bool {
	return len(rec) >= 8 && string(rec[:8]) == "@@@LINK="
}

func (d *MDict) Entries() int { return len(d.entries) }

func (d *MDict) Close() error { return d.file.Close() }
