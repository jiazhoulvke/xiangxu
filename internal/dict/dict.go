package dict

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"github.com/jiaozhouke/xiangxu/internal/mdict"
)

type DictInfo struct {
	Name    string
	mdx     *mdict.MDict
	mdd     *mdict.MDD
}

type Result struct {
	DictName string
	Record   []byte
}

type Manager struct {
	DictDir string
	dicts   []*DictInfo
}

func NewManager(dictDir string) *Manager {
	return &Manager{DictDir: dictDir}
}

func (m *Manager) Load() error {
	entries, err := os.ReadDir(m.DictDir)
	if err != nil {
		return fmt.Errorf("read dict dir %s: %w", m.DictDir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		matches, _ := filepath.Glob(filepath.Join(m.DictDir, dirName, "*.mdx"))
		if len(matches) == 0 {
			continue
		}
		mdxPath := matches[0]
		baseName := strings.TrimSuffix(filepath.Base(mdxPath), ".mdx")

		d, err := mdict.Open(mdxPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: load %s: %v\n", mdxPath, err)
			continue
		}

		di := &DictInfo{Name: dirName, mdx: d}

		mddPath := filepath.Join(m.DictDir, dirName, baseName+".mdd")
		if _, err := os.Stat(mddPath); err == nil {
			mdd, err := mdict.OpenMDD(mddPath)
			if err == nil {
				di.mdd = mdd
			} else {
				fmt.Fprintf(os.Stderr, "warn: load mdd %s: %v\n", mddPath, err)
			}
		}

		m.dicts = append(m.dicts, di)
		fmt.Fprintf(os.Stderr, "info: loaded %s (%d entries)\n", baseName, d.Entries())
	}
	return nil
}

func (m *Manager) Dicts() []*DictInfo { return m.dicts }

func (m *Manager) Lookup(query string) []Result {
	var results []Result
	for _, di := range m.dicts {
		matches := di.mdx.LookupSubstring(query, 10)
		for _, entry := range matches {
			results = append(results, Result{
				DictName: di.Name,
				Record:   entry.Record,
			})
		}
	}
	return results
}

func (m *Manager) LookupResource(dictName, path string) ([]byte, string, bool) {
	for _, di := range m.dicts {
		if di.Name != dictName || di.mdd == nil {
			continue
		}
		data, ok := di.mdd.Lookup(path)
		if ok {
			return data, mimeTypeByExt(path), true
		}
	}
	return nil, "", false
}

func (m *Manager) Close() {
	for _, di := range m.dicts {
		di.mdx.Close()
		if di.mdd != nil {
			di.mdd.Close()
		}
	}
}

func mimeTypeByExt(path string) string {
	switch {
	case strings.HasSuffix(path, ".css"):  return "text/css"
	case strings.HasSuffix(path, ".png"):  return "image/png"
	case strings.HasSuffix(path, ".jpg"), strings.HasSuffix(path, ".jpeg"): return "image/jpeg"
	case strings.HasSuffix(path, ".gif"):  return "image/gif"
	case strings.HasSuffix(path, ".svg"):  return "image/svg+xml"
	case strings.HasSuffix(path, ".js"):   return "application/javascript"
	case strings.HasSuffix(path, ".ttf"):  return "font/ttf"
	case strings.HasSuffix(path, ".mp3"):  return "audio/mpeg"
	case strings.HasSuffix(path, ".wav"):  return "audio/wav"
	default: return "application/octet-stream"
	}
}
