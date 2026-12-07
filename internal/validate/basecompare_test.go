// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"os"
	"path/filepath"
	"testing"
)

func writeToolDir(t *testing.T, raw []byte) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tools", "testtool.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCompareBase_IDChanged(t *testing.T) {
	base := baseTool()
	head := baseTool()
	head.Commands[0].ID = "01ARZ3NDEKTSV4RRFFQ69G5FBV" // same command text, different id

	baseDir := writeToolDir(t, marshal(t, base))
	headDir := writeToolDir(t, marshal(t, head))

	findings, err := CompareBase(headDir, baseDir)
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(findings, EIDChanged) {
		t.Errorf("findings = %v, want E_ID_CHANGED", findings)
	}
}

func TestCompareBase_OrdinaryEditDoesNotFire(t *testing.T) {
	base := baseTool()
	head := baseTool()
	head.Commands[0].Command = "testtool -y {{DOMAIN}}"

	baseDir := writeToolDir(t, marshal(t, base))
	headDir := writeToolDir(t, marshal(t, head))

	findings, err := CompareBase(headDir, baseDir)
	if err != nil {
		t.Fatal(err)
	}
	if hasCode(findings, EIDChanged) {
		t.Errorf("findings = %v, did not want E_ID_CHANGED for an ordinary edit", findings)
	}
}

func TestCompareBase_NewFileSkipped(t *testing.T) {
	baseDir := t.TempDir() // no tools/ at all — base has nothing yet
	headDir := writeToolDir(t, marshal(t, baseTool()))

	findings, err := CompareBase(headDir, baseDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("findings = %v, want none for a brand-new file", findings)
	}
}
