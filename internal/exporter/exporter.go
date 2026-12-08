// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package exporter writes the store back to data/tools and data/workflows
// as deterministic JSON (SPEC §13.3).
package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// Marshal renders v with 2-space indent, no HTML escaping and exactly one
// trailing newline.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil { // Encode appends the single "\n"
		return nil, err
	}
	return buf.Bytes(), nil
}

// Dir writes <out>/tools/<slug>.json and <out>/workflows/<slug>.json.
func Dir(ctx context.Context, s *store.Store, out string) error {
	tools, err := s.ToolFiles(ctx)
	if err != nil {
		return fmt.Errorf("exporter: %w", err)
	}
	wfs, err := s.WorkflowFiles(ctx)
	if err != nil {
		return fmt.Errorf("exporter: %w", err)
	}
	write := func(sub, slug string, v any) error {
		b, err := Marshal(v)
		if err != nil {
			return fmt.Errorf("exporter: marshal %s: %w", slug, err)
		}
		dir := filepath.Join(out, sub)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("exporter: %w", err)
		}
		if err := os.WriteFile(filepath.Join(dir, slug+".json"), b, 0o644); err != nil {
			return fmt.Errorf("exporter: %w", err)
		}
		return nil
	}
	for _, f := range tools {
		if err := write("tools", f.Tool.Slug, f); err != nil {
			return err
		}
	}
	for _, f := range wfs {
		if err := write("workflows", f.Slug, f); err != nil {
			return err
		}
	}
	return nil
}

// ToolFilesWithUploads is store.ToolFiles, except that a tool whose icon the
// user uploaded keeps it: the tool points at it as a "core" icon (the shape
// of the repo's curated data/icons set) and icons carries the file bytes,
// keyed "<slug>.<ext>". dataDir is the app's data directory.
func ToolFilesWithUploads(ctx context.Context, s *store.Store, dataDir string) ([]model.ToolFile, map[string][]byte, error) {
	tools, err := s.ToolFiles(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("exporter: %w", err)
	}
	// ToolFiles downgrades upload icons to letters, so read them separately.
	uploaded, err := s.UploadedIcons(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("exporter: %w", err)
	}
	icons := map[string][]byte{}
	for i := range tools {
		slug := tools[i].Tool.Slug
		ext, ok := uploaded[slug]
		if !ok {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dataDir, "uploads", "icons", slug+"."+ext))
		if err != nil {
			continue // missing file: keep the letter icon ToolFiles chose
		}
		icons[slug+"."+ext] = raw
		tools[i].Tool.Icon = &model.Icon{Type: model.IconCore, Value: ext}
	}
	return tools, icons, nil
}

// MergeResult counts what Merge changed.
type MergeResult struct{ NewTools, NewWorkflows, Icons int }

// Merge brings the local library into a repo data/ dir without overwriting
// the repo's curated JSON: tools and workflows the repo lacks are written
// whole, and for tools it already has only a new or changed uploaded icon is
// taken (the file in <out>/icons plus the tool's "icon" field). It is the
// maintainer's "app → repo" step: `toolbook export data/`.
func Merge(ctx context.Context, s *store.Store, dataDir, out string) (MergeResult, error) {
	var r MergeResult
	files, raw, err := ToolFilesWithUploads(ctx, s, dataDir)
	if err != nil {
		return r, err
	}
	wfs, err := s.WorkflowFiles(ctx)
	if err != nil {
		return r, fmt.Errorf("exporter: %w", err)
	}
	iconDir := filepath.Join(out, "icons")
	for _, dir := range []string{iconDir, filepath.Join(out, "tools"), filepath.Join(out, "workflows")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return r, fmt.Errorf("exporter: %w", err)
		}
	}
	writeJSON := func(path string, v any) error {
		b, err := Marshal(v)
		if err != nil {
			return fmt.Errorf("exporter: marshal %s: %w", path, err)
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return fmt.Errorf("exporter: %w", err)
		}
		return nil
	}
	for _, f := range files {
		slug := f.Tool.Slug
		path := filepath.Join(out, "tools", slug+".json")
		cur, readErr := os.ReadFile(path)
		isNew := errors.Is(readErr, fs.ErrNotExist)
		if readErr != nil && !isNew {
			return r, fmt.Errorf("exporter: %w", readErr)
		}
		var b []byte
		name := ""
		if f.Tool.Icon != nil && f.Tool.Icon.Type == model.IconCore {
			name = slug + "." + f.Tool.Icon.Value
			b = raw[name]
		}
		if b != nil {
			if old, _ := os.ReadFile(filepath.Join(iconDir, name)); !bytes.Equal(old, b) {
				olds, _ := filepath.Glob(filepath.Join(iconDir, slug+".*"))
				for _, o := range olds {
					if err := os.Remove(o); err != nil {
						return r, fmt.Errorf("exporter: %w", err)
					}
				}
				if err := os.WriteFile(filepath.Join(iconDir, name), b, 0o644); err != nil {
					return r, fmt.Errorf("exporter: %w", err)
				}
				r.Icons++
			}
		}
		if isNew {
			if err := writeJSON(path, f); err != nil {
				return r, err
			}
			r.NewTools++
			continue
		}
		if b == nil {
			continue // repo JSON stays the source of truth
		}
		var repo model.ToolFile
		if err := json.Unmarshal(cur, &repo); err != nil {
			return r, fmt.Errorf("exporter: %s: %w", path, err)
		}
		if repo.Tool.Icon != nil && *repo.Tool.Icon == *f.Tool.Icon {
			continue
		}
		repo.Tool.Icon = f.Tool.Icon
		if err := writeJSON(path, repo); err != nil {
			return r, err
		}
	}
	for _, w := range wfs {
		path := filepath.Join(out, "workflows", w.Slug+".json")
		if _, err := os.Stat(path); err == nil {
			continue
		}
		if err := writeJSON(path, w); err != nil {
			return r, err
		}
		r.NewWorkflows++
	}
	return r, nil
}
