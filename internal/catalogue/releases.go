// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package catalogue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var ErrUnsupportedRepository = errors.New("a GitHub repository is required")
var repoPart = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

type Release struct {
	PreviousTag string    `json:"previous_tag,omitempty"`
	CheckedAt   time.Time `json:"checked_at"`
	Tag         string    `json:"tag_name,omitempty"`
	Name        string    `json:"name,omitempty"`
	Date        string    `json:"published_at,omitempty"`
	Archived    bool      `json:"archived"`
	URL         string    `json:"url"`
}

var githubClient = &http.Client{
	Timeout: 6 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.Host != "api.github.com" || len(via) > 2 {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

func CheckRelease(ctx context.Context, repository string) (Release, error) {
	u, err := url.Parse(repository)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil {
		return Release{}, ErrUnsupportedRepository
	}
	owner, repo, ok := strings.Cut(strings.Trim(u.Path, "/"), "/")
	repo = strings.TrimSuffix(repo, ".git")
	if !ok || !repoPart.MatchString(owner) || !repoPart.MatchString(repo) ||
		owner == "." || owner == ".." || repo == "." || repo == ".." {
		return Release{}, ErrUnsupportedRepository
	}
	base := "https://api.github.com/repos/" + owner + "/" + repo
	var info struct {
		Archived bool `json:"archived"`
	}
	if _, err := githubJSON(ctx, base, &info, false); err != nil {
		return Release{}, err
	}
	result := Release{Archived: info.Archived, URL: "https://github.com/" + owner + "/" + repo + "/releases"}
	var latest struct {
		Tag  string `json:"tag_name"`
		Name string `json:"name"`
		Date string `json:"published_at"`
	}
	found, err := githubJSON(ctx, base+"/releases/latest", &latest, true)
	if err != nil {
		return Release{}, err
	}
	if found && latest.Tag != "" {
		result.Tag, result.Name, result.Date = latest.Tag, latest.Name, latest.Date
		result.URL += "/tag/" + url.PathEscape(result.Tag)
	}
	return result, nil
}

func githubJSON(ctx context.Context, endpoint string, value any, allowMissing bool) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := githubClient.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = res.Body.Close() }()
	if allowMissing && res.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("GitHub answered HTTP %d", res.StatusCode)
	}
	return true, json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(value)
}
