package mdict

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"io"

	"golang.org/x/net/html/charset"
)

type Header struct {
	GeneratedByEngineVersion string `xml:"GeneratedByEngineVersion,attr"`
	RequiredEngineVersion    string `xml:"RequiredEngineVersion,attr"`
	Encrypted                int    `xml:"Encrypted,attr"`
	Encoding                 string `xml:"Encoding,attr"`
	Format                   string `xml:"Format,attr"`
	KeyCaseSensitive         string `xml:"KeyCaseSensitive,attr"`
	Title                    string `xml:"Title,attr"`
	Description              string `xml:"Description,attr"`
	Compact                  string `xml:"Compact,attr"`
}

func ReadHeader(r io.ReadSeeker) (*Header, error) {
	var xmlLen uint32
	if err := binary.Read(r, binary.BigEndian, &xmlLen); err != nil {
		return nil, fmt.Errorf("mdict: read xml len: %w", err)
	}
	xmlBuf := make([]byte, xmlLen)
	if _, err := io.ReadFull(r, xmlBuf); err != nil {
		return nil, fmt.Errorf("mdict: read xml: %w", err)
	}
	dec, err := charset.NewReaderLabel("UTF-16LE", bytes.NewReader(xmlBuf))
	if err != nil {
		return nil, fmt.Errorf("mdict: charset: %w", err)
	}
	utf8Buf, _ := io.ReadAll(dec)
	var hdr Header
	if err := xml.Unmarshal(utf8Buf, &hdr); err != nil {
		return nil, fmt.Errorf("mdict: xml: %w", err)
	}
	if _, err := r.Seek(4, io.SeekCurrent); err != nil {
		return nil, fmt.Errorf("mdict: skip cksum: %w", err)
	}
	return &hdr, nil
}
