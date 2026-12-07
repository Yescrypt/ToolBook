// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package importer loads data/tools/*.json and data/workflows/*.json into
// the store as source='core' rows (SPEC §6.8).
package importer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// Dir imports every tool and workflow file under the directory root.
func Dir(ctx context.Context, s *store.Store, root string) error {
	return FS(ctx, s, os.DirFS(root))
}

// FS imports every tool and workflow file of fsys (tools/*.json,
// workflows/*.json). Missing subdirectories are skipped. Local and override
// rows are never overwritten (store.UpsertToolFile).
func FS(ctx context.Context, s *store.Store, fsys fs.FS) error {
	_, err := load(ctx, s, fsys)
	return err
}

// load upserts everything in fsys and returns what it contained.
func load(ctx context.Context, s *store.Store, fsys fs.FS) (store.CoreKeep, error) {
	keep := store.CoreKeep{Tools: map[string]bool{}, Commands: map[string]bool{}, Categories: map[string]bool{}, Workflows: map[string]bool{}}
	tools, err := fs.Glob(fsys, "tools/*.json")
	if err != nil {
		return keep, fmt.Errorf("importer: glob tools: %w", err)
	}
	for _, p := range tools {
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return keep, fmt.Errorf("importer: read %s: %w", p, err)
		}
		var f model.ToolFile
		if err := json.Unmarshal(raw, &f); err != nil {
			return keep, fmt.Errorf("importer: parse %s: %w", p, err)
		}
		if err := s.UpsertToolFile(ctx, SanitizeTool(f)); err != nil {
			return keep, fmt.Errorf("importer: %s: %w", p, err)
		}
		keep.Tools[f.Tool.Slug] = true
		for _, c := range f.Categories {
			keep.Categories[f.Tool.Slug+"/"+c.Slug] = true
		}
		for _, c := range f.Commands {
			keep.Commands[c.ID] = true
		}
	}
	wfs, err := fs.Glob(fsys, "workflows/*.json")
	if err != nil {
		return keep, fmt.Errorf("importer: glob workflows: %w", err)
	}
	for _, p := range wfs {
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return keep, fmt.Errorf("importer: read %s: %w", p, err)
		}
		var f model.WorkflowFile
		if err := json.Unmarshal(raw, &f); err != nil {
			return keep, fmt.Errorf("importer: parse %s: %w", p, err)
		}
		if err := s.UpsertWorkflow(ctx, SanitizeWorkflow(f.Workflow)); err != nil {
			return keep, fmt.Errorf("importer: %s: %w", p, err)
		}
		keep.Workflows[f.Slug] = true
	}
	return keep, nil
}

const coreHashKey = "core_data_hash"

// SyncCore imports the embedded core data when its hash differs from
// settings.core_data_hash (SPEC §6.8) and reports whether it did. Only core
// rows are touched, so a user's own and edited entries survive every update.
func SyncCore(ctx context.Context, s *store.Store, fsys fs.FS) (bool, error) {
	h, err := hashFS(fsys)
	if err != nil {
		return false, err
	}
	if h == "" { // nothing embedded (dev build before `make coredata`)
		return false, nil
	}
	if old, ok, err := s.GetSetting(ctx, coreHashKey); err != nil {
		return false, err
	} else if ok && old == h {
		return false, nil
	}
	keep, err := load(ctx, s, fsys)
	if err != nil {
		return false, err
	}
	if _, err := s.PruneCore(ctx, keep); err != nil {
		return false, err
	}
	return true, s.SetSetting(ctx, coreHashKey, h)
}

// hashFS is a stable digest of every tools/ and workflows/ JSON file.
func hashFS(fsys fs.FS) (string, error) {
	h := sha256.New()
	n := 0
	for _, pat := range []string{"tools/*.json", "workflows/*.json"} {
		names, err := fs.Glob(fsys, pat) // Glob returns sorted names
		if err != nil {
			return "", err
		}
		for _, name := range names {
			raw, err := fs.ReadFile(fsys, name)
			if err != nil {
				return "", err
			}
			_, _ = fmt.Fprintf(h, "%s\x00%d\x00", name, len(raw))
			_, _ = h.Write(raw)
			n++
		}
	}
	if n == 0 {
		return "", nil
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func lang(l model.LangText) model.LangText {
	return model.LangText{UZ: sanitize.Text(l.UZ), EN: sanitize.Text(l.EN)}
}

func body(b *model.ExplanationBody) *model.ExplanationBody {
	if b == nil {
		return nil
	}
	out := *b
	out.Summary = sanitize.Text(b.Summary)
	out.Example = sanitize.CommandText(b.Example)
	out.Notes = sanitize.Markdown(b.Notes)
	out.Flags = nil
	for _, f := range b.Flags {
		out.Flags = append(out.Flags, model.Flag{Flag: sanitize.CommandText(f.Flag), Desc: sanitize.Text(f.Desc)})
	}
	return &out
}

// SanitizeTool cleans every user-supplied text field of a tool file in
// place (copies slices so the caller's struct is never aliased) — shared
// by Dir and anything else that writes a tool file's content into the
// store (e.g. internal/backup's restore path).
func SanitizeTool(f model.ToolFile) model.ToolFile {
	f.Tool.Name = sanitize.Text(f.Tool.Name)
	f.Tool.Description = lang(f.Tool.Description)
	f.Tool.Homepage, f.Tool.Repo = upgradeHTTP(f.Tool.Homepage), upgradeHTTP(f.Tool.Repo)
	var install []model.Install
	for _, in := range f.Tool.Install {
		in.Command = sanitize.CommandText(in.Command)
		if strings.TrimSpace(in.Command) != "" { // an empty row would fail the schema later
			install = append(install, in)
		}
	}
	f.Tool.Install = install
	f.Categories = append([]model.Category(nil), f.Categories...)
	for i := range f.Categories {
		f.Categories[i].Name = lang(f.Categories[i].Name)
	}
	f.Commands = append([]model.Command(nil), f.Commands...)
	for i := range f.Commands {
		c := &f.Commands[i]
		c.Title = lang(c.Title)
		c.Command = sanitize.CommandText(c.Command)
		c.Author = sanitize.Text(c.Author)
		c.Explanation = model.Explanation{UZ: body(c.Explanation.UZ), EN: body(c.Explanation.EN)}
	}
	return f
}

// upgradeHTTP rewrites a plain http:// link to https://; the schema only allows https.
func upgradeHTTP(u string) string {
	if strings.HasPrefix(u, "http://") {
		return "https://" + strings.TrimPrefix(u, "http://")
	}
	return u
}

// SanitizeWorkflow cleans every user-supplied text field of a workflow in
// place — see SanitizeTool.
func SanitizeWorkflow(w model.Workflow) model.Workflow {
	w.Title, w.Description = lang(w.Title), lang(w.Description)
	w.Author = sanitize.Text(w.Author)
	w.Steps = append([]model.WorkflowStep(nil), w.Steps...)
	for i := range w.Steps {
		st := &w.Steps[i]
		st.Note = lang(st.Note)
		if st.Inline != nil {
			in := *st.Inline
			in.Command = sanitize.CommandText(in.Command)
			in.Title = lang(in.Title)
			st.Inline = &in
		}
	}
	return w
}
