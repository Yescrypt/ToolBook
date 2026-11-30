// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

package importer_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func TestImportRoundTripAndSourceGuard(t *testing.T) {
	data := t.TempDir()
	_ = os.MkdirAll(filepath.Join(data, "tools"), 0o755)
	body := `{"schema_version":1,"tool":{"slug":"x","name":"X","section":"web","description":{"en":"d"},"os":["linux"]},
"categories":[{"slug":"c","order":1,"name":{"en":"C"}}],
"commands":[{"id":"01JDZ8Q8K2V9X3T6N4M7P5R2CC","category":"c","title":{"en":"t"},"command":"curl {{URL}}","explanation":{"en":{"summary":"s"}},"risk":"passive"}]}`
	if err := os.WriteFile(filepath.Join(data, "tools", "x.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	if err := importer.Dir(ctx, s, data); err != nil {
		t.Fatal(err)
	}
	files, err := s.ToolFiles(ctx)
	if err != nil || len(files) != 1 || len(files[0].Commands) != 1 || files[0].Commands[0].Command != "curl {{URL}}" {
		t.Fatalf("round trip failed: %v %+v", err, files)
	}
}
