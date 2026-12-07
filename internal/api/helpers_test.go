// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/server"
	"github.com/Yescrypt/ToolBook/internal/store"
)

const testHost = "127.0.0.1:7777"

// Fixed ULIDs of the seeded core commands.
const (
	idScan  = "01J00000000000000000000001" // nmap/scan, noisy, ip, real
	idSweep = "01J00000000000000000000002" // nmap/scan, passive, cidr, beginner
	idVuln  = "01J00000000000000000000003" // nmap/enum, attack, domain, noisy
	idCurl  = "01J00000000000000000000004" // curl/http, passive, url, real
)

type env struct {
	t    *testing.T
	ts   *httptest.Server
	st   *store.Store
	db   *sql.DB // second read handle on the same file, for row-state checks
	csrf string
	dir  string
}

func seedCmd(id, cat, title, command string, risk model.Risk, tg model.TargetKind, tag model.Tag) model.Command {
	return model.Command{
		ID: id, Category: cat, Command: command, Risk: risk,
		Title:       model.LangText{UZ: title + " uz", EN: title},
		Explanation: model.Explanation{EN: &model.ExplanationBody{Summary: "sum"}, UZ: &model.ExplanationBody{Summary: "xulosa"}},
		Targets:     []model.TargetKind{tg}, Tags: []model.Tag{tag},
		Created: "2026-01-01T00:00:00Z", Updated: "2026-01-01T00:00:00Z",
	}
}

// newEnv builds a full server (all middleware) over a temp SQLite file seeded
// with two core tools: nmap (scanning; categories scan, enum, empty) and curl (web).
func newEnv(t *testing.T) *env { return newEnvWith(t, nil) }

// newEnvWith is newEnv with a hook to adjust the server config.
func newEnvWith(t *testing.T, tweak func(*server.Config)) *env {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	files := []model.ToolFile{
		{Tool: model.Tool{Slug: "nmap", Name: "Nmap", Section: "scanning", OS: []model.OS{}},
			Categories: []model.Category{
				{Slug: "scan", Order: 1, Name: model.LangText{EN: "Scan"}},
				{Slug: "enum", Order: 2, Name: model.LangText{EN: "Enum"}},
				{Slug: "empty", Order: 3, Name: model.LangText{EN: "Empty"}},
			},
			Commands: []model.Command{
				seedCmd(idScan, "scan", "Probe services", "nmap -sV -Pn 10.0.0.1", model.RiskNoisy, model.TargetIP, model.TagReal),
				seedCmd(idSweep, "scan", "Probe hosts alive", "nmap -sn 10.0.0.0/24", model.RiskPassive, model.TargetCIDR, model.TagBeginner),
				seedCmd(idVuln, "enum", "Vulnerability script", "nmap --script vuln example.com", model.RiskAttack, model.TargetDomain, model.TagNoisy),
			}},
		{Tool: model.Tool{Slug: "curl", Name: "curl", Section: "web", OS: []model.OS{}},
			Categories: []model.Category{{Slug: "http", Order: 1, Name: model.LangText{EN: "HTTP"}}},
			Commands: []model.Command{
				seedCmd(idCurl, "http", "Probe headers", "curl -sI https://example.com", model.RiskPassive, model.TargetURL, model.TagReal),
			}},
	}
	for _, f := range files {
		if err := st.UpsertToolFile(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "targets"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "uploads", "icons"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := server.Config{
		Addr: testHost, AllowedHosts: map[string]struct{}{testHost: {}}, Version: "test", Store: st, DataDir: dataDir,
	}
	if tweak != nil {
		tweak(&cfg)
	}
	srv := server.New(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	e := &env{t: t, ts: ts, st: st, db: db, dir: dataDir}
	var sess struct {
		CSRF string `json:"csrf"`
	}
	if code, _ := e.do("GET", "/api/v1/session", nil, &sess); code != 200 || sess.CSRF == "" {
		t.Fatalf("session: code %d csrf %q", code, sess.CSRF)
	}
	e.csrf = sess.CSRF
	return e
}

// do sends a request with the correct Host, CSRF and JSON headers. body may be
// nil, a string (sent raw) or any JSON-encodable value. out (optional) is
// decoded from the response. Returns status and the raw response.
func (e *env) do(method, path string, body any, out any) (int, *http.Response) {
	e.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = bytes.NewBufferString(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Host = testHost
	req.Header.Set("Content-Type", "application/json")
	if e.csrf != "" {
		req.Header.Set("X-ToolBook-CSRF", e.csrf)
	}
	resp, err := e.ts.Client().Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			e.t.Fatalf("%s %s: decode %q: %v", method, path, raw, err)
		}
	}
	return resp.StatusCode, resp
}

// page is the list envelope with items kept generic.
type page struct {
	Items     []map[string]any `json:"items"`
	Page      int              `json:"page"`
	PerPage   int              `json:"per_page"`
	Total     int              `json:"total"`
	Pages     int              `json:"pages"`
	Truncated bool             `json:"truncated"`
}

func (p page) ids() []string {
	out := []string{}
	for _, it := range p.Items {
		out = append(out, it["id"].(string))
	}
	return out
}

func (e *env) list(path string) page {
	e.t.Helper()
	var p page
	if code, _ := e.do("GET", path, nil, &p); code != 200 {
		e.t.Fatalf("GET %s = %d", path, code)
	}
	if p.Items == nil {
		e.t.Fatalf("GET %s: items is null, want []", path)
	}
	return p
}

// row reads one column set from the DB directly (bypasses the store's deleted filters).
func (e *env) row(query string, args ...any) []any {
	e.t.Helper()
	cols, err := e.db.Query(query, args...)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = cols.Close() }()
	names, _ := cols.Columns()
	if !cols.Next() {
		return nil
	}
	vals := make([]any, len(names))
	ptrs := make([]any, len(names))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := cols.Scan(ptrs...); err != nil {
		e.t.Fatal(err)
	}
	return vals
}

func validCommandBody(category, command string) map[string]any {
	return map[string]any{
		"category": category, "command": command, "risk": "noisy",
		"title":       map[string]string{"uz": "Yangi buyruq", "en": "New command"},
		"explanation": map[string]any{"uz": map[string]string{"summary": "xulosa"}, "en": map[string]string{"summary": "summary"}},
		"targets":     []string{"ip"}, "tags": []string{"real"},
	}
}
