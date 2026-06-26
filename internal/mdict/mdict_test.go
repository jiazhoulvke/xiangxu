package mdict

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestLookupRealDicts(t *testing.T) {
	matches, _ := filepath.Glob("/home/jiazhoulvke/dict/*/*.mdx")
	if len(matches) == 0 { t.Skip("no dicts") }
	for _, fp := range matches {
		d, err := Open(fp)
		if err != nil { t.Fatal(err) }
		
		kw := d.entries[0].Keyword
		e, ok := d.Lookup(kw)
		if !ok { t.Fatalf("%s: lookup %q failed", filepath.Base(fp), kw) }
		if len(e.Record) == 0 { t.Error("empty record") }
		t.Logf("%s: %q -> %d bytes", filepath.Base(fp), kw, len(e.Record))
		
		e, ok = d.Lookup(strings.ToUpper(kw))
		if !ok && len(kw) >= 3 { t.Logf("  upper %q not found", strings.ToUpper(kw)) }
		
		_, ok = d.Lookup("__nonexistent__")
		if ok { t.Error("found nonexistent") }
		
		d.Close()
	}
}
