// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package exporter writes the store back to data/tools and data/workflows
// as deterministic JSON (SPEC §13.3).
package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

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
