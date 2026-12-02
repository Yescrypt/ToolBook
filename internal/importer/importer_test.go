// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

package importer_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/model"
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

func TestSyncCoreUpdatesOnlyWhenChangedAndKeepsUserData(t *testing.T) {
	file := func(cmd string) string {
		return `{"schema_version":1,"tool":{"slug":"x","name":"X","section":"web","description":{"en":"d"},"os":["linux"]},
"categories":[{"slug":"c","order":1,"name":{"en":"C"}}],
"commands":[{"id":"01JDZ8Q8K2V9X3T6N4M7P5R2CC","category":"c","title":{"en":"t"},"command":"` + cmd + `","explanation":{"en":{"summary":"s"}},"risk":"passive"}]}`
	}
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	fsys := fstest.MapFS{"tools/x.json": {Data: []byte(file("curl {{URL}}"))}}

	if changed, err := importer.SyncCore(ctx, s, fsys); err != nil || !changed {
		t.Fatalf("first sync: changed=%v err=%v", changed, err)
	}
	if changed, err := importer.SyncCore(ctx, s, fsys); err != nil || changed {
		t.Fatalf("same data must not resync: changed=%v err=%v", changed, err)
	}
	// the user adds their own command to the tool
	if _, err := s.ImportBatch(ctx, store.ImportBatch{ToolSlug: "x", Add: []model.Command{{
		Category: "c", Title: model.LangText{EN: "mine"}, Command: "curl -I {{URL}}",
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "m"}}, Risk: model.RiskPassive,
	}}}); err != nil {
		t.Fatal(err)
	}
	// an update ships a changed core command
	fsys["tools/x.json"] = &fstest.MapFile{Data: []byte(file("curl -s {{URL}}"))}
	if changed, err := importer.SyncCore(ctx, s, fsys); err != nil || !changed {
		t.Fatalf("update sync: changed=%v err=%v", changed, err)
	}
	files, err := s.ToolFiles(ctx)
	if err != nil || len(files) != 1 {
		t.Fatalf("%v %+v", err, files)
	}
	got := map[string]bool{}
	for _, c := range files[0].Commands {
		got[c.Command] = true
	}
	if !got["curl -s {{URL}}"] || !got["curl -I {{URL}}"] || got["curl {{URL}}"] {
		t.Fatalf("core must update and user data must stay: %v", got)
	}
}
