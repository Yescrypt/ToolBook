// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Yescrypt/ToolBook/internal/backup"
	"github.com/Yescrypt/ToolBook/internal/store"
	"github.com/Yescrypt/ToolBook/internal/version"
)

// BackupRepoName is the private repo, in the user's own account, that holds
// their full ToolBook backup.
const BackupRepoName = "toolbook-backup"

const (
	backupBranch  = "main"
	maxBackupZip  = 300 << 20
	manifestFile  = "manifest.json"
	readmeFile    = "README.md"
	backupReadme  = "# ToolBook backup\n\nPrivate backup written by [ToolBook](https://github.com/Yescrypt/ToolBook): tools, workflows, uploaded icons and local data (notes, favorites, history, targets, settings).\n\n**Keep this repository private.** To restore on another computer: ToolBook → Settings → GitHub → Restore.\n"
	repoReadyWait = 15 * time.Second
)

// backupPrefixes are the paths ToolBook owns in the backup repo; anything
// else there (a file the user added by hand) is left alone.
var backupPrefixes = []string{manifestFile, "data/", "icons/", "local/"}

// ErrBackupRepoPublic: the repo exists but is public, so private data must
// not be written to it.
var ErrBackupRepoPublic = errors.New("the " + BackupRepoName + " repository on GitHub is public; make it private (repo Settings → Danger Zone) and try again")

// ErrNoBackup: nothing to restore yet.
var ErrNoBackup = errors.New("no backup found on GitHub yet")

// BackupResult is the outcome of one cloud backup.
type BackupResult struct {
	Status  string `json:"status"` // no_changes|success
	RepoURL string `json:"repo_url"`
	Files   int    `json:"files"` // files written or removed
}

func managedBackupPath(p string) bool {
	for _, pre := range backupPrefixes {
		if p == pre || strings.HasPrefix(p, pre) {
			return true
		}
	}
	return false
}

// ensureBackupRepo returns the user's private backup repo, creating it on
// first use, and refuses a public one.
func ensureBackupRepo(ctx context.Context, gh *githubClient, login string) (*ghRepo, error) {
	r, err := gh.getRepo(ctx, login, BackupRepoName)
	if errors.Is(err, errNotFound) {
		r, err = gh.createPrivateRepo(ctx, BackupRepoName, "ToolBook backup (private)")
	}
	if err != nil {
		return nil, err
	}
	if !r.Private {
		return nil, ErrBackupRepoPublic
	}
	return r, nil
}

// waitRef polls for a branch that GitHub creates asynchronously (a new
// repo's initial commit, a fresh fork).
func waitRef(ctx context.Context, gh *githubClient, owner, repo, branch string) (string, error) {
	deadline := time.Now().Add(repoReadyWait)
	for {
		sha, err := gh.refSHA(ctx, owner, repo, branch)
		if err == nil || !errors.Is(err, errNotFound) || time.Now().After(deadline) {
			return sha, err
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// unzipFiles flattens a zip into path → content.
func unzipFiles(b []byte) (map[string][]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxBackupZip))
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		out[f.Name] = data
	}
	return out, nil
}

// Backup writes everything (tools, workflows, uploaded icons and all local
// data) to the user's private toolbook-backup repo as plain files, so git
// stores only what changed between days.
func Backup(ctx context.Context, st *store.Store, dataDir string, gh *githubClient) (BackupResult, error) {
	login, err := gh.user(ctx)
	if err != nil {
		return BackupResult{}, err
	}
	repo, err := ensureBackupRepo(ctx, gh, login)
	if err != nil {
		return BackupResult{}, err
	}
	res := BackupResult{Status: StatusNoChanges, RepoURL: repo.HTMLURL}

	zipped, err := backup.Export(ctx, st, dataDir, true)
	if err != nil {
		return res, err
	}
	files, err := unzipFiles(zipped)
	if err != nil {
		return res, err
	}
	files[readmeFile] = []byte(backupReadme)

	head, err := waitRef(ctx, gh, login, BackupRepoName, backupBranch)
	if err != nil {
		return res, err
	}
	tree, err := gh.commitTree(ctx, login, BackupRepoName, head)
	if err != nil {
		return res, err
	}
	entries, err := gh.tree(ctx, login, BackupRepoName, tree, true)
	if err != nil {
		return res, err
	}
	existing := make(map[string]string, len(entries))
	for _, e := range entries {
		if e.Type == "blob" {
			existing[e.Path] = e.SHA
		}
	}

	put := map[string][]byte{}
	for p, content := range files {
		if existing[p] != blobSHA(content) {
			put[p] = content
		}
	}
	var del []string
	for p := range existing {
		if _, keep := files[p]; !keep && managedBackupPath(p) {
			del = append(del, p)
		}
	}
	// manifest.json carries a timestamp, so it alone changing means nothing did.
	if _, onlyManifest := put[manifestFile]; len(del) == 0 && (len(put) == 0 || (len(put) == 1 && onlyManifest)) {
		return res, nil
	}

	msg := fmt.Sprintf("backup: %s (ToolBook %s)", time.Now().Format("2006-01-02 15:04"), version.Version)
	sha, err := commitChanges(ctx, gh, login, BackupRepoName, head, put, del, msg)
	if err != nil {
		return res, err
	}
	if err := gh.setRef(ctx, login, BackupRepoName, backupBranch, sha, false); err != nil {
		return res, err
	}
	res.Status, res.Files = StatusSuccess, len(put)+len(del)
	return res, nil
}

// Restore downloads the backup repo and imports it through the regular
// backup importer (same validation, zip-slip guard and dry-run preview as a
// manual .zip restore).
func Restore(ctx context.Context, st *store.Store, dataDir string, gh *githubClient, dryRun bool) (backup.Report, error) {
	login, err := gh.user(ctx)
	if err != nil {
		return backup.Report{}, err
	}
	raw, err := gh.zipball(ctx, login, BackupRepoName, backupBranch, maxBackupZip)
	if errors.Is(err, errNotFound) {
		return backup.Report{}, ErrNoBackup
	}
	if err != nil {
		return backup.Report{}, err
	}
	repacked, err := stripZipRoot(raw)
	if err != nil {
		return backup.Report{}, err
	}
	return backup.Import(ctx, st, dataDir, repacked, dryRun)
}

// stripZipRoot drops GitHub's "<owner>-<repo>-<sha>/" folder and keeps only
// the paths ToolBook wrote, so the result is a regular backup zip.
func stripZipRoot(b []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, fmt.Errorf("backup download is not a valid zip: %w", err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	found := false
	for _, f := range zr.File {
		_, rel, ok := strings.Cut(f.Name, "/")
		if !ok || rel == "" || f.FileInfo().IsDir() || !managedBackupPath(rel) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		w, err := zw.Create(rel)
		if err == nil {
			_, err = io.Copy(w, io.LimitReader(rc, maxBackupZip))
		}
		_ = rc.Close()
		if err != nil {
			return nil, err
		}
		found = found || rel == manifestFile
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrNoBackup
	}
	return buf.Bytes(), nil
}
