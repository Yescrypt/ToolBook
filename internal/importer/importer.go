// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

// Package importer loads data/tools/*.json and data/workflows/*.json into
// the store as source='core' rows (SPEC §6.8).
package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/sanitize"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// Dir imports every tool and workflow file under root. Missing
// subdirectories are skipped.
func Dir(ctx context.Context, s *store.Store, root string) error {
	tools, err := filepath.Glob(filepath.Join(root, "tools", "*.json"))
	if err != nil {
		return fmt.Errorf("importer: glob tools: %w", err)
	}
	for _, p := range tools {
		raw, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("importer: read %s: %w", p, err)
		}
		var f model.ToolFile
		if err := json.Unmarshal(raw, &f); err != nil {
			return fmt.Errorf("importer: parse %s: %w", p, err)
		}
		if err := s.UpsertToolFile(ctx, SanitizeTool(f)); err != nil {
			return fmt.Errorf("importer: %s: %w", p, err)
		}
	}
	wfs, err := filepath.Glob(filepath.Join(root, "workflows", "*.json"))
	if err != nil {
		return fmt.Errorf("importer: glob workflows: %w", err)
	}
	for _, p := range wfs {
		raw, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("importer: read %s: %w", p, err)
		}
		var f model.WorkflowFile
		if err := json.Unmarshal(raw, &f); err != nil {
			return fmt.Errorf("importer: parse %s: %w", p, err)
		}
		if err := s.UpsertWorkflow(ctx, SanitizeWorkflow(f.Workflow)); err != nil {
			return fmt.Errorf("importer: %s: %w", p, err)
		}
	}
	return nil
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
	f.Tool.Install = append([]model.Install(nil), f.Tool.Install...)
	for i := range f.Tool.Install {
		f.Tool.Install[i].Command = sanitize.CommandText(f.Tool.Install[i].Command)
	}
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
