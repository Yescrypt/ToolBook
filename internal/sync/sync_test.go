// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // test-only fake object ids
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	stdsync "sync"
	"testing"
	"time"

	"github.com/Yescrypt/ToolBook/internal/importer"
	"github.com/Yescrypt/ToolBook/internal/store"
)

// fakeGit is a tiny in-memory GitHub: just enough of the REST API (repos,
// forks, refs, commits, trees, blobs, pulls, zipball) for Backup, Restore and
// Run, with git's real blob ids so the "skip unchanged" logic is exercised.
type fakeGit struct {
	mu         stdsync.Mutex
	login      string
	repos      map[string]*fakeRepo // "owner/name"
	blobs      map[string][]byte
	trees      map[string]map[string]string // tree id → flat path → blob sha
	commits    map[string][2]string         // commit sha → {tree, parent}
	pulls      []map[string]any
	failNextPR bool
	n          int
}

type fakeRepo struct {
	private bool
	fork    bool
	refs    map[string]string
}

func newFakeGit(login string) *fakeGit {
	g := &fakeGit{login: login, repos: map[string]*fakeRepo{}, blobs: map[string][]byte{},
		trees: map[string]map[string]string{}, commits: map[string][2]string{}}
	return g
}

func (g *fakeGit) id(prefix string) string {
	g.n++
	h := sha1.Sum([]byte(fmt.Sprintf("%s%d", prefix, g.n))) //nolint:gosec
	return hex.EncodeToString(h[:])
}

func (g *fakeGit) commit(files map[string]string, parent string) string {
	tid := g.id("tree")
	g.trees[tid] = files
	c := g.id("commit")
	g.commits[c] = [2]string{tid, parent}
	return c
}

// addRepo creates a repo whose main holds files (path → content).
func (g *fakeGit) addRepo(full string, private bool, files map[string]string) {
	flat := map[string]string{}
	for p, c := range files {
		sha := blobSHA([]byte(c))
		g.blobs[sha] = []byte(c)
		flat[p] = sha
	}
	g.repos[full] = &fakeRepo{private: private, refs: map[string]string{"main": g.commit(flat, "")}}
}

// files returns branch's content as path → content.
func (g *fakeGit) files(full, branch string) map[string]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]string{}
	for p, sha := range g.trees[g.commits[g.repos[full].refs[branch]][0]] {
		out[p] = string(g.blobs[sha])
	}
	return out
}

func (g *fakeGit) server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(g.handle))
	t.Cleanup(srv.Close)
	return srv
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (g *fakeGit) handle(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	repoJSON := func(full string, rp *fakeRepo) map[string]any {
		owner, name, _ := strings.Cut(full, "/")
		return map[string]any{"name": name, "full_name": full, "private": rp.private, "fork": rp.fork,
			"html_url": "https://github.test/" + full, "default_branch": "main", "owner": map[string]string{"login": owner}}
	}
	switch {
	case r.URL.Path == "/user":
		writeJSON(w, 200, map[string]string{"login": g.login})
		return
	case r.URL.Path == "/user/repos" && r.Method == http.MethodPost:
		full := g.login + "/" + body["name"].(string)
		g.addRepo(full, body["private"] == true, map[string]string{"README.md": "init\n"})
		writeJSON(w, 201, repoJSON(full, g.repos[full]))
		return
	}
	if len(parts) < 3 || parts[0] != "repos" {
		http.NotFound(w, r)
		return
	}
	full := parts[1] + "/" + parts[2]
	rp := g.repos[full]
	rest := strings.Join(parts[3:], "/")
	if rp == nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case rest == "" && r.Method == http.MethodGet:
		writeJSON(w, 200, repoJSON(full, rp))
	case rest == "forks":
		fork := g.login + "/" + parts[2]
		if g.repos[fork] == nil {
			g.repos[fork] = &fakeRepo{fork: true, refs: map[string]string{"main": rp.refs["main"]}}
		}
		writeJSON(w, 202, repoJSON(fork, g.repos[fork]))
	case strings.HasPrefix(rest, "git/ref/heads/"):
		sha, ok := rp.refs[strings.TrimPrefix(rest, "git/ref/heads/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, 200, map[string]any{"object": map[string]string{"sha": sha}})
	case strings.HasPrefix(rest, "git/refs/heads/") && r.Method == http.MethodPatch:
		name := strings.TrimPrefix(rest, "git/refs/heads/")
		if _, ok := rp.refs[name]; !ok {
			writeJSON(w, 422, map[string]string{"message": "Reference does not exist"})
			return
		}
		rp.refs[name] = body["sha"].(string)
		writeJSON(w, 200, map[string]string{})
	case rest == "git/refs" && r.Method == http.MethodPost:
		branch := strings.TrimPrefix(body["ref"].(string), "refs/heads/")
		if rp.refs[branch] != "" {
			writeJSON(w, 422, map[string]string{"message": "Reference already exists"})
			return
		}
		rp.refs[branch] = body["sha"].(string)
		writeJSON(w, 201, map[string]string{})
	case strings.HasPrefix(rest, "git/commits/"):
		c := g.commits[strings.TrimPrefix(rest, "git/commits/")]
		writeJSON(w, 200, map[string]any{"tree": map[string]string{"sha": c[0]}})
	case rest == "git/commits" && r.Method == http.MethodPost:
		c := g.id("commit")
		g.commits[c] = [2]string{body["tree"].(string), body["parents"].([]any)[0].(string)}
		writeJSON(w, 201, map[string]string{"sha": c})
	case strings.HasPrefix(rest, "git/blobs/") && r.Method == http.MethodGet:
		data, ok := g.blobs[strings.TrimPrefix(rest, "git/blobs/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, 200, map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(data)})
	case rest == "git/blobs" && r.Method == http.MethodPost:
		raw, _ := base64.StdEncoding.DecodeString(body["content"].(string))
		sha := blobSHA(raw)
		g.blobs[sha] = raw
		writeJSON(w, 201, map[string]string{"sha": sha})
	case rest == "git/trees" && r.Method == http.MethodPost:
		flat := map[string]string{}
		if b, ok := body["base_tree"].(string); ok {
			for p, s := range g.trees[b] {
				flat[p] = s
			}
		}
		for _, raw := range body["tree"].([]any) {
			e := raw.(map[string]any)
			p := e["path"].(string)
			switch {
			case e["content"] != nil:
				c := []byte(e["content"].(string))
				g.blobs[blobSHA(c)] = c
				flat[p] = blobSHA(c)
			case e["sha"] == nil:
				if _, ok := flat[p]; !ok {
					writeJSON(w, 422, map[string]string{"message": "cannot delete missing " + p})
					return
				}
				delete(flat, p)
			default:
				flat[p] = e["sha"].(string)
			}
		}
		tid := g.id("tree")
		g.trees[tid] = flat
		writeJSON(w, 201, map[string]string{"sha": tid})
	case strings.HasPrefix(rest, "git/trees/"):
		g.listTree(w, strings.TrimPrefix(rest, "git/trees/"), r.URL.Query().Get("recursive") == "1")
	case rest == "pulls" && r.Method == http.MethodGet:
		var open []map[string]any
		for _, p := range g.pulls {
			if p["head"] == r.URL.Query().Get("head") {
				open = append(open, p)
			}
		}
		writeJSON(w, 200, open)
	case rest == "pulls" && r.Method == http.MethodPost:
		if g.failNextPR {
			g.failNextPR = false
			writeJSON(w, 502, map[string]string{"message": "temporary failure"})
			return
		}
		pr := map[string]any{"number": len(g.pulls) + 1, "html_url": fmt.Sprintf("https://github.test/%s/pull/%d", full, len(g.pulls)+1),
			"state": "open", "head": body["head"]}
		g.pulls = append(g.pulls, pr)
		writeJSON(w, 201, pr)
	case strings.HasPrefix(rest, "compare/"):
		base, head, _ := strings.Cut(strings.TrimPrefix(rest, "compare/"), "...")
		forkOwner, branch, _ := strings.Cut(head, ":")
		baseCommit := rp.refs[base]
		headCommit := g.repos[forkOwner+"/"+parts[2]].refs[branch]
		ancestors := map[string]bool{}
		for commit := baseCommit; commit != ""; commit = g.commits[commit][1] {
			ancestors[commit] = true
		}
		mergeBase := headCommit
		for mergeBase != "" && !ancestors[mergeBase] {
			mergeBase = g.commits[mergeBase][1]
		}
		baseFiles := g.trees[g.commits[mergeBase][0]]
		headFiles := g.trees[g.commits[headCommit][0]]
		files := []map[string]string{}
		for p, sha := range headFiles {
			if baseFiles[p] == sha {
				continue
			}
			status := "added"
			if baseFiles[p] != "" {
				status = "modified"
			}
			files = append(files, map[string]string{"filename": p, "sha": sha, "status": status})
		}
		for p := range baseFiles {
			if headFiles[p] == "" {
				files = append(files, map[string]string{"filename": p, "status": "removed"})
			}
		}
		commits := 0
		for commit := headCommit; commit != "" && commit != mergeBase; commit = g.commits[commit][1] {
			commits++
		}
		writeJSON(w, 200, map[string]any{"total_commits": commits, "files": files, "merge_base_commit": map[string]string{"sha": mergeBase}})
	case strings.HasPrefix(rest, "zipball/"):
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for p, sha := range g.trees[g.commits[rp.refs[strings.TrimPrefix(rest, "zipball/")]][0]] {
			f, _ := zw.Create("owner-repo-abc123/" + p)
			_, _ = f.Write(g.blobs[sha])
		}
		_ = zw.Close()
		_, _ = w.Write(buf.Bytes())
	default:
		http.NotFound(w, r)
	}
}

// listTree serves "<tree>" (root) or "<tree>:<dir>" (a subdirectory) ids.
func (g *fakeGit) listTree(w http.ResponseWriter, id string, recursive bool) {
	tid, dir, _ := strings.Cut(id, ":")
	flat := g.trees[tid]
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	seen := map[string]bool{}
	var out []treeEntry
	for p, sha := range flat {
		if !strings.HasPrefix(p, prefix) {
			continue
		}
		rel := strings.TrimPrefix(p, prefix)
		if recursive {
			out = append(out, treeEntry{Path: rel, Type: "blob", SHA: sha})
			continue
		}
		if first, _, isDir := strings.Cut(rel, "/"); isDir {
			if !seen[first] {
				seen[first] = true
				out = append(out, treeEntry{Path: first, Type: "tree", SHA: tid + ":" + prefix + first})
			}
		} else {
			out = append(out, treeEntry{Path: rel, Type: "blob", SHA: sha})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	writeJSON(w, 200, map[string]any{"tree": out, "truncated": false})
}

// testStore imports just two real tool files, so tests stay fast.
func testStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	ctx := context.Background()
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"git", "nmap"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "data", "tools", slug+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "tools", slug+".json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := importer.Dir(ctx, st, src); err != nil {
		t.Fatal(err)
	}
	return st, t.TempDir()
}

func editTool(t *testing.T, st *store.Store, slug, desc string) {
	t.Helper()
	ctx := context.Background()
	tool, err := st.GetTool(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	tool.Description.EN = desc
	if err := st.UpdateTool(ctx, tool); err != nil {
		t.Fatal(err)
	}
}

func TestBlobSHAMatchesGit(t *testing.T) {
	// `printf 'hello\n' | git hash-object --stdin`
	if got := blobSHA([]byte("hello\n")); got != "ce013625030ba8dba906f756967f9e9ca394464a" {
		t.Fatalf("blobSHA = %s", got)
	}
}

func TestBackupCreatesPrivateRepoAndIsIncremental(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	if _, err := st.CreateNote(ctx, "XSS payloads", "<svg onload=alert(1)>", []string{"xss"}); err != nil {
		t.Fatal(err)
	}
	g := newFakeGit("alice")
	gh := newGithubClient(g.server(t).URL, "tok")

	res, err := Backup(ctx, st, dataDir, gh)
	if err != nil || res.Status != StatusSuccess {
		t.Fatalf("first backup: %+v, %v", res, err)
	}
	if !g.repos["alice/"+BackupRepoName].private {
		t.Fatal("backup repo must be private")
	}
	files := g.files("alice/"+BackupRepoName, "main")
	for _, want := range []string{"manifest.json", "data/tools/git.json", "data/tools/nmap.json", "local/notes.json", "README.md"} {
		if _, ok := files[want]; !ok {
			t.Errorf("backup is missing %s (have %d files)", want, len(files))
		}
	}
	if !strings.Contains(files["local/notes.json"], "XSS payloads") {
		t.Error("notes were not backed up")
	}

	if res, err := Backup(ctx, st, dataDir, gh); err != nil || res.Status != StatusNoChanges {
		t.Fatalf("unchanged backup should be a no-op: %+v, %v", res, err)
	}

	editTool(t, st, "git", "Changed after the first backup.")
	res, err = Backup(ctx, st, dataDir, gh)
	if err != nil || res.Status != StatusSuccess {
		t.Fatalf("second backup: %+v, %v", res, err)
	}
	if res.Files < 1 || res.Files > 2 { // the tool (+ manifest.json if its timestamp ticked)
		t.Errorf("second backup wrote %d files, want only the changed ones", res.Files)
	}
	if !strings.Contains(g.files("alice/"+BackupRepoName, "main")["data/tools/git.json"], "Changed after the first backup.") {
		t.Error("the edited tool was not backed up")
	}
}

func TestBackupRefusesPublicRepo(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	g := newFakeGit("alice")
	g.addRepo("alice/"+BackupRepoName, false, map[string]string{"README.md": "x"})
	_, err := Backup(ctx, st, dataDir, newGithubClient(g.server(t).URL, "tok"))
	if err != ErrBackupRepoPublic {
		t.Fatalf("want ErrBackupRepoPublic, got %v", err)
	}
}

func TestRestoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	if _, err := st.CreateNote(ctx, "keep me", "body", nil); err != nil {
		t.Fatal(err)
	}
	g := newFakeGit("alice")
	gh := newGithubClient(g.server(t).URL, "tok")
	if _, err := Restore(ctx, st, dataDir, gh, true); err != ErrNoBackup {
		t.Fatalf("restore before any backup: want ErrNoBackup, got %v", err)
	}
	if _, err := Backup(ctx, st, dataDir, gh); err != nil {
		t.Fatal(err)
	}

	fresh, freshDir := testStore(t)
	rep, err := Restore(ctx, fresh, freshDir, gh, false)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.LocalOnlyRestored || len(rep.Errors) != 0 {
		t.Fatalf("restore report: %+v", rep)
	}
	notes, _, err := fresh.ListNotes(ctx, 1, "", "")
	if err != nil || len(notes) != 1 || notes[0].Title != "keep me" {
		t.Fatalf("restored notes = %+v, %v", notes, err)
	}
}

func TestShareOpensPRWithOnlyChangedTools(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	g := newFakeGit("alice")
	g.addRepo("Yescrypt/ToolBook", false, map[string]string{
		"README.md": "upstream\n", "data/tools/nmap.json": "{}\n", "data/tools/git.json": "{}\n",
	})
	srv := g.server(t)
	if err := st.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	editTool(t, st, "git", "Shared edit.")
	cfg := Config{Upstream: "Yescrypt/ToolBook", Token: "tok", DataDir: dataDir, APIBase: srv.URL}

	res, err := Run(ctx, st, cfg)
	if err != nil || res.Status != StatusSuccess || res.PRURL == "" {
		t.Fatalf("share: %+v, %v", res, err)
	}
	files := g.files("alice/ToolBook", "data-sync")
	if !strings.Contains(files["data/tools/git.json"], "Shared edit.") {
		t.Error("PR branch is missing the edited tool")
	}
	if files["data/tools/nmap.json"] != "{}\n" {
		t.Error("an untouched tool was rewritten in the PR")
	}
	for p := range files {
		if strings.HasPrefix(p, "local/") {
			t.Fatalf("private data leaked into the public fork: %s", p)
		}
	}
	if dirty, _ := st.IsDirty(ctx); dirty {
		t.Error("dirty flags should be cleared after a successful share")
	}
	if res, err := Run(ctx, st, cfg); err != nil || res.Status != StatusNoChanges {
		t.Fatalf("second share should be a no-op: %+v, %v", res, err)
	}
}

func TestShareLeavesForkAndUpstreamWorkflowChangesOutOfPR(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	g := newFakeGit("alice")
	g.addRepo("Yescrypt/ToolBook", false, map[string]string{"data/tools/git.json": "{}\n"})
	main := g.repos["Yescrypt/ToolBook"]
	common := main.refs["main"]
	workflow := blobSHA([]byte("workflow metadata"))
	g.blobs[workflow] = []byte("workflow metadata")
	main.refs["main"] = g.commit(map[string]string{".github/workflows/ci.yml": workflow}, common)
	fork := g.commit(map[string]string{"personal.txt": workflow}, common)
	g.repos["alice/ToolBook"] = &fakeRepo{fork: true, refs: map[string]string{"main": fork}}
	srv := g.server(t)
	if err := st.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	editTool(t, st, "git", "Shared edit.")
	res, err := Run(ctx, st, Config{Upstream: "Yescrypt/ToolBook", Token: "tok", DataDir: dataDir, APIBase: srv.URL})
	if err != nil || res.Status != StatusSuccess {
		t.Fatalf("share = %+v, %v", res, err)
	}
	if got := g.commits[res.CommitSHA][1]; got != common {
		t.Fatalf("contribution parent = %q, want the common commit %q", got, common)
	}
	if got := g.repos["alice/ToolBook"].refs["main"]; got != fork {
		t.Fatalf("fork default branch unexpectedly changed to %q", got)
	}
}

func TestDeviceRequestsNoWorkflowScope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.FormValue("scope"); got != "repo" {
			t.Errorf("device flow scope = %q, want repo", got)
		}
		writeJSON(w, http.StatusOK, map[string]string{"device_code": "test-only"})
	}))
	t.Cleanup(srv.Close)
	old := deviceBase
	deviceBase = srv.URL
	t.Cleanup(func() { deviceBase = old })
	t.Setenv("TOOLBOOK_GITHUB_CLIENT_ID", "test-client")
	if _, err := startDevice(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDevicePollReturnsTokenAfterPending(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls < 2 {
			writeJSON(w, 200, map[string]string{"error": "authorization_pending"})
			return
		}
		writeJSON(w, 200, map[string]string{"access_token": "gho_test"})
	}))
	defer srv.Close()
	old := deviceBase
	deviceBase = srv.URL
	defer func() { deviceBase = old }()
	t.Setenv("TOOLBOOK_GITHUB_CLIENT_ID", "test-client")

	dc := &DeviceCode{deviceCode: "dev", interval: 10 * time.Millisecond, ExpiresAt: time.Now().Add(time.Minute)}
	tok, err := pollDevice(context.Background(), dc)
	if err != nil || tok != "gho_test" {
		t.Fatalf("pollDevice = %q, %v", tok, err)
	}
}

func TestShareAsUpstreamOwnerUsesBranchInSameRepo(t *testing.T) {
	ctx := context.Background()
	st, dataDir := testStore(t)
	g := newFakeGit("Yescrypt")
	g.addRepo("Yescrypt/ToolBook", false, map[string]string{"data/tools/git.json": "{}\n"})
	srv := g.server(t)
	if err := st.ClearDirty(ctx); err != nil {
		t.Fatal(err)
	}
	editTool(t, st, "git", "Owner edit.")
	res, err := Run(ctx, st, Config{Upstream: "Yescrypt/ToolBook", Token: "tok", DataDir: dataDir, APIBase: srv.URL})
	if err != nil || res.Status != StatusSuccess {
		t.Fatalf("owner share: %+v, %v", res, err)
	}
	if !strings.Contains(g.files("Yescrypt/ToolBook", "data-sync")["data/tools/git.json"], "Owner edit.") {
		t.Error("owner's change did not land on the data-sync branch of the upstream repo")
	}
	if g.files("Yescrypt/ToolBook", "main")["data/tools/git.json"] != "{}\n" {
		t.Error("main must never be written directly")
	}
}
