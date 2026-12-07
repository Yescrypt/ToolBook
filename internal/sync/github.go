// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// defaultAPIBase is the real GitHub REST API; tests override it with an
// httptest server so no real network call is ever made.
const defaultAPIBase = "https://api.github.com"

type githubClient struct {
	base  string
	token string
	hc    *http.Client
}

func newGithubClient(base, token string) *githubClient {
	if base == "" {
		base = defaultAPIBase
	}
	return &githubClient{base: base, token: token, hc: &http.Client{Timeout: 30 * time.Second}}
}

type pullRequest struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	State   string `json:"state"`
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

// findOpenPR returns the open PR for head "<headOwner>:<branch>" against
// base in owner/repo, or nil if none exists.
func (c *githubClient) findOpenPR(ctx context.Context, owner, repo, headOwner, branch, base string) (*pullRequest, error) {
	q := url.Values{
		"state": {"open"},
		"head":  {headOwner + ":" + branch},
		"base":  {base},
	}
	resp, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/%s/pulls?%s", owner, repo, q.Encode()), nil)
	if err != nil {
		return nil, fmt.Errorf("sync: github list PRs: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sync: github list PRs: %s", resp.Status)
	}
	var prs []pullRequest
	if err := json.NewDecoder(resp.Body).Decode(&prs); err != nil {
		return nil, fmt.Errorf("sync: github list PRs: %w", err)
	}
	if len(prs) == 0 {
		return nil, nil
	}
	return &prs[0], nil
}

// createPR opens a new pull request and returns its HTML URL.
func (c *githubClient) createPR(ctx context.Context, owner, repo, title, head, base, body string) (*pullRequest, error) {
	resp, err := c.do(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/%s/pulls", owner, repo), map[string]any{
		"title": title, "head": head, "base": base, "body": body, "draft": false,
	})
	if err != nil {
		return nil, fmt.Errorf("sync: github create PR: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return nil, fmt.Errorf("sync: github create PR: %s: %s", resp.Status, string(b))
	}
	var pr pullRequest
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, fmt.Errorf("sync: github create PR: %w", err)
	}
	return &pr, nil
}
