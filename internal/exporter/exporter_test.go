// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package exporter_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/exporter"
	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

const fixture = `{
  "$schema": "../../schema/tool.v1.json",
  "schema_version": 1,
  "tool": {"slug": "nmap", "name": "Nmap", "section": "scanning", "description": {"en": "Scanner <b>"},
    "icon": {"type": "simpleicons", "value": "nmap"}, "os": ["linux"], "tags": ["beginner", "real"]},
  "categories": [{"slug": "b", "order": 2, "name": {"en": "B"}}, {"slug": "a", "order": 2, "name": {"en": "A"}}],
  "commands": [{"id": "01JDZ8Q8K2V9X3T6N4M7P5R2CB", "category": "a", "title": {"en": "T"},
    "command": "nmap -sV {{IP}} && echo '<x>'", "explanation": {"en": {"summary": "S", "flags": [{"flag": "-sV", "desc": "d"}]}},
    "targets": ["ip"], "tags": ["beginner", "real"], "risk": "noisy", "created": "2026-11-28", "updated": "2026-11-28"}]
}`

func TestImportExportDeterministic(t *testing.T) {
	data := t.TempDir()
	if err := os.MkdirAll(filepath.Join(data, "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "tools", "nmap.json"), []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	for i := 0; i < 2; i++ { // second import proves upsert is idempotent
		if err := importer.Dir(ctx, s, data); err != nil {
			t.Fatal(err)
		}
	}
	var outs [2]string
	for i := range outs {
		outs[i] = t.TempDir()
		if err := exporter.Dir(ctx, s, outs[i]); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := os.ReadFile(filepath.Join(outs[0], "tools", "nmap.json"))
	b, _ := os.ReadFile(filepath.Join(outs[1], "tools", "nmap.json"))
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Fatal("exports differ or empty")
	}
	if !bytes.HasSuffix(a, []byte("}\n")) || bytes.HasSuffix(a, []byte("\n\n")) {
		t.Fatal("bad trailing newline")
	}
	for _, want := range []string{`"tags": [`, `"slug": "a"`, `"command": "nmap -sV {{IP}} && echo '<x>'"`} {
		if !bytes.Contains(a, []byte(want)) {
			t.Errorf("missing %q in:\n%s", want, a)
		}
	}
}

// Merge must take a linux-section upload icon, add a tool the repo lacks, and
// leave the repo's curated JSON for existing tools alone otherwise.
func TestMergeTakesIconsAndNewToolsOnly(t *testing.T) {
	ctx := context.Background()
	src := t.TempDir()
	mustWrite := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	alias := `{"schema_version":1,"tool":{"slug":"alias","name":"alias","section":"linux","description":{"en":"A"},"os":["linux"]},
  "categories":[{"slug":"a","order":1,"name":{"en":"A"}}],"commands":[]}`
	mustWrite(filepath.Join(src, "tools", "nmap.json"), fixture)
	mustWrite(filepath.Join(src, "tools", "alias.json"), alias)
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := importer.Dir(ctx, s, src); err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	mustWrite(filepath.Join(dataDir, "uploads", "icons", "alias.png"), "PNG")
	if err := s.SetToolIcon(ctx, "alias", model.Icon{Type: model.IconUpload, Value: "png"}); err != nil {
		t.Fatal(err)
	}

	repo := t.TempDir() // has alias (curated, hand-formatted), lacks nmap
	curated := "{\"schema_version\": 1, \"tool\": {\"slug\": \"alias\", \"name\": \"alias\", \"section\": \"linux\", \"description\": {\"en\": \"curated\"}, \"os\": [\"linux\"]}, \"categories\": [{\"slug\": \"a\", \"order\": 1, \"name\": {\"en\": \"A\"}}], \"commands\": []}\n"
	mustWrite(filepath.Join(repo, "tools", "alias.json"), curated)
	mustWrite(filepath.Join(repo, "icons", "alias.svg"), "old")

	r, err := exporter.Merge(ctx, s, dataDir, repo)
	if err != nil {
		t.Fatal(err)
	}
	if r.NewTools != 1 || r.Icons != 1 {
		t.Fatalf("result = %+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, "icons", "alias.png")); string(b) != "PNG" {
		t.Fatal("icon not copied")
	}
	if _, err := os.Stat(filepath.Join(repo, "icons", "alias.svg")); err == nil {
		t.Fatal("old icon extension kept")
	}
	a, _ := os.ReadFile(filepath.Join(repo, "tools", "alias.json"))
	if !bytes.Contains(a, []byte(`"curated"`)) || !bytes.Contains(a, []byte(`"type": "core"`)) {
		t.Fatalf("alias.json should keep curated text and point at the core icon:\n%s", a)
	}
	if _, err := os.Stat(filepath.Join(repo, "tools", "nmap.json")); err != nil {
		t.Fatal("new tool not written")
	}
	// A second run changes nothing.
	if r, err := exporter.Merge(ctx, s, dataDir, repo); err != nil || r != (exporter.MergeResult{}) {
		t.Fatalf("second merge = %+v, %v", r, err)
	}
}
