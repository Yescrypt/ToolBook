// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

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

func TestSyncCorePrunesWhatAReleaseDropped(t *testing.T) {
	file := func(slug string, ids ...string) string {
		cmds := ""
		for i, id := range ids {
			if i > 0 {
				cmds += ","
			}
			cmds += `{"id":"` + id + `","category":"c","title":{"en":"t"},"command":"curl ` + id + ` {{URL}}","explanation":{"en":{"summary":"s"}},"risk":"passive"}`
		}
		return `{"schema_version":1,"tool":{"slug":"` + slug + `","name":"X","section":"web","description":{"en":"d"},"os":["linux"]},
"categories":[{"slug":"c","order":1,"name":{"en":"C"}}],"commands":[` + cmds + `]}`
	}
	const a, b = "01JDZ8Q8K2V9X3T6N4M7P5R2AA", "01JDZ8Q8K2V9X3T6N4M7P5R2BB"
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	fsys := fstest.MapFS{
		"tools/x.json": {Data: []byte(file("x", a, b))},
		"tools/y.json": {Data: []byte(file("y", "01JDZ8Q8K2V9X3T6N4M7P5R2CC"))},
	}
	if _, err := importer.SyncCore(ctx, s, fsys); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportBatch(ctx, store.ImportBatch{ToolSlug: "y", Add: []model.Command{{
		Category: "c", Title: model.LangText{EN: "mine"}, Command: "curl -I {{URL}}",
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "m"}}, Risk: model.RiskPassive,
	}}}); err != nil {
		t.Fatal(err)
	}
	// the next release drops command b and the whole tool y
	delete(fsys, "tools/y.json")
	fsys["tools/x.json"] = &fstest.MapFile{Data: []byte(file("x", a))}
	if _, err := importer.SyncCore(ctx, s, fsys); err != nil {
		t.Fatal(err)
	}
	files, err := s.ToolFiles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cmds := map[string]int{}
	for _, f := range files {
		cmds[f.Tool.Slug] = len(f.Commands)
	}
	if cmds["x"] != 1 {
		t.Fatalf("dropped core command must go: %v", cmds)
	}
	if cmds["y"] != 1 {
		t.Fatalf("tool y must survive with only the user's command: %v", cmds)
	}
}

func TestSyncCoreSurvivesIDChangesAndUserDuplicates(t *testing.T) {
	file := func(id1, id2 string) string {
		return `{"schema_version":1,"tool":{"slug":"x","name":"X","section":"web","description":{"en":"d"},"os":["linux"]},
"categories":[{"slug":"c","order":1,"name":{"en":"C"}}],
"commands":[{"id":"` + id1 + `","category":"c","title":{"en":"t"},"command":"curl a {{URL}}","explanation":{"en":{"summary":"s"}},"risk":"passive"},
{"id":"` + id2 + `","category":"c","title":{"en":"t2"},"command":"curl b {{URL}}","explanation":{"en":{"summary":"s"}},"risk":"passive"}]}`
	}
	const old1, old2 = "01JDZ8Q8K2V9X3T6N4M7P5R2A1", "01JDZ8Q8K2V9X3T6N4M7P5R2A2"
	const new1, new2 = "01JDZ8Q8K2V9X3T6N4M7P5R2B1", "01JDZ8Q8K2V9X3T6N4M7P5R2B2"
	s, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	ctx := context.Background()
	fsys := fstest.MapFS{"tools/x.json": {Data: []byte(file(old1, old2))}}
	if _, err := importer.SyncCore(ctx, s, fsys); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFavorite(ctx, old1); err != nil {
		t.Fatal(err)
	}
	// the user adds their own command
	if _, err := s.ImportBatch(ctx, store.ImportBatch{ToolSlug: "x", Add: []model.Command{{
		Category: "c", Title: model.LangText{EN: "mine"}, Command: "curl c {{URL}}",
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "m"}}, Risk: model.RiskPassive,
	}}}); err != nil {
		t.Fatal(err)
	}
	// a release re-ids the same commands and also ships the user's "curl c"
	next := file(new1, new2)
	next = next[:len(next)-2] + `,{"id":"01JDZ8Q8K2V9X3T6N4M7P5R2B3","category":"c","title":{"en":"t3"},"command":"curl c {{URL}}","explanation":{"en":{"summary":"s"}},"risk":"passive"}]}`
	fsys["tools/x.json"] = &fstest.MapFile{Data: []byte(next)}
	if _, err := importer.SyncCore(ctx, s, fsys); err != nil {
		t.Fatalf("a changed id or a user duplicate must not abort startup: %v", err)
	}
	files, err := s.ToolFiles(ctx)
	if err != nil || len(files) != 1 {
		t.Fatalf("%v %+v", err, files)
	}
	ids := map[string]bool{}
	for _, c := range files[0].Commands {
		ids[c.ID] = true
	}
	if ids[old1] || ids[old2] || !ids[new1] || !ids[new2] {
		t.Fatalf("stale core ids must be replaced: %v", ids)
	}
	if len(files[0].Commands) != 3 { // 2 core + the user's own
		t.Fatalf("want 3 commands, got %d", len(files[0].Commands))
	}
	favs, _, err := s.ListFavorites(ctx, 1)
	if err != nil || len(favs) != 1 || favs[0].ID != new1 {
		t.Fatalf("the favorite must follow the command to its new id: %+v %v", favs, err)
	}
}
