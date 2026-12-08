// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package update checks GitHub for a newer ToolBook release and, for
// standalone installs, replaces the running binary after verifying its
// SHA-256 against the release's SHA256SUMS. The only outbound requests are
// plain GETs to the public release API/assets — nothing about the user is
// sent (CLAUDE.md non-negotiable 3).
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultAPI       = "https://api.github.com/repos/Yescrypt/ToolBook/releases/latest"
	defaultRedirect  = "https://github.com/Yescrypt/ToolBook/releases/latest"
	defaultTagBase   = "https://github.com/Yescrypt/ToolBook/releases/tag/"
	defaultAssetBase = "https://github.com/Yescrypt/ToolBook/releases/download/"
	aptCommand       = "sudo apt update && sudo apt install --only-upgrade toolbook"
	dockerCommand    = "docker pull ghcr.io/yescrypt/toolbook:latest"
	// windowsCommand matches Settings -> Help's cmd_update_win: Windows
	// standalone installs have no one-click apply (an exe can't overwrite
	// itself while running), so this is the only actionable thing to offer.
	windowsCommand = "irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex"
	maxBinary      = 200 << 20
	cacheTTL       = 24 * time.Hour
)

// buildTargets mirrors the GOOS/GOARCH matrix .github/workflows/release.yml
// builds for every tag, used to synthesize asset names/URLs without an API call.
var buildTargets = [...]struct{ os, arch string }{
	{"linux", "amd64"}, {"linux", "arm64"},
	{"darwin", "amd64"}, {"darwin", "arm64"},
	{"windows", "amd64"},
}

// PubKeyHex is the release-signing ed25519 public key (64 hex chars). The
// release build injects it with -ldflags "-X .../update.PubKeyHex=…"; while it
// is empty (dev builds, unsigned forks) one-click updates stay disabled and
// only the copyable command / release link is offered.
var PubKeyHex string

// Info is what the UI shows.
type Info struct {
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	Available  bool   `json:"available"`
	Method     string `json:"method"` // apt | standalone | docker | dev
	Command    string `json:"command,omitempty"`
	ReleaseURL string `json:"release_url,omitempty"`
	CanApply   bool   `json:"can_apply"`
	CheckError bool   `json:"check_error,omitempty"`
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type release struct {
	Tag    string  `json:"tag_name"`
	URL    string  `json:"html_url"`
	Assets []asset `json:"assets"`
}

// Service caches the latest-release lookup for 24 hours.
type Service struct {
	Current                      string
	api                          string
	redirect, tagBase, assetBase string
	client                       *http.Client
	exe                          func() (string, error)
	pub                          ed25519.PublicKey

	mu   sync.Mutex
	rel  *release
	at   time.Time
	fail bool
}

// New returns a Service for the running version.
func New(current string) *Service {
	var pub ed25519.PublicKey
	if b, err := hex.DecodeString(PubKeyHex); err == nil && len(b) == ed25519.PublicKeySize {
		pub = b
	}
	return &Service{
		pub:       pub,
		Current:   strings.TrimPrefix(current, "v"),
		api:       defaultAPI,
		redirect:  defaultRedirect,
		tagBase:   defaultTagBase,
		assetBase: defaultAssetBase,
		exe:       os.Executable,
		client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(req *http.Request, _ []*http.Request) error {
			if req.URL.Scheme != "https" {
				return errors.New("update: redirect to a non-https URL refused")
			}
			return nil
		}},
	}
}

func isDev(v string) bool { return v == "" || v == "dev" || strings.Contains(v, "dirty") }

// parse returns the numeric major.minor.patch of v ("1.2.3", "v1.2.3-rc1").
func parse(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".tb-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// method decides how this install can be updated.
func (s *Service) method() string {
	switch {
	case isDev(s.Current):
		return "dev"
	case os.Getenv("TOOLBOOK_IN_DOCKER") == "1":
		return "docker"
	}
	exe, err := s.exe()
	if err != nil {
		return "apt"
	}
	if strings.HasPrefix(exe, "/usr/bin/") || !writable(filepath.Dir(exe)) {
		return "apt"
	}
	return "standalone"
}

// standaloneAction decides what a standalone install can do about an
// available update: a Windows .exe can't overwrite itself while running, so
// it gets a copyable reinstall command instead of the one-click apply flow.
func standaloneAction(goos string, pub ed25519.PublicKey) (command string, canApply bool) {
	if goos == "windows" {
		return windowsCommand, false
	}
	return "", pub != nil
}

// Check returns the update status. With force it ignores the cache.
func (s *Service) Check(ctx context.Context, force bool) Info {
	info := Info{Current: s.Current, Method: s.method()}
	if info.Method == "dev" {
		return info
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if force || s.rel == nil || time.Since(s.at) > cacheTTL {
		rel, err := s.fetch(ctx)
		s.at = time.Now()
		if err != nil {
			s.fail = true
		} else {
			s.rel, s.fail = rel, false
		}
	}
	info.CheckError = s.fail
	if s.rel == nil {
		return info
	}
	info.Latest = strings.TrimPrefix(s.rel.Tag, "v")
	info.ReleaseURL = s.rel.URL
	info.Available = newer(info.Latest, s.Current)
	if info.Available {
		switch info.Method {
		case "apt":
			info.Command = aptCommand
		case "docker":
			info.Command = dockerCommand
		case "standalone":
			info.Command, info.CanApply = standaloneAction(runtime.GOOS, s.pub)
		}
	}
	return info
}

// fetch resolves the latest release, preferring the unthrottled
// github.com/.../releases/latest redirect over api.github.com (60 req/hour
// per IP, easily exhausted behind a shared/NAT connection - the exact cause
// of "could not check for updates" reports; install.ps1 has the same fix).
func (s *Service) fetch(ctx context.Context) (*release, error) {
	if rel, err := s.fetchViaRedirect(ctx); err == nil {
		return rel, nil
	}
	return s.fetchViaAPI(ctx)
}

// fetchViaRedirect finds the latest tag from the redirect alone and
// synthesizes the asset URLs the release workflow always produces for it, so
// no API call is needed at all in the common case.
func (s *Service) fetchViaRedirect(ctx context.Context) (*release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.redirect, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ToolBook")
	c := *s.client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	loc := resp.Header.Get("Location")
	if resp.StatusCode < 300 || resp.StatusCode >= 400 || loc == "" {
		return nil, fmt.Errorf("update: redirect returned %d", resp.StatusCode)
	}
	tag := loc[strings.LastIndex(loc, "/")+1:]
	if _, ok := parse(tag); !ok {
		return nil, fmt.Errorf("update: unexpected tag in redirect %q", tag)
	}
	v := strings.TrimPrefix(tag, "v")
	assets := []asset{
		{"SHA256SUMS", s.assetBase + tag + "/SHA256SUMS"},
		{"SHA256SUMS.sig", s.assetBase + tag + "/SHA256SUMS.sig"},
	}
	for _, bt := range buildTargets {
		ext := ""
		if bt.os == "windows" {
			ext = ".exe"
		}
		name := fmt.Sprintf("toolbook_%s_%s_%s%s", v, bt.os, bt.arch, ext)
		assets = append(assets, asset{name, s.assetBase + tag + "/" + name})
	}
	return &release{Tag: tag, URL: s.tagBase + tag, Assets: assets}, nil
}

func (s *Service) fetchViaAPI(ctx context.Context) (*release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.api, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ToolBook")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: fetch release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: release API returned %d", resp.StatusCode)
	}
	var rel release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return nil, fmt.Errorf("update: decode release: %w", err)
	}
	if _, ok := parse(rel.Tag); !ok {
		return nil, fmt.Errorf("update: unexpected tag %q", rel.Tag)
	}
	return &rel, nil
}

func (s *Service) download(ctx context.Context, url string, limit int64) ([]byte, error) {
	if !strings.HasPrefix(url, s.assetBase) {
		return nil, fmt.Errorf("update: refusing asset URL outside the project's releases")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: download returned %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("update: download is larger than the allowed size")
	}
	return b, nil
}

// Apply downloads the latest binary for this OS/arch, verifies it against
// SHA256SUMS and atomically replaces the running executable. The caller
// restarts ToolBook afterwards.
func (s *Service) Apply(ctx context.Context) error {
	info := s.Check(ctx, true)
	if !info.Available || !info.CanApply {
		return errors.New("update: no applicable update for this install")
	}
	s.mu.Lock()
	rel := s.rel
	s.mu.Unlock()

	want := fmt.Sprintf("toolbook_%s_%s_%s", info.Latest, runtime.GOOS, runtime.GOARCH)
	var binURL, sumsURL, sigURL string
	for _, a := range rel.Assets {
		switch a.Name {
		case want:
			binURL = a.URL
		case "SHA256SUMS":
			sumsURL = a.URL
		case "SHA256SUMS.sig":
			sigURL = a.URL
		}
	}
	if binURL == "" || sumsURL == "" || sigURL == "" {
		return fmt.Errorf("update: release has no %s build", want)
	}
	sums, err := s.download(ctx, sumsURL, 1<<20)
	if err != nil {
		return err
	}
	sig, err := s.download(ctx, sigURL, 1<<10)
	if err != nil {
		return err
	}
	if !ed25519.Verify(s.pub, sums, sig) {
		return errors.New("update: SHA256SUMS signature is invalid — update refused")
	}
	var wantSum string
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == want {
			wantSum = strings.ToLower(f[0])
		}
	}
	if len(wantSum) != 64 {
		return errors.New("update: SHA256SUMS has no entry for this build")
	}
	bin, err := s.download(ctx, binURL, maxBinary)
	if err != nil {
		return err
	}
	got := sha256.Sum256(bin)
	if hex.EncodeToString(got[:]) != wantSum {
		return errors.New("update: checksum mismatch — download discarded")
	}
	exe, err := s.exe()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".toolbook-update-*")
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(bin); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), exe); err != nil {
		return fmt.Errorf("update: replace binary: %w", err)
	}
	return nil
}
