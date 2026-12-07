// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/exporter"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// TestRealDataRoundTrips imports the repo's actual data/ directory and
// proves the pipeline is stable: export -> re-import that export ->
// export again produces byte-identical files (SPEC §20 P1 acceptance:
// "import -> export -> bayt-bayt bir xil").
func TestRealDataRoundTrips(t *testing.T) {
	if testing.Short() {
		t.Skip("walks the whole data/ tree; too slow under -race, run without -short")
	}
	repoData := filepath.Join("..", "..", "data")
	if _, err := os.Stat(filepath.Join(repoData, "tools")); os.IsNotExist(err) {
		t.Skip("no data/tools yet")
	}

	ctx := context.Background()

	s1, err := store.Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s1.Close() }()
	if err := Dir(ctx, s1, repoData); err != nil {
		t.Fatalf("import real data: %v", err)
	}
	out1 := t.TempDir()
	if err := exporter.Dir(ctx, s1, out1); err != nil {
		t.Fatalf("first export: %v", err)
	}

	s2, err := store.Open(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	if err := Dir(ctx, s2, out1); err != nil {
		t.Fatalf("re-import exported data: %v", err)
	}
	out2 := t.TempDir()
	if err := exporter.Dir(ctx, s2, out2); err != nil {
		t.Fatalf("second export: %v", err)
	}

	compareDirs(t, out1, out2)
}

func compareDirs(t *testing.T, a, b string) {
	t.Helper()
	for _, sub := range []string{"tools", "workflows"} {
		aEntries, _ := os.ReadDir(filepath.Join(a, sub))
		bEntries, _ := os.ReadDir(filepath.Join(b, sub))
		if len(aEntries) != len(bEntries) {
			t.Fatalf("%s: got %d files second export, want %d", sub, len(bEntries), len(aEntries))
		}
		for _, e := range aEntries {
			aBytes, err := os.ReadFile(filepath.Join(a, sub, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			bBytes, err := os.ReadFile(filepath.Join(b, sub, e.Name()))
			if err != nil {
				t.Fatalf("missing %s/%s in second export: %v", sub, e.Name(), err)
			}
			if string(aBytes) != string(bBytes) {
				t.Errorf("%s/%s differs between export 1 and export 2", sub, e.Name())
			}
		}
	}
}
