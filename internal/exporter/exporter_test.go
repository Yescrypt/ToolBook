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
