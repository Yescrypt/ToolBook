// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Package security lists the third-party components built into this binary
// (the Go toolchain, Go modules, the web UI's npm packages) and, on request,
// checks them against OSV.dev for known vulnerabilities and against their
// registries for newer versions.
//
// Privacy: the only data sent out is the public list of package names and
// versions — the same for every user of this ToolBook version. Nothing about
// the user, their tools or their targets (CLAUDE.md non-negotiable 3).
package security

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	stdsync "sync"
	"time"
)

// Ecosystems, as OSV names them.
const (
	EcoGo        = "Go"
	EcoNPM       = "npm"
	AutoCheckKey = "security.auto_check"
)

// Component is one third-party piece built into ToolBook.
type Component struct {
	Name      string   `json:"name"`
	Ecosystem string   `json:"ecosystem"` // Go | npm
	Version   string   `json:"version"`
	Kind      string   `json:"kind"` // toolchain | server | web
	Latest    string   `json:"latest,omitempty"`
	Outdated  bool     `json:"outdated"`
	PinnedBy  string   `json:"pinned_by,omitempty"` // its version is set by this other module
	Vulns     []string `json:"vulns,omitempty"`     // OSV ids
}

// pinnedBy lists modules whose exact version another dependency requires:
// modernc.org/sqlite is built against one libc/memory release, and updating
// those alone can break the database. They follow sqlite's updates instead,
// so a newer release of them is not reported as outdated.
var pinnedBy = map[string]string{
	"modernc.org/libc":   "modernc.org/sqlite",
	"modernc.org/memory": "modernc.org/sqlite",
}

// Vuln is one known vulnerability affecting a component of this build.
type Vuln struct {
	ID        string   `json:"id"`
	Aliases   []string `json:"aliases,omitempty"`
	Summary   string   `json:"summary"`
	Component string   `json:"component"`
	Fixed     string   `json:"fixed,omitempty"`
	URL       string   `json:"url"`
}

// Report is what Settings → Security shows.
type Report struct {
	Components []Component `json:"components"`
	Vulns      []Vuln      `json:"vulns"`
	CheckedAt  string      `json:"checked_at,omitempty"` // empty: never checked
	Error      string      `json:"error,omitempty"`      // the check could not finish
	Checking   bool        `json:"checking"`             // a check is running right now
}

// Endpoints; tests point them at an httptest server.
var (
	osvBase   = "https://api.osv.dev"
	goDLURL   = "https://go.dev/dl/?mode=json"
	goProxy   = "https://proxy.golang.org"
	npmRegURL = "https://registry.npmjs.org"
)

const (
	cacheTTL     = 12 * time.Hour
	autoEvery    = 24 * time.Hour // Start re-checks once a day
	maxVulnFetch = 30
	parallel     = 8
)

// Service holds the component list and the last check.
type Service struct {
	components []Component
	hc         *http.Client

	mu        stdsync.Mutex
	last      *Report
	checking  bool
	cacheFile string // where the last report is kept between restarts ("" = memory only)
}

// New lists the components: the Go side from the binary's own build info,
// the web side from components.json, which the web build writes into the
// embedded UI (absent in a dev build — then only the Go side is listed).
func New(webAssets fs.FS) *Service {
	var comps []Component
	if bi, ok := debug.ReadBuildInfo(); ok {
		comps = append(comps, Component{Name: "go", Ecosystem: EcoGo, Kind: "toolchain",
			Version: strings.TrimPrefix(runtime.Version(), "go")})
		for _, d := range bi.Deps {
			m := d
			if m.Replace != nil {
				m = m.Replace
			}
			comps = append(comps, Component{Name: m.Path, Ecosystem: EcoGo, Kind: "server", Version: m.Version, PinnedBy: pinnedBy[m.Path]})
		}
	}
	if webAssets != nil {
		if b, err := fs.ReadFile(webAssets, "components.json"); err == nil {
			var npm map[string]string
			if json.Unmarshal(b, &npm) == nil {
				for name, v := range npm {
					comps = append(comps, Component{Name: name, Ecosystem: EcoNPM, Kind: "web", Version: v})
				}
			}
		}
	}
	sort.SliceStable(comps, func(i, j int) bool {
		if comps[i].Kind != comps[j].Kind {
			return kindOrder(comps[i].Kind) < kindOrder(comps[j].Kind)
		}
		return comps[i].Name < comps[j].Name
	})
	return &Service{components: comps, hc: &http.Client{Timeout: 20 * time.Second}}
}

func kindOrder(k string) int {
	switch k {
	case "toolchain":
		return 0
	case "server":
		return 1
	}
	return 2
}

// Current returns the last check (or just the component list, unchecked).
func (s *Service) Current() Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := Report{Components: append([]Component(nil), s.components...), Vulns: []Vuln{}}
	if s.last != nil {
		r = *s.last
	}
	r.Checking = s.checking
	return r
}

// Start loads the last report saved in dataDir and keeps it fresh: a check
// shortly after start when the saved one is missing, stale or from another
// build, then once a day — new versions and advisories appear all the time.
// It sends only the public package names and versions, never user data.
func (s *Service) Start(ctx context.Context, dataDir string, enabled func(context.Context) bool) {
	s.mu.Lock()
	s.cacheFile = filepath.Join(dataDir, "security-report.json")
	if b, err := os.ReadFile(s.cacheFile); err == nil {
		var r Report
		if json.Unmarshal(b, &r) == nil && sameComponents(r.Components, s.components) {
			r.Checking = false
			s.last = &r
		}
	}
	s.mu.Unlock()
	go func() {
		wait := 5 * time.Second
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			if enabled(ctx) && s.due() {
				s.Check(ctx, true)
			}
			wait = time.Hour // cheap re-evaluation; due() decides when a day has passed
		}
	}()
}

// due reports whether the last check is missing, failed or a day old.
func (s *Service) due() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil || s.last.Error != "" {
		return true
	}
	at, err := time.Parse(time.RFC3339, s.last.CheckedAt)
	return err != nil || time.Since(at) >= autoEvery
}

// sameComponents: a saved report only applies to the same build's components.
func sameComponents(a, b []Component) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Name != b[i].Name || a[i].Version != b[i].Version {
			return false
		}
	}
	return true
}

// Check queries OSV and the registries, reusing a recent result unless force.
func (s *Service) Check(ctx context.Context, force bool) Report {
	s.mu.Lock()
	if s.last != nil && !force && s.last.Error == "" {
		if at, err := time.Parse(time.RFC3339, s.last.CheckedAt); err == nil && time.Since(at) < cacheTTL {
			r := *s.last
			s.mu.Unlock()
			return r
		}
	}
	if s.checking {
		rep := Report{Components: append([]Component(nil), s.components...), Vulns: []Vuln{}}
		if s.last != nil {
			rep = *s.last
		}
		rep.Checking = true
		s.mu.Unlock()
		return rep
	}
	s.checking = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.checking = false
		s.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	rep := Report{Components: append([]Component(nil), s.components...), Vulns: []Vuln{},
		CheckedAt: time.Now().UTC().Format(time.RFC3339)}

	// latest versions in parallel with OSV, into their own slice (merged after
	// both finish, so the two never touch the same Component concurrently);
	// best-effort: one registry miss doesn't fail the check
	latest := make(chan []string, 1)
	snapshot := append([]Component(nil), rep.Components...)
	go func() { latest <- s.latestAll(ctx, snapshot) }()
	vulns, err := s.queryOSV(ctx, rep.Components)
	for i, v := range <-latest {
		if v != "" {
			rep.Components[i].Latest = v
			rep.Components[i].Outdated = rep.Components[i].PinnedBy == "" && newer(v, rep.Components[i].Version)
		}
	}
	if err != nil {
		rep.Error = err.Error()
	}
	if vulns != nil { // keep [] (not null) in JSON: the UI reads .length
		rep.Vulns = vulns
	}

	s.mu.Lock()
	s.last = &rep
	file := s.cacheFile
	s.mu.Unlock()
	if file != "" {
		if b, err := json.Marshal(rep); err == nil {
			_ = os.WriteFile(file, b, 0o600) // best-effort: a lost cache only means one more check
		}
	}
	return rep
}

func (s *Service) getJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ToolBook-security-check")
	resp, err := s.hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", u, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

// osvVersion: OSV's Go entries use versions without the "v" prefix.
func osvVersion(c Component) string {
	return strings.TrimPrefix(c.Version, "v")
}

func osvName(c Component) string {
	if c.Kind == "toolchain" {
		return "stdlib"
	}
	return c.Name
}

// queryOSV marks vulnerable components and returns the vulnerabilities.
func (s *Service) queryOSV(ctx context.Context, comps []Component) ([]Vuln, error) {
	type query struct {
		Package struct {
			Name      string `json:"name"`
			Ecosystem string `json:"ecosystem"`
		} `json:"package"`
		Version string `json:"version"`
	}
	qs := make([]query, len(comps))
	for i, c := range comps {
		qs[i].Package.Name, qs[i].Package.Ecosystem, qs[i].Version = osvName(c), c.Ecosystem, osvVersion(c)
	}
	body, _ := json.Marshal(map[string]any{"queries": qs})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, osvBase+"/v1/querybatch", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ToolBook-security-check")
	resp, err := s.hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach OSV.dev: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OSV.dev: %s", resp.Status)
	}
	var out struct {
		Results []struct {
			Vulns []struct {
				ID string `json:"id"`
			} `json:"vulns"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("OSV.dev: %w", err)
	}

	if len(out.Results) != len(comps) {
		return nil, fmt.Errorf("OSV.dev: returned %d of %d component results", len(out.Results), len(comps))
	}
	var vulns []Vuln
	for i, r := range out.Results {
		for _, v := range r.Vulns {
			comps[i].Vulns = append(comps[i].Vulns, v.ID)
			vulns = append(vulns, Vuln{ID: v.ID, Component: comps[i].Name, URL: "https://osv.dev/vulnerability/" + v.ID})
		}
	}
	// details (summary, fixed version) for the first few; the id + link is enough past that
	for i := range vulns {
		if i >= maxVulnFetch {
			break
		}
		s.fillVuln(ctx, &vulns[i], comps)
	}
	return vulns, nil
}

func (s *Service) fillVuln(ctx context.Context, v *Vuln, comps []Component) {
	var d struct {
		Summary  string   `json:"summary"`
		Details  string   `json:"details"`
		Aliases  []string `json:"aliases"`
		Affected []struct {
			Package struct {
				Name string `json:"name"`
			} `json:"package"`
			Ranges []struct {
				Events []struct {
					Fixed string `json:"fixed"`
				} `json:"events"`
			} `json:"ranges"`
		} `json:"affected"`
	}
	if err := s.getJSON(ctx, osvBase+"/v1/vulns/"+url.PathEscape(v.ID), &d); err != nil {
		return
	}
	v.Summary, v.Aliases = d.Summary, d.Aliases
	if v.Summary == "" {
		v.Summary, _, _ = strings.Cut(d.Details, "\n")
	}
	name := v.Component
	for _, c := range comps {
		if c.Name == v.Component {
			name = osvName(c)
		}
	}
	for _, a := range d.Affected {
		if a.Package.Name != name {
			continue
		}
		for _, r := range a.Ranges {
			for _, e := range r.Events {
				if e.Fixed != "" && (v.Fixed == "" || newer(e.Fixed, v.Fixed)) {
					v.Fixed = e.Fixed
				}
			}
		}
	}
}

// latestAll looks up each component's newest version ("" where the
// registry doesn't answer). in must be the caller's private copy.
func (s *Service) latestAll(ctx context.Context, in []Component) []string {
	out := make([]string, len(in))
	sem := make(chan struct{}, parallel)
	var wg stdsync.WaitGroup
	for i := range in {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = s.latest(ctx, in[i])
		}(i)
	}
	wg.Wait()
	return out
}

func (s *Service) latest(ctx context.Context, c Component) string {
	switch {
	case c.Kind == "toolchain":
		var rel []struct {
			Version string `json:"version"`
			Stable  bool   `json:"stable"`
		}
		if s.getJSON(ctx, goDLURL, &rel) == nil {
			for _, r := range rel {
				if r.Stable {
					return strings.TrimPrefix(r.Version, "go")
				}
			}
		}
	case c.Ecosystem == EcoGo:
		var m struct {
			Version string `json:"Version"`
		}
		if s.getJSON(ctx, goProxy+"/"+escapeModule(c.Name)+"/@latest", &m) == nil {
			return m.Version
		}
	case c.Ecosystem == EcoNPM:
		var p struct {
			Version string `json:"version"`
		}
		if s.getJSON(ctx, npmRegURL+"/"+c.Name+"/latest", &p) == nil {
			return p.Version
		}
	}
	return ""
}

// escapeModule applies the module proxy's case encoding ("A" → "!a").
func escapeModule(path string) string {
	var b strings.Builder
	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// newer reports whether version a is strictly newer than b. It compares the
// dotted numeric release part only, so a pre-release or Go pseudo-version
// (v0.0.0-2023…) never counts as newer than the same release.
func newer(a, b string) bool {
	pa, pb := release(a), release(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func release(v string) []int {
	v = strings.TrimPrefix(strings.TrimPrefix(v, "go"), "v")
	v, _, _ = strings.Cut(v, "-")
	v, _, _ = strings.Cut(v, "+")
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			break
		}
		out = append(out, n)
	}
	return out
}
