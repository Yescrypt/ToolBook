// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Package sync connects ToolBook to the user's GitHub account (device-code
// login, token in the OS keyring). It uses the REST API so it works the same
// on Windows, macOS and Linux:
//
//   - Backup/Restore: everything, local data and uploaded icons included, to
//     a private repo in the user's own account (cloud.go).
//   - Share (Run): the tools/workflows the user added or changed, to a fork
//     of the upstream repo, opened as a pull request — never pushed to the
//     upstream base branch.
//   - Note sharing: a single reviewed note on a separate pull request branch.
package sync

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/exporter"
	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/validate"
	"github.com/Yescrypt/ToolBook/internal/version"
)

// Status values for Result.Status.
const (
	StatusNoChanges = "no_changes"
	StatusSuccess   = "success"
	StatusError     = "error"
)

// Config is everything one share run needs. Never logged or persisted as-is
// (Token especially — SPEC §12.6).
type Config struct {
	Base     string // upstream base branch, default "main"
	Branch   string // branch in the fork, default "data-sync"
	Upstream string // "owner/repo", default "Yescrypt/ToolBook"
	Token    string
	DataDir  string // for uploaded icons

	// APIBase overrides the GitHub API base URL; tests only.
	APIBase string
}

// Result is the outcome of one Run.
type Result struct {
	Status    string
	CommitSHA string
	PRURL     string
	Message   string
	Counts    store.DirtyCounts
}

// Run shares the user's pending tool/workflow changes as a pull request from
// their fork, creating the fork on first use.
func Run(ctx context.Context, st *store.Store, cfg Config) (Result, error) {
	started := time.Now().UTC()
	dirty, err := st.DirtySlugs(ctx)
	if err != nil {
		return Result{}, err
	}
	if len(dirty.Tools)+len(dirty.DeletedTools)+len(dirty.Workflows)+len(dirty.DeletedWorkflows) == 0 {
		res := Result{Status: StatusNoChanges}
		_ = st.InsertSyncLog(ctx, logEntry(started, res)) // so the UI can say "nothing new to share"
		return res, nil
	}
	fail := func(err error) (Result, error) {
		res := Result{Status: StatusError, Message: err.Error()}
		_ = st.InsertSyncLog(ctx, logEntry(started, res))
		return res, nil
	}
	if cfg.Base == "" {
		cfg.Base = "main"
	}
	if cfg.Branch == "" {
		cfg.Branch = "data-sync"
	}
	if cfg.Branch == cfg.Base || contributionBranch(cfg.Branch) || contributionBranch(cfg.Base) {
		return fail(fmt.Errorf("choose a tools branch separate from the base, note and book branches"))
	}
	upOwner, upRepo, err := splitOwnerRepo(cfg.Upstream)
	if err != nil {
		return fail(err)
	}

	gh := newGithubClient(cfg.APIBase, cfg.Token)
	owner, repo, err := shareHeadRepo(ctx, gh, upOwner, upRepo, cfg.Base)
	if err != nil {
		return fail(err)
	}
	existingPR, err := gh.findOpenPR(ctx, upOwner, upRepo, owner, cfg.Branch, cfg.Base)
	if err != nil {
		return fail(err)
	}
	var parent string
	if existingPR != nil {
		// Stack on the open PR so earlier, unmerged changes stay in it.
		parent, err = gh.refSHA(ctx, owner, repo, cfg.Branch)
	} else {
		parent, err = shareParent(ctx, gh, upOwner, upRepo, owner, repo, cfg.Base)
	}
	if err != nil {
		return fail(err)
	}

	put, err := shareFiles(ctx, st, cfg.DataDir, dirty)
	if err != nil {
		return fail(err)
	}
	if err := validateShare(ctx, st, put); err != nil {
		return fail(err)
	}

	rootTree, err := gh.commitTree(ctx, owner, repo, parent)
	if err != nil {
		return fail(err)
	}
	listed := map[string]string{}
	for _, dir := range []string{"data/tools", "data/workflows", "data/icons"} {
		if err := listDir(ctx, gh, owner, repo, rootTree, dir, listed); err != nil {
			return fail(err)
		}
	}
	for p, content := range put {
		if listed[p] == blobSHA(content) {
			delete(put, p)
		}
	}
	var del []string
	for _, p := range shareRemovals(dirty) {
		if listed[p] != "" {
			del = append(del, p)
		}
	}
	if len(put) == 0 && len(del) == 0 {
		if err := st.ClearDirty(ctx); err != nil {
			return fail(err)
		}
		res := Result{Status: StatusNoChanges}
		_ = st.InsertSyncLog(ctx, logEntry(started, res))
		return res, nil
	}

	counts, err := st.SyncDirtyCounts(ctx)
	if err != nil {
		return fail(err)
	}
	sha, err := commitChanges(ctx, gh, owner, repo, parent, put, del, commitMessage(started, counts))
	if err != nil {
		return fail(err)
	}
	if err := gh.setRef(ctx, owner, repo, cfg.Branch, sha, true); err != nil {
		return fail(err)
	}

	prURL := ""
	if existingPR != nil {
		prURL = existingPR.HTMLURL
	} else {
		pr, err := gh.createPR(ctx, upOwner, upRepo,
			fmt.Sprintf("data: shared from ToolBook %s", started.Format("2006-01-02")),
			owner+":"+cfg.Branch, cfg.Base, prBody(counts))
		if err != nil {
			return fail(err)
		}
		prURL = pr.HTMLURL
	}

	if err := st.ClearDirty(ctx); err != nil {
		return fail(err)
	}
	res := Result{Status: StatusSuccess, CommitSHA: sha, PRURL: prURL, Counts: counts}
	_ = st.InsertSyncLog(ctx, logEntry(started, res))
	return res, nil
}

// shareParent uses a commit already shared by the upstream and fork. New
// contribution branches then contain only ToolBook's own changes, even if
// the fork is behind or carries unrelated work on its default branch.
func shareParent(ctx context.Context, gh *githubClient, upOwner, upRepo, owner, repo, branch string) (string, error) {
	upstream, err := gh.refSHA(ctx, upOwner, upRepo, branch)
	if err != nil || strings.EqualFold(owner, upOwner) {
		return upstream, err
	}
	fork, err := gh.refSHA(ctx, owner, repo, branch)
	if err != nil || fork == upstream {
		return fork, err
	}
	var comparison struct {
		MergeBase struct {
			SHA string `json:"sha"`
		} `json:"merge_base_commit"`
	}
	ref := url.PathEscape(branch + "..." + owner + ":" + branch)
	if err := gh.call(ctx, "GET", repoPath(upOwner, upRepo)+"/compare/"+ref+"?per_page=1", nil, &comparison); err != nil {
		return "", fmt.Errorf("compare the fork with upstream: %w", err)
	}
	if comparison.MergeBase.SHA == "" {
		return "", fmt.Errorf("GitHub did not return a common commit for the fork")
	}
	return comparison.MergeBase.SHA, nil
}

func shareHeadRepo(ctx context.Context, gh *githubClient, upOwner, upRepo, base string) (string, string, error) {
	login, err := gh.user(ctx)
	if err != nil {
		return "", "", err
	}
	if strings.EqualFold(login, upOwner) {
		return upOwner, upRepo, nil
	}
	fork, err := gh.fork(ctx, upOwner, upRepo)
	if err != nil {
		return "", "", fmt.Errorf("fork %s/%s: %w", upOwner, upRepo, err)
	}
	owner, repo := fork.Owner.Login, fork.Name
	if _, err := waitRef(ctx, gh, owner, repo, base); err != nil {
		return "", "", fmt.Errorf("your fork %s/%s is not ready yet, try again in a minute: %w", owner, repo, err)
	}
	return owner, repo, nil
}

// shareFiles renders the changed tools and workflows as repo files. An
// uploaded icon goes along as data/icons/<slug>.<ext> with the tool pointing
// at it as a "core" icon — the same shape as the curated icon set.
func shareFiles(ctx context.Context, st *store.Store, dataDir string, d store.DirtySet) (map[string][]byte, error) {
	put := map[string][]byte{}
	want := map[string]bool{}
	for _, s := range d.Tools {
		want[s] = true
	}
	if len(want) > 0 {
		tools, icons, err := exporter.ToolFilesWithUploads(ctx, st, dataDir)
		if err != nil {
			return nil, err
		}
		for _, tf := range tools {
			if !want[tf.Tool.Slug] {
				continue
			}
			if tf.Tool.Icon != nil && tf.Tool.Icon.Type == model.IconCore {
				if raw, ok := icons[tf.Tool.Slug+"."+tf.Tool.Icon.Value]; ok {
					put["data/icons/"+tf.Tool.Slug+"."+tf.Tool.Icon.Value] = raw
				}
			}
			b, err := exporter.Marshal(tf)
			if err != nil {
				return nil, err
			}
			put["data/tools/"+tf.Tool.Slug+".json"] = b
		}
	}
	if len(d.Workflows) > 0 {
		wfs, err := st.WorkflowFiles(ctx)
		if err != nil {
			return nil, err
		}
		wantWf := map[string]bool{}
		for _, s := range d.Workflows {
			wantWf[s] = true
		}
		for _, w := range wfs {
			if !wantWf[w.Slug] {
				continue
			}
			b, err := exporter.Marshal(w)
			if err != nil {
				return nil, err
			}
			put["data/workflows/"+w.Slug+".json"] = b
		}
	}
	return put, nil
}

// validateShare runs the repo's own data validator over the full library
// with the shared files laid on top, so a PR never carries a file CI would
// reject.
func validateShare(ctx context.Context, st *store.Store, put map[string][]byte) error {
	tmp, err := os.MkdirTemp("", "toolbook-share-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	dataDir := filepath.Join(tmp, "data")
	if err := exporter.Dir(ctx, st, dataDir); err != nil {
		return err
	}
	for p, content := range put {
		if !strings.HasSuffix(p, ".json") {
			continue
		}
		dst := filepath.Join(tmp, filepath.FromSlash(p))
		if err := os.WriteFile(dst, content, 0o600); err != nil {
			return err
		}
	}
	opts, err := validate.DefaultOptions()
	if err != nil {
		return err
	}
	rep, err := validate.Dir(dataDir, opts)
	if err != nil {
		return err
	}
	if rep.HasErrors() {
		var lines []string
		for _, f := range rep.Findings {
			lines = append(lines, f.String())
		}
		return fmt.Errorf("validation failed:\n%s", strings.Join(lines, "\n"))
	}
	return nil
}

// listDir adds dir's blobs (path → sha) to out, walking down from rootTree
// one level at a time; a missing dir lists nothing.
func listDir(ctx context.Context, gh *githubClient, owner, repo, rootTree, dir string, out map[string]string) error {
	sha := rootTree
	for _, part := range strings.Split(dir, "/") {
		entries, err := gh.tree(ctx, owner, repo, sha, false)
		if err != nil {
			return err
		}
		next := ""
		for _, e := range entries {
			if e.Path == part && e.Type == "tree" {
				next = e.SHA
			}
		}
		if next == "" {
			return nil
		}
		sha = next
	}
	entries, err := gh.tree(ctx, owner, repo, sha, false)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Type == "blob" {
			out[path.Join(dir, e.Path)] = e.SHA
		}
	}
	return nil
}

func logEntry(started time.Time, res Result) store.SyncLogEntry {
	return store.SyncLogEntry{
		Started:   started.Format(time.RFC3339),
		Finished:  time.Now().UTC().Format(time.RFC3339),
		Status:    res.Status,
		CommitSHA: res.CommitSHA,
		PRURL:     res.PRURL,
		Message:   res.Message,
	}
}

func commitMessage(started time.Time, c store.DirtyCounts) string {
	return fmt.Sprintf("data: share %s (+%d added, ~%d edited, -%d removed)",
		started.Format("2006-01-02"), c.Added, c.Edited, c.Removed)
}

func prBody(c store.DirtyCounts) string {
	return fmt.Sprintf("+%d qo'shildi, ~%d o'zgartirildi, -%d o'chirildi.\n\n---\nShared from ToolBook %s — built by %s\n",
		c.Added, c.Edited, c.Removed, version.Version, version.Author)
}

func splitOwnerRepo(s string) (owner, repo string, err error) {
	parts := strings.SplitN(s, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("sync: invalid upstream %q, want owner/repo", s)
	}
	return parts[0], parts[1], nil
}

// CataloguePreview lists the candidate PR files using the same renderer as Run.
type CataloguePreview struct {
	Edits  []store.CatalogueEdit `json:"edits"`
	Files  []string              `json:"files"`
	Remove []string              `json:"remove"`
}

func PreviewCatalogue(ctx context.Context, st *store.Store, dataDir string) (CataloguePreview, error) {
	var out CataloguePreview
	dirty, err := st.DirtySlugs(ctx)
	if err != nil {
		return out, err
	}
	out.Edits, err = st.CatalogueEdits(ctx)
	if err != nil {
		return out, err
	}
	files, err := shareFiles(ctx, st, dataDir, dirty)
	if err != nil {
		return out, err
	}
	out.Files = slices.Sorted(maps.Keys(files))
	out.Remove = shareRemovals(dirty)
	return out, nil
}

func shareRemovals(dirty store.DirtySet) []string {
	var paths []string
	for _, slug := range dirty.DeletedTools {
		paths = append(paths, "data/tools/"+slug+".json")
	}
	for _, slug := range dirty.DeletedWorkflows {
		paths = append(paths, "data/workflows/"+slug+".json")
	}
	return paths
}
