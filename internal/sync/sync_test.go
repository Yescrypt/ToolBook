// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/store"
)

func mustGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runGit(context.Background(), dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

// setupFakeRemote builds a bare "upstream" repo under <tmp>/acme/toolbook.git
// and a working clone with an initial commit on main, so remoteOwnerRepo
// resolves "acme/toolbook" from the local path exactly like a real GitHub
// remote would from its URL.
func setupFakeRemote(t *testing.T) (repoPath, bareDir string) {
	t.Helper()
	root := t.TempDir()
	bareDir = filepath.Join(root, "acme", "toolbook.git")
	if err := os.MkdirAll(filepath.Dir(bareDir), 0o755); err != nil {
		t.Fatal(err)
	}
	mustGit(t, root, "init", "--bare", bareDir)

	repoPath = filepath.Join(root, "work")
	mustGit(t, root, "clone", bareDir, repoPath)
	mustGit(t, repoPath, "config", "user.email", "test@example.com")
	mustGit(t, repoPath, "config", "user.name", "Test")
	mustGit(t, repoPath, "checkout", "-b", "main")
	if err := os.WriteFile(filepath.Join(repoPath, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, repoPath, "add", "README.md")
	mustGit(t, repoPath, "commit", "-m", "init")
	mustGit(t, repoPath, "push", "-u", "origin", "main")
	return repoPath, bareDir
}

func setupStoreWithDirtyTool(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	dataDir, err := filepath.Abs(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatal(err)
	}
	if err := importer.Dir(ctx, st, dataDir); err != nil {
		t.Fatal(err)
	}
	tool, err := st.GetTool(ctx, "git")
	if err != nil {
		t.Fatal(err)
	}
	tool.Description.EN = "Edited by sync test."
	if err := st.UpdateTool(ctx, tool); err != nil {
		t.Fatal(err)
	}
	return st
}

// fakeGithub returns an httptest server standing in for api.github.com:
// no open PR ever exists, and creating one succeeds once.
func fakeGithub(t *testing.T, owner, repo string) (*httptest.Server, *bool) {
	t.Helper()
	created := false
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("GET /repos/%s/%s/pulls", owner, repo), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc(fmt.Sprintf("POST /repos/%s/%s/pulls", owner, repo), func(w http.ResponseWriter, r *http.Request) {
		created = true
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"number":1,"html_url":"https://github.com/%s/%s/pull/1","state":"open"}`, owner, repo)
	})
	return httptest.NewServer(mux), &created
}

func TestRunFullSync(t *testing.T) {
	if testing.Short() {
		t.Skip("walks the whole data/ tree; too slow under -race, run without -short")
	}
	repoPath, bareDir := setupFakeRemote(t)
	st := setupStoreWithDirtyTool(t)
	ctx := context.Background()

	dirty, err := st.IsDirty(ctx)
	if err != nil || !dirty {
		t.Fatalf("expected dirty rows before sync, dirty=%v err=%v", dirty, err)
	}

	mainBefore := mustGit(t, bareDir, "rev-parse", "refs/heads/main")

	gh, created := fakeGithub(t, "acme", "toolbook")
	defer gh.Close()

	res, err := Run(ctx, st, Config{
		RepoPath: repoPath, Remote: "origin", Base: "main", Branch: "data-sync",
		Upstream: "acme/toolbook", Token: "faketoken", APIBase: gh.URL,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Status != StatusSuccess {
		t.Fatalf("status = %q, message = %q", res.Status, res.Message)
	}
	if res.CommitSHA == "" {
		t.Error("expected a commit SHA")
	}
	wantPR := "https://github.com/acme/toolbook/pull/1"
	if res.PRURL != wantPR {
		t.Errorf("PRURL = %q, want %q", res.PRURL, wantPR)
	}
	if !*created {
		t.Error("expected createPR to be called")
	}

	if dirty, err := st.IsDirty(ctx); err != nil || dirty {
		t.Errorf("expected dirty cleared after sync, dirty=%v err=%v", dirty, err)
	}

	// main must never move — only the sync branch gets pushed to.
	mainAfter := mustGit(t, bareDir, "rev-parse", "refs/heads/main")
	if mainAfter != mainBefore {
		t.Fatalf("refs/heads/main changed: %s -> %s (sync must never push to base)", mainBefore, mainAfter)
	}
	branchSHA := mustGit(t, bareDir, "rev-parse", "refs/heads/data-sync")
	if branchSHA != res.CommitSHA {
		t.Errorf("refs/heads/data-sync = %s, want %s", branchSHA, res.CommitSHA)
	}

	// a second run with nothing dirty is a no-op and still never touches main.
	res2, err := Run(ctx, st, Config{
		RepoPath: repoPath, Remote: "origin", Base: "main", Branch: "data-sync",
		Upstream: "acme/toolbook", Token: "faketoken", APIBase: gh.URL,
	})
	if err != nil || res2.Status != StatusNoChanges {
		t.Fatalf("second run = %+v, err=%v, want no_changes", res2, err)
	}
	if mainAfter2 := mustGit(t, bareDir, "rev-parse", "refs/heads/main"); mainAfter2 != mainBefore {
		t.Fatalf("refs/heads/main changed on second run: %s -> %s", mainBefore, mainAfter2)
	}
}

func TestRunRejectsDirtyWorkingTree(t *testing.T) {
	repoPath, _ := setupFakeRemote(t)
	st := setupStoreWithDirtyTool(t)
	ctx := context.Background()

	if err := os.WriteFile(filepath.Join(repoPath, "uncommitted.txt"), []byte("oops"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Run(ctx, st, Config{
		RepoPath: repoPath, Remote: "origin", Base: "main", Branch: "data-sync",
		Upstream: "acme/toolbook", Token: "faketoken",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Status != StatusError {
		t.Fatalf("status = %q, want error", res.Status)
	}

	// dirty rows are left set so the next sync retries.
	if dirty, err := st.IsDirty(ctx); err != nil || !dirty {
		t.Errorf("expected dirty rows preserved after a failed sync, dirty=%v err=%v", dirty, err)
	}
}

func TestRunNoChangesWhenNothingDirty(t *testing.T) {
	repoPath, _ := setupFakeRemote(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()

	res, err := Run(context.Background(), st, Config{RepoPath: repoPath, Remote: "origin", Base: "main", Branch: "data-sync"})
	if err != nil || res.Status != StatusNoChanges {
		t.Fatalf("Run = %+v, err=%v, want no_changes", res, err)
	}
}
