// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package security

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.27.5", "1.27.4", true},
		{"v0.64.0", "v0.63.0", true},
		{"v1.0.0", "v1.0.0", false},
		{"16.10.0", "16.9.9", true},
		{"1.2.0", "1.10.0", false},
		{"v0.0.0-20240101000000-abc", "v0.0.0-20230101000000-def", false}, // pseudo-versions: never "newer"
		{"2.0.0-rc.1", "2.0.0", false},
		{"go1.28", "1.27.9", true},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestCheckWithoutVulnsKeepsEmptyList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/querybatch" {
			_, _ = w.Write([]byte(`{"results":[{}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	osvBase, goDLURL, goProxy, npmRegURL = srv.URL, srv.URL+"/dl", srv.URL, srv.URL
	s := &Service{hc: srv.Client(), components: []Component{{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.3.1"}}}
	b, _ := json.Marshal(s.Check(context.Background(), true))
	if !strings.Contains(string(b), `"vulns":[]`) {
		t.Fatalf("no-vuln report must carry an empty list, got %s", b)
	}
}

func TestEscapeModule(t *testing.T) {
	if got := escapeModule("github.com/BurntSushi/toml"); got != "github.com/!burnt!sushi/toml" {
		t.Fatalf("escapeModule = %s", got)
	}
}

func TestNewReadsWebComponents(t *testing.T) {
	s := New(fstest.MapFS{"components.json": {Data: []byte(`{"next":"16.4.6","react":"19.3.1"}`)}})
	var npm []string
	for _, c := range s.Current().Components {
		if c.Ecosystem == EcoNPM {
			npm = append(npm, c.Name+"@"+c.Version)
		}
	}
	if strings.Join(npm, ",") != "next@16.4.6,react@19.3.1" {
		t.Fatalf("npm components = %v", npm)
	}
}

func TestCheckMarksVulnerableAndOutdated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/querybatch":
			var body struct {
				Queries []struct {
					Package struct{ Name string } `json:"package"`
					Version string                `json:"version"`
				} `json:"queries"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Queries[0].Package.Name != "stdlib" || body.Queries[1].Version != "1.0.0" {
				t.Errorf("bad OSV query: %+v", body.Queries)
			}
			_, _ = w.Write([]byte(`{"results":[{},{"vulns":[{"id":"GO-2026-0001"}]},{}]}`))
		case r.URL.Path == "/v1/vulns/GO-2026-0001":
			_, _ = w.Write([]byte(`{"summary":"Bad thing","aliases":["CVE-2026-1"],"affected":[{"package":{"name":"example.com/lib"},"ranges":[{"events":[{"introduced":"0"},{"fixed":"1.0.2"}]}]}]}`))
		case r.URL.Path == "/dl":
			_, _ = w.Write([]byte(`[{"version":"go1.99.0","stable":true}]`))
		case strings.HasSuffix(r.URL.Path, "/@latest"):
			_, _ = w.Write([]byte(`{"Version":"v1.0.2"}`))
		case strings.HasSuffix(r.URL.Path, "/latest"):
			_, _ = w.Write([]byte(`{"version":"19.3.1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	osvBase, goDLURL, goProxy, npmRegURL = srv.URL, srv.URL+"/dl", srv.URL, srv.URL

	s := &Service{hc: srv.Client(), components: []Component{
		{Name: "go", Ecosystem: EcoGo, Kind: "toolchain", Version: "1.27.4"},
		{Name: "example.com/lib", Ecosystem: EcoGo, Kind: "server", Version: "v1.0.0"},
		{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.3.1"},
	}}
	rep := s.Check(context.Background(), true)
	if rep.Error != "" {
		t.Fatal(rep.Error)
	}
	if len(rep.Vulns) != 1 || rep.Vulns[0].Fixed != "1.0.2" || rep.Vulns[0].Summary != "Bad thing" {
		t.Fatalf("vulns = %+v", rep.Vulns)
	}
	go_, lib, react := rep.Components[0], rep.Components[1], rep.Components[2]
	if !go_.Outdated || go_.Latest != "1.99.0" {
		t.Errorf("go toolchain = %+v", go_)
	}
	if !lib.Outdated || len(lib.Vulns) != 1 {
		t.Errorf("lib = %+v", lib)
	}
	if react.Outdated || len(react.Vulns) != 0 {
		t.Errorf("react = %+v", react)
	}
	if s.Current().CheckedAt == "" {
		t.Error("check result was not kept")
	}
}

// A saved report survives a restart, but only for the same build's components.
func TestStartLoadsSavedReportForSameBuild(t *testing.T) {
	dir := t.TempDir()
	comps := []Component{{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.3.1"}}
	saved := Report{Components: []Component{{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.3.1", Latest: "19.4.0", Outdated: true}},
		Vulns: []Vuln{}, CheckedAt: time.Now().UTC().Format(time.RFC3339), Checking: true}
	b, _ := json.Marshal(saved)
	if err := os.WriteFile(filepath.Join(dir, "security-report.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // no background check in a unit test

	s := &Service{components: comps}
	s.Start(ctx, dir, func(context.Context) bool { return true })
	if r := s.Current(); r.CheckedAt == "" || r.Components[0].Latest != "19.4.0" || r.Checking || s.due() {
		t.Fatalf("saved report not loaded: %+v", r)
	}

	other := &Service{components: []Component{{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.4.0"}}}
	other.Start(ctx, dir, func(context.Context) bool { return true })
	if r := other.Current(); r.CheckedAt != "" || !other.due() {
		t.Fatalf("report of another build was used: %+v", r)
	}
}

func TestCheckRejectsIncompleteOSVResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/querybatch" {
			_, _ = w.Write([]byte(`{"results":[]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	previousOSV, previousNPM := osvBase, npmRegURL
	t.Cleanup(func() { osvBase, npmRegURL = previousOSV, previousNPM })
	osvBase, npmRegURL = server.URL, server.URL
	s := &Service{hc: server.Client(), components: []Component{{Name: "react", Ecosystem: EcoNPM, Kind: "web", Version: "19.3.1"}}}
	report := s.Check(context.Background(), true)
	if !strings.Contains(report.Error, "returned 0 of 1") {
		t.Fatalf("incomplete result presented as clear: %+v", report)
	}
}
