// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// Dir validates every data/tools/*.json and data/workflows/*.json file
// under root (SPEC §15.1 `toolbook validate data/`). Tool files are
// checked first so workflow steps can be checked against the resulting
// set of known command IDs (E_WORKFLOW_REF).
func Dir(root string, opts Options) (*Report, error) {
	report := &Report{}

	toolFiles, err := jsonFilesIn(filepath.Join(root, "tools"))
	if err != nil {
		return nil, err
	}
	workflowFiles, err := jsonFilesIn(filepath.Join(root, "workflows"))
	if err != nil {
		return nil, err
	}

	opts.KnownCommands = map[string]model.Risk{}
	idOrigin := map[string]string{} // id -> file it was first seen in

	for _, path := range toolFiles {
		name := filepath.Base(path)
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("validate: read %s: %w", path, err)
		}
		file, findings := ValidateToolFile(name, raw, opts)
		report.Findings = append(report.Findings, findings...)
		if file == nil {
			continue
		}
		for _, cmd := range file.Commands {
			if cmd.ID == "" {
				continue
			}
			if origin, dup := idOrigin[cmd.ID]; dup {
				report.add(newFinding(name, "", EID, "ID %s allaqachon %s faylida ishlatilgan", cmd.ID, origin))
				continue
			}
			idOrigin[cmd.ID] = name
			opts.KnownCommands[cmd.ID] = cmd.Risk
		}
	}

	for _, path := range workflowFiles {
		name := filepath.Base(path)
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("validate: read %s: %w", path, err)
		}
		_, findings := ValidateWorkflowFile(name, raw, opts)
		report.Findings = append(report.Findings, findings...)
	}

	return report, nil
}

// jsonFilesIn lists the *.json files directly inside dir, sorted, or an
// empty slice if dir does not exist.
func jsonFilesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("validate: read dir %s: %w", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
