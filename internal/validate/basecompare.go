// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// CompareBase runs DetectIDChanged for every tool file present in both
// headDir and baseDir — two plain, already-checked-out directories (e.g.
// data/ and a `git show <base>:data` export the CI workflow produces
// itself; this package never execs git — CLAUDE.md restricts that to
// internal/sync). A file present on only one side is skipped: a brand-new
// file has nothing to compare against, and a removed file's ids are not
// "changed".
func CompareBase(headDir, baseDir string) ([]Finding, error) {
	headFiles, err := jsonFilesIn(filepath.Join(headDir, "tools"))
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, headPath := range headFiles {
		name := filepath.Base(headPath)
		basePath := filepath.Join(baseDir, "tools", name)
		if _, err := os.Stat(basePath); err != nil {
			continue
		}
		head, err := parseToolFile(headPath)
		if err != nil {
			return nil, err
		}
		base, err := parseToolFile(basePath)
		if err != nil {
			return nil, err
		}
		findings = append(findings, DetectIDChanged(name, base, head)...)
	}
	return findings, nil
}

func parseToolFile(path string) (*model.ToolFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("validate: read %s: %w", path, err)
	}
	var f model.ToolFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("validate: parse %s: %w", path, err)
	}
	return &f, nil
}
