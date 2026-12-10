// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// defaultAPIBase is the real GitHub REST API; tests override it with an
// httptest server so no real network call is ever made.
const defaultAPIBase = "https://api.github.com"

// errNotFound is a 404 (or 409 "repository is empty") from GitHub.
var errNotFound = errors.New("github: not found")

type githubClient struct {
	base  string
	token string
	hc    *http.Client
}

func newGithubClient(base, token string) *githubClient {
	if base == "" {
		base = defaultAPIBase
	}
	return &githubClient{base: base, token: token, hc: &http.Client{Timeout: 2 * time.Minute}}
}

type pullRequest struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	State   string `json:"state"`
}

type ghRepo struct {
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	Fork          bool   `json:"fork"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
	Owner         struct {
		Login string `json:"login"`
	} `json:"owner"`
	Parent *struct {
		FullName string `json:"full_name"`
	} `json:"parent"`
}

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
}

func (c *githubClient) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "ToolBook-sync")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.hc.Do(req)
}

// call does one JSON request; any 2xx decodes into out (if non-nil), 404/409
// become errNotFound, anything else an error carrying GitHub's message.
func (c *githubClient) call(ctx context.Context, method, path string, body, out any) error {
	resp, err := c.do(ctx, method, path, body)
	if err != nil {
		return fmt.Errorf("github %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusConflict {
		return errNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		var m struct {
			Message string `json:"message"`
		}
		msg := string(b)
		if json.Unmarshal(b, &m) == nil && m.Message != "" {
			msg = m.Message
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return fmt.Errorf("%w: %s", ErrUnauthorized, msg)
		}
		return fmt.Errorf("github %s %s: %s: %s", method, path, resp.Status, msg)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ErrUnauthorized means the stored token was revoked or expired.
var ErrUnauthorized = errors.New("GitHub rejected the saved login; connect again")

func repoPath(owner, repo string) string {
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
}

func (c *githubClient) user(ctx context.Context) (string, error) {
	var u struct {
		Login string `json:"login"`
	}
	if err := c.call(ctx, http.MethodGet, "/user", nil, &u); err != nil {
		return "", err
	}
	return u.Login, nil
}

func (c *githubClient) getRepo(ctx context.Context, owner, repo string) (*ghRepo, error) {
	var r ghRepo
	if err := c.call(ctx, http.MethodGet, repoPath(owner, repo), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *githubClient) createPrivateRepo(ctx context.Context, name, description string) (*ghRepo, error) {
	var r ghRepo
	err := c.call(ctx, http.MethodPost, "/user/repos", map[string]any{
		"name": name, "private": true, "auto_init": true, "description": description,
		"has_issues": false, "has_wiki": false, "has_projects": false,
	}, &r)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// fork asks GitHub to fork owner/repo into the token's account (a no-op that
// returns the existing fork if there is one). Forking is asynchronous.
func (c *githubClient) fork(ctx context.Context, owner, repo string) (*ghRepo, error) {
	var r ghRepo
	if err := c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/forks",
		map[string]any{"default_branch_only": true}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (c *githubClient) refSHA(ctx context.Context, owner, repo, branch string) (string, error) {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.call(ctx, http.MethodGet, repoPath(owner, repo)+"/git/ref/heads/"+url.PathEscape(branch), nil, &ref); err != nil {
		return "", err
	}
	return ref.Object.SHA, nil
}

// setRef points branch at sha, creating it if needed.
func (c *githubClient) setRef(ctx context.Context, owner, repo, branch, sha string, force bool) error {
	err := c.call(ctx, http.MethodPatch, repoPath(owner, repo)+"/git/refs/heads/"+url.PathEscape(branch),
		map[string]any{"sha": sha, "force": force}, nil)
	if errors.Is(err, errNotFound) || (err != nil && isUnprocessable(err)) {
		return c.createRef(ctx, owner, repo, branch, sha)
	}
	return err
}

func (c *githubClient) createRef(ctx context.Context, owner, repo, branch, sha string) error {
	return c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/git/refs",
		map[string]any{"ref": "refs/heads/" + branch, "sha": sha}, nil)
}

func isUnprocessable(err error) bool {
	return bytes.Contains([]byte(err.Error()), []byte("Reference does not exist"))
}

func (c *githubClient) commitTree(ctx context.Context, owner, repo, sha string) (string, error) {
	var cm struct {
		Tree struct {
			SHA string `json:"sha"`
		} `json:"tree"`
	}
	if err := c.call(ctx, http.MethodGet, repoPath(owner, repo)+"/git/commits/"+url.PathEscape(sha), nil, &cm); err != nil {
		return "", err
	}
	return cm.Tree.SHA, nil
}

// tree lists a tree's entries (recursively if asked).
func (c *githubClient) tree(ctx context.Context, owner, repo, sha string, recursive bool) ([]treeEntry, error) {
	path := repoPath(owner, repo) + "/git/trees/" + url.PathEscape(sha)
	if recursive {
		path += "?recursive=1"
	}
	var t struct {
		Tree      []treeEntry `json:"tree"`
		Truncated bool        `json:"truncated"`
	}
	if err := c.call(ctx, http.MethodGet, path, nil, &t); err != nil {
		return nil, err
	}
	if t.Truncated {
		return nil, fmt.Errorf("github: tree %s is too large to list", sha)
	}
	return t.Tree, nil
}

func (c *githubClient) createBlob(ctx context.Context, owner, repo, b64 string) (string, error) {
	var out struct {
		SHA string `json:"sha"`
	}
	if err := c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/git/blobs",
		map[string]string{"content": b64, "encoding": "base64"}, &out); err != nil {
		return "", err
	}
	return out.SHA, nil
}

// createTree entries are maps so a deletion can send an explicit "sha": null.
func (c *githubClient) createTree(ctx context.Context, owner, repo, base string, entries []map[string]any) (string, error) {
	body := map[string]any{"tree": entries}
	if base != "" {
		body["base_tree"] = base
	}
	var out struct {
		SHA string `json:"sha"`
	}
	if err := c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/git/trees", body, &out); err != nil {
		return "", err
	}
	return out.SHA, nil
}

func (c *githubClient) createCommit(ctx context.Context, owner, repo, msg, tree, parent string) (string, error) {
	var out struct {
		SHA string `json:"sha"`
	}
	if err := c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/git/commits",
		map[string]any{"message": msg, "tree": tree, "parents": []string{parent}}, &out); err != nil {
		return "", err
	}
	return out.SHA, nil
}

// zipball downloads a branch as GitHub's source zip (one request, also for
// private repos — the redirect carries a short-lived token of its own).
func (c *githubClient) zipball(ctx context.Context, owner, repo, branch string, limit int64) ([]byte, error) {
	resp, err := c.do(ctx, http.MethodGet, repoPath(owner, repo)+"/zipball/"+url.PathEscape(branch), nil)
	if err != nil {
		return nil, fmt.Errorf("github zipball: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github zipball: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("github zipball: %w", err)
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("github zipball: larger than %d MB", limit>>20)
	}
	return b, nil
}

// findOpenPR returns the open PR for head "<headOwner>:<branch>" against
// base in owner/repo, or nil if none exists.
func (c *githubClient) findOpenPR(ctx context.Context, owner, repo, headOwner, branch, base string) (*pullRequest, error) {
	q := url.Values{
		"state": {"open"},
		"head":  {headOwner + ":" + branch},
		"base":  {base},
	}
	var prs []pullRequest
	if err := c.call(ctx, http.MethodGet, repoPath(owner, repo)+"/pulls?"+q.Encode(), nil, &prs); err != nil {
		return nil, err
	}
	if len(prs) == 0 {
		return nil, nil
	}
	return &prs[0], nil
}

// createPR opens a new pull request.
func (c *githubClient) createPR(ctx context.Context, owner, repo, title, head, base, body string) (*pullRequest, error) {
	var pr pullRequest
	if err := c.call(ctx, http.MethodPost, repoPath(owner, repo)+"/pulls", map[string]any{
		"title": title, "head": head, "base": base, "body": body, "draft": false,
	}, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}
