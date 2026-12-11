// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package catalogue

import (
	"context"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestScanUsesPlatformAndPackageEvidence(t *testing.T) {
	tools := []model.Tool{
		{Slug: "clamav", OS: []model.OS{model.OSLinux}},
		{Slug: "shellcheck"},
		{Slug: "windows-tool", OS: []model.OS{model.OSWindows}},
		{Slug: "online-tool", Install: []model.Install{{Method: model.InstallURL}}},
		{Slug: "missing-tool", Name: "/tmp/not-a-binary"},
	}
	lookup := func(name string) (string, error) {
		switch name {
		case "clamscan":
			return "/bin/clamscan", nil
		case "shellcheck", "missing-tool":
			return "", exec.ErrNotFound
		default:
			t.Fatalf("unexpected executable lookup %q", name)
			return "", exec.ErrNotFound
		}
	}
	got := scan(tools, "linux", "amd64", true, lookup, map[string]string{"clamav": "1.5.0", "shellcheck": "0.10.0-1"})
	expected := map[string]Detection{
		"clamav":       {Status: "found", Binary: "clamscan", Version: "1.5.0"},
		"shellcheck":   {Status: "package", Version: "0.10.0-1"},
		"windows-tool": {Status: "unsupported"},
		"online-tool":  {Status: "unavailable"},
		"missing-tool": {Status: "missing"},
	}
	for slug, want := range expected {
		if got.Tools[slug] != want {
			t.Errorf("%s = %+v, want %+v", slug, got.Tools[slug], want)
		}
	}
	if !got.Container || !got.valid() {
		t.Fatalf("invalid inventory: %+v", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCheckReleaseUsesPublicAPIAndBuildsSafeLink(t *testing.T) {
	original := githubClient
	t.Cleanup(func() { githubClient = original })
	githubClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "api.github.com" || r.Header.Get("Authorization") != "" {
			t.Fatalf("unexpected GitHub request %s", r.URL)
		}
		body := `{"archived":true}`
		if r.URL.Path == "/repos/example/demo/releases/latest" {
			body = `{"tag_name":"v1/two","name":"Latest","url":"https://wrong.invalid","archived":false}`
		} else if r.URL.Path != "/repos/example/demo" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	got, err := CheckRelease(context.Background(), "https://github.com/example/demo.git")
	if err != nil || got.Tag != "v1/two" || got.URL != "https://github.com/example/demo/releases/tag/v1%2Ftwo" || !got.Archived {
		t.Fatalf("CheckRelease = %+v, %v", got, err)
	}
	if _, err := CheckRelease(context.Background(), "https://github.com.example.net/example/demo"); err != ErrUnsupportedRepository {
		t.Fatalf("unexpected host accepted: %v", err)
	}
}
