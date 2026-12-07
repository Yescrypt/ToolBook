// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/store"
)

const toolFixture = `{
  "$schema": "../../schema/tool.v1.json",
  "schema_version": 1,
  "tool": {"slug": "nmap", "name": "Nmap", "section": "scanning", "description": {"en": "Scanner"},
    "os": ["linux"]},
  "categories": [{"slug": "a", "order": 1, "name": {"en": "A"}}],
  "commands": [{"id": "01JDZ8Q8K2V9X3T6N4M7P5R2CB", "category": "a", "title": {"en": "T"},
    "command": "nmap -sV {{IP}}", "explanation": {"en": {"summary": "S"}},
    "targets": ["ip"], "risk": "noisy", "created": "2026-11-28", "updated": "2026-11-28"}]
}`

const evilSVG = `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script><path onclick="x" d="M0 0" fill="red"/></svg>`

func openBackupTestStore(t *testing.T) *store.Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func buildZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImportHappyPath(t *testing.T) {
	s := openBackupTestStore(t)
	dataDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dataDir, "uploads", "icons"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	zipData := buildZip(t, map[string]string{
		"manifest.json":        `{"app_version":"test","schema_version":1,"created":"2026-01-01","includes_local_only":false}`,
		"data/tools/nmap.json": toolFixture,
		"icons/nmap.svg":       evilSVG,
	})

	dry, err := Import(ctx, s, dataDir, zipData, true)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if dry.ToolsAdded != 1 || len(dry.Errors) != 0 {
		t.Fatalf("dry run report: %+v", dry)
	}
	if exists, _ := s.ActiveToolExists(ctx, "nmap"); exists {
		t.Fatal("dry run must not write anything")
	}

	real, err := Import(ctx, s, dataDir, zipData, false)
	if err != nil {
		t.Fatalf("real run: %v", err)
	}
	if real.ToolsAdded != 1 || real.IconsRestored != 1 || len(real.Errors) != 0 {
		t.Fatalf("real run report: %+v", real)
	}
	if exists, _ := s.ActiveToolExists(ctx, "nmap"); !exists {
		t.Fatal("tool was not imported")
	}
	tool, err := s.GetTool(ctx, "nmap")
	if err != nil {
		t.Fatal(err)
	}
	if tool.Icon == nil || tool.Icon.Type != "upload" {
		t.Fatalf("icon not set to upload: %+v", tool.Icon)
	}
	iconBytes, err := os.ReadFile(filepath.Join(dataDir, "uploads", "icons", "nmap.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(iconBytes), "script") || strings.Contains(string(iconBytes), "onclick") {
		t.Fatalf("icon on disk was not sanitized: %s", iconBytes)
	}

	// Re-importing must update, not duplicate.
	again, err := Import(ctx, s, dataDir, zipData, false)
	if err != nil {
		t.Fatal(err)
	}
	if again.ToolsAdded != 0 || again.ToolsUpdated != 1 {
		t.Fatalf("re-import report: %+v", again)
	}
}

func TestImportRejectsZipSlip(t *testing.T) {
	s := openBackupTestStore(t)
	dataDir := t.TempDir()
	cases := []string{
		"../../../etc/passwd",
		"data/tools/../../../evil.json",
		"/etc/passwd",
		"icons/../../../outside.svg",
	}
	for _, name := range cases {
		zipData := buildZip(t, map[string]string{name: "x"})
		if _, err := Import(context.Background(), s, dataDir, zipData, false); err == nil {
			t.Errorf("entry %q: expected zip-slip rejection, got none", name)
		}
	}
	// Nothing outside dataDir/uploads/icons should ever have been touched.
	if _, err := os.Stat(filepath.Join(filepath.Dir(dataDir), "evil.json")); err == nil {
		t.Fatal("zip-slip entry escaped the data directory")
	}
}

func TestImportRejectsEntryOutsideAllowedDirs(t *testing.T) {
	s := openBackupTestStore(t)
	dataDir := t.TempDir()
	zipData := buildZip(t, map[string]string{"something/else.txt": "x"})
	if _, err := Import(context.Background(), s, dataDir, zipData, false); err == nil {
		t.Fatal("expected rejection of an entry outside data/tools, data/workflows, icons, local")
	}
}

func TestImportLocalOnlyRestore(t *testing.T) {
	s := openBackupTestStore(t)
	dataDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dataDir, "uploads", "icons"), 0o700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	zipData := buildZip(t, map[string]string{
		"local/favorites.json": `[{"command_id":"a","added":"2026-01-01T00:00:00Z"}]`,
		"local/settings.json":  `{"lang":"uz"}`,
	})
	report, err := Import(ctx, s, dataDir, zipData, false)
	if err != nil {
		t.Fatal(err)
	}
	if !report.LocalOnlyRestored {
		t.Fatalf("report: %+v", report)
	}
	favs, err := s.AllFavoritesRaw(ctx)
	if err != nil || len(favs) != 1 || favs[0].CommandID != "a" {
		t.Fatalf("favorites not restored: %v %v", favs, err)
	}
	settings, err := s.AllSettings(ctx)
	if err != nil || settings["lang"] != "uz" {
		t.Fatalf("settings not restored: %v %v", settings, err)
	}
}

func TestImportInvalidToolFileIsReportedNotFatal(t *testing.T) {
	s := openBackupTestStore(t)
	dataDir := t.TempDir()
	zipData := buildZip(t, map[string]string{
		"data/tools/broken.json": `{"not": "a valid tool file"}`,
	})
	report, err := Import(context.Background(), s, dataDir, zipData, false)
	if err != nil {
		t.Fatalf("a single bad file should not fail the whole import: %v", err)
	}
	if len(report.Errors) == 0 {
		t.Fatal("expected a reported error for the broken file")
	}
}
