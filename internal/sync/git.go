// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package sync implements SPEC §13: a daily, user-triggered export of the
// local store's data/ back into the user's own clone of the ToolBook repo,
// committed on a dedicated branch and opened as a pull request — never
// pushed straight to the base branch.
//
// Every git invocation here goes through exec.CommandContext("git", args...)
// with a fixed, whitelisted argv and no shell (CLAUDE.md non-negotiable #1):
// nothing from a command entry, a tool field, or any other user-authored
// text ever reaches argv — only repo paths, branch/remote names from
// settings, and literal flags chosen by this package.
package sync

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// gitTimeout bounds every single git invocation (SPEC §13.2).
const gitTimeout = 2 * time.Minute

// runGit runs one git subcommand in dir with a fixed argv, no shell, and no
// network credential prompts.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// runGitAuth is runGit for commands that touch the remote over HTTPS,
// passing the token as a one-shot extra header instead of writing it to any
// git config file or embedding it in the remote URL.
func runGitAuth(ctx context.Context, dir, token string, args ...string) (string, error) {
	authHeader := "http.extraHeader=Authorization: Basic " + basicAuth("x-access-token", token)
	full := append([]string{"-c", authHeader}, args...)
	return runGit(ctx, dir, full...)
}

func basicAuth(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}

// ErrNotClean means the working tree has local edits sync must not touch.
var ErrNotClean = errors.New("sync: working tree is not clean")

// ErrNotARepo means repo_path is not a git repository.
var ErrNotARepo = errors.New("sync: repo_path is not a git repository")

// validateRepoPath checks repo_path is an absolute, existing git repo with
// a clean working tree (SPEC §13.2 step 2).
func validateRepoPath(ctx context.Context, repoPath string) error {
	if !filepath.IsAbs(repoPath) {
		return fmt.Errorf("sync: repo_path must be absolute: %s", repoPath)
	}
	info, err := os.Stat(repoPath)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("sync: repo_path does not exist: %s", repoPath)
	}
	if _, err := os.Stat(filepath.Join(repoPath, ".git")); err != nil {
		return ErrNotARepo
	}
	out, err := runGit(ctx, repoPath, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	if out != "" {
		return ErrNotClean
	}
	return nil
}

// remoteBranchExists reports whether <remote>/<branch> exists after a fetch.
func remoteBranchExists(ctx context.Context, repoPath, remote, branch string) bool {
	_, err := runGit(ctx, repoPath, "rev-parse", "--verify", remote+"/"+branch)
	return err == nil
}

var scpLike = regexp.MustCompile(`^[\w.-]+@[\w.-]+:(?P<path>.+?)(?:\.git)?/?$`)
var httpLike = regexp.MustCompile(`^https?://[^/]+/(?P<path>[^/]+/[^/]+?)(?:\.git)?/?$`)

// localLike is the fallback for a filesystem-path remote (a bare clone
// under a "<owner>/<repo>.git" layout, as tests and some local-only setups
// use) — real GitHub remotes always match scpLike or httpLike first.
var localLike = regexp.MustCompile(`(?P<path>[^/]+/[^/]+?)(?:\.git)?/?$`)

// remoteOwnerRepo parses "owner/repo" out of a GitHub remote URL, either
// SSH (git@github.com:owner/repo.git), HTTPS form, or a local filesystem path.
func remoteOwnerRepo(ctx context.Context, repoPath, remote string) (owner, repo string, err error) {
	url, err := runGit(ctx, repoPath, "remote", "get-url", remote)
	if err != nil {
		return "", "", fmt.Errorf("sync: %w", err)
	}
	var path string
	switch {
	case scpLike.MatchString(url):
		path = scpLike.FindStringSubmatch(url)[1]
	case httpLike.MatchString(url):
		path = httpLike.FindStringSubmatch(url)[1]
	case localLike.MatchString(url):
		path = localLike.FindStringSubmatch(url)[1]
	default:
		return "", "", fmt.Errorf("sync: could not parse remote %q", remote)
	}
	parts := strings.SplitN(strings.TrimSuffix(path, ".git"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("sync: could not parse remote %q", remote)
	}
	return parts[0], parts[1], nil
}
