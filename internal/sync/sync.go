// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/exporter"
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

// Config is everything one sync run needs, resolved by the caller from
// Settings → Sync and the OS keyring. Never logged or persisted as-is
// (Token especially — SPEC §12.6).
type Config struct {
	RepoPath string // absolute path to the user's clone
	Remote   string // default "origin"
	Base     string // default "main"
	Branch   string // default "data-sync"
	Upstream string // "owner/repo", default "Yescrypt/ToolBook"
	Token    string

	// APIBase overrides the GitHub API base URL; tests only.
	APIBase string
}

// Result is the outcome of one Run.
type Result struct {
	Status    string // no_changes|success|error
	CommitSHA string
	PRURL     string
	Message   string
	Counts    store.DirtyCounts
}

// Run executes SPEC §13.2 end to end: export, validate, commit, push, and
// open (or reuse) a pull request against Upstream. It never pushes to Base
// directly — only to Branch.
func Run(ctx context.Context, st *store.Store, cfg Config) (Result, error) {
	started := time.Now().UTC()

	dirty, err := st.IsDirty(ctx)
	if err != nil {
		return Result{}, err
	}
	if !dirty {
		return Result{Status: StatusNoChanges}, nil
	}

	fail := func(err error) (Result, error) {
		res := Result{Status: StatusError, Message: err.Error()}
		_ = st.InsertSyncLog(ctx, logEntry(started, res))
		return res, nil
	}

	if err := validateRepoPath(ctx, cfg.RepoPath); err != nil {
		return fail(err)
	}

	upstreamOwner, upstreamRepo, err := splitOwnerRepo(cfg.Upstream)
	if err != nil {
		return fail(err)
	}

	if _, err := runGit(ctx, cfg.RepoPath, "fetch", cfg.Remote, cfg.Base); err != nil {
		return fail(err)
	}
	_, _ = runGit(ctx, cfg.RepoPath, "fetch", cfg.Remote, cfg.Branch) // best-effort, branch may not exist yet

	owner, _, err := remoteOwnerRepo(ctx, cfg.RepoPath, cfg.Remote)
	if err != nil {
		return fail(err)
	}

	gh := newGithubClient(cfg.APIBase, cfg.Token)
	existingPR, err := gh.findOpenPR(ctx, upstreamOwner, upstreamRepo, owner, cfg.Branch, cfg.Base)
	if err != nil {
		return fail(err)
	}

	rebased := false
	if existingPR != nil && remoteBranchExists(ctx, cfg.RepoPath, cfg.Remote, cfg.Branch) {
		if _, err := runGit(ctx, cfg.RepoPath, "checkout", "-B", cfg.Branch, cfg.Remote+"/"+cfg.Branch); err != nil {
			return fail(err)
		}
		if _, err := runGit(ctx, cfg.RepoPath, "rebase", cfg.Remote+"/"+cfg.Base); err != nil {
			return fail(err)
		}
		rebased = true
	} else if _, err := runGit(ctx, cfg.RepoPath, "checkout", "-B", cfg.Branch, cfg.Remote+"/"+cfg.Base); err != nil {
		return fail(err)
	}

	dataDir := filepath.Join(cfg.RepoPath, "data")
	if err := exportData(ctx, st, dataDir); err != nil {
		return fail(err)
	}

	opts, err := validate.DefaultOptions()
	if err != nil {
		return fail(err)
	}
	rep, err := validate.Dir(dataDir, opts)
	if err != nil {
		return fail(err)
	}
	if rep.HasErrors() {
		var lines []string
		for _, f := range rep.Findings {
			lines = append(lines, f.String())
		}
		return fail(fmt.Errorf("validation failed:\n%s", strings.Join(lines, "\n")))
	}

	if _, err := runGit(ctx, cfg.RepoPath, "add", "-A", "data/"); err != nil {
		return fail(err)
	}
	if _, diffErr := runGit(ctx, cfg.RepoPath, "diff", "--cached", "--quiet"); diffErr == nil {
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
	if _, err := runGit(ctx, cfg.RepoPath, "commit", "-m", commitMessage(started, counts)); err != nil {
		return fail(err)
	}
	sha, err := runGit(ctx, cfg.RepoPath, "rev-parse", "HEAD")
	if err != nil {
		return fail(err)
	}

	pushArgs := []string{"push", cfg.Remote, cfg.Branch}
	if rebased {
		pushArgs = []string{"push", "--force-with-lease", cfg.Remote, cfg.Branch}
	}
	if _, err := runGitAuth(ctx, cfg.RepoPath, cfg.Token, pushArgs...); err != nil {
		return fail(err)
	}

	prURL := ""
	if existingPR != nil {
		prURL = existingPR.HTMLURL
	} else {
		pr, err := gh.createPR(ctx, upstreamOwner, upstreamRepo,
			fmt.Sprintf("data: daily sync %s", started.Format("2006-01-02")),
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
	return fmt.Sprintf("data: sync %s (+%d commands, ~%d edited, -%d removed)",
		started.Format("2006-01-02"), c.Added, c.Edited, c.Removed)
}

func prBody(c store.DirtyCounts) string {
	return fmt.Sprintf("+%d qo'shildi, ~%d o'zgartirildi, -%d o'chirildi.\n\n---\nGenerated by ToolBook — built by %s\n",
		c.Added, c.Edited, c.Removed, version.Author)
}

func splitOwnerRepo(s string) (owner, repo string, err error) {
	parts := strings.SplitN(s, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("sync: invalid upstream %q, want owner/repo", s)
	}
	return parts[0], parts[1], nil
}

// exportData writes data/tools and data/workflows deterministically and
// removes any file left over from a previous sync whose tool/workflow no
// longer exists (tombstones are never exported — SPEC §13.2 step 4).
func exportData(ctx context.Context, st *store.Store, dataDir string) error {
	tools, err := st.ToolFiles(ctx)
	if err != nil {
		return fmt.Errorf("sync: export: %w", err)
	}
	wfs, err := st.WorkflowFiles(ctx)
	if err != nil {
		return fmt.Errorf("sync: export: %w", err)
	}
	if err := exporter.Dir(ctx, st, dataDir); err != nil {
		return err
	}
	keepTools := make(map[string]bool, len(tools))
	for _, f := range tools {
		keepTools[f.Tool.Slug+".json"] = true
	}
	keepWfs := make(map[string]bool, len(wfs))
	for _, f := range wfs {
		keepWfs[f.Slug+".json"] = true
	}
	if err := removeOrphans(filepath.Join(dataDir, "tools"), keepTools); err != nil {
		return err
	}
	return removeOrphans(filepath.Join(dataDir, "workflows"), keepWfs)
}

func removeOrphans(dir string, keep map[string]bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("sync: list %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || keep[e.Name()] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return fmt.Errorf("sync: remove orphan %s: %w", e.Name(), err)
		}
	}
	return nil
}
