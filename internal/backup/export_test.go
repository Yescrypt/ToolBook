// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func seed(t *testing.T) (ctx context.Context, src *testEnv) {
	t.Helper()
	ctx = context.Background()
	s := openBackupTestStore(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "uploads", "icons"), 0o700); err != nil {
		t.Fatal(err)
	}
	zipData := buildZip(t, map[string]string{"data/tools/nmap.json": toolFixture})
	if _, err := Import(ctx, s, dir, zipData, false); err != nil {
		t.Fatal(err)
	}
	return ctx, &testEnv{s, dir}
}

func TestExportRoundTrip(t *testing.T) {
	ctx, a := seed(t)
	s := a.s
	if _, err := s.CreateWorkflow(ctx, model.Workflow{
		Slug: "wf", Title: model.LangText{EN: "W"}, Risk: model.RiskNoisy,
		Steps: []model.WorkflowStep{{Order: 1, CommandID: "01JDZ8Q8K2V9X3T6N4M7P5R2CB"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetToolIcon(ctx, "nmap", model.Icon{Type: model.IconUpload, Value: "svg"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.dir, "uploads", "icons", "nmap.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddTarget(ctx, "ip", "10.0.0.9", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(ctx, "test note", "body", []string{"tag1"}); err != nil {
		t.Fatal(err)
	}

	for _, withLocal := range []bool{false, true} {
		data, err := Export(ctx, s, a.dir, withLocal)
		if err != nil {
			t.Fatal(err)
		}
		zr, _ := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		names := map[string]bool{}
		for _, f := range zr.File {
			names[f.Name] = true
		}
		for _, n := range []string{"manifest.json", "data/tools/nmap.json", "data/workflows/wf.json", "icons/nmap.svg"} {
			if !names[n] {
				t.Fatalf("missing %s in %v", n, names)
			}
		}
		if names["local/targets.json"] != withLocal || names["local/notes.json"] != withLocal {
			t.Fatalf("withLocal=%v entries %v", withLocal, names)
		}

		s2 := openBackupTestStore(t)
		dir2 := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir2, "uploads", "icons"), 0o700); err != nil {
			t.Fatal(err)
		}
		rep, err := Import(ctx, s2, dir2, data, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Errors) != 0 || rep.ToolsAdded != 1 || rep.WorkflowsAdded != 1 || rep.IconsRestored != 1 || rep.LocalOnlyRestored != withLocal {
			t.Fatalf("withLocal=%v report %+v", withLocal, rep)
		}
		cmds, _ := s2.CommandsByTool(ctx, "nmap")
		if len(cmds) != 1 || cmds[0].Command != "nmap -sV {{IP}}" {
			t.Fatalf("commands: %+v", cmds)
		}
		notes, _, _ := s2.ListNotes(ctx, 1, "", "")
		switch {
		case !withLocal && len(notes) != 0:
			t.Fatalf("notes must not be restored without local-only data: %+v", notes)
		case withLocal && (len(notes) != 1 || notes[0].Title != "test note"):
			t.Fatalf("notes restored: %+v", notes)
		}
	}
}
