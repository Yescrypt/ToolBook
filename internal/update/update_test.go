// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, cur string
		want        bool
	}{
		{"0.2.0", "0.1.9", true}, {"v1.0.0", "0.9.9", true}, {"0.1.0", "0.1.0", false},
		{"0.1.0", "0.2.0", false}, {"0.10.0", "0.9.0", true}, {"junk", "0.1.0", false},
	} {
		if got := newer(c.latest, c.cur); got != c.want {
			t.Errorf("newer(%q,%q)=%v want %v", c.latest, c.cur, got, c.want)
		}
	}
}

func fixture(t *testing.T, binary []byte, sum string) (*Service, string) {
	t.Helper()
	return fixtureSigned(t, binary, sum, true)
}

func fixtureSigned(t *testing.T, binary []byte, sum string, validSig bool) (*Service, string) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(nil)
	sums := fmt.Sprintf("%s  toolbook_0.2.0_%s_%s\n", sum, runtime.GOOS, runtime.GOARCH)
	sig := ed25519.Sign(priv, []byte(sums))
	if !validSig {
		sig[0] ^= 0xff
	}
	name := fmt.Sprintf("toolbook_0.2.0_%s_%s", runtime.GOOS, runtime.GOARCH)
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	// redirect is tried first (mirrors github.com/.../releases/latest); api
	// stays as the fallback path, exercised by its own tests below.
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/tag/v0.2.0", http.StatusFound)
	})
	mux.HandleFunc("/api", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"tag_name":"v0.2.0","html_url":"https://example.com/r","assets":[
{"name":%q,"browser_download_url":"%s/dl/v0.2.0/bin"},{"name":"SHA256SUMS","browser_download_url":"%s/dl/v0.2.0/sums"},{"name":"SHA256SUMS.sig","browser_download_url":"%s/dl/v0.2.0/sig"}]}`, name, srv.URL, srv.URL, srv.URL)
	})
	mux.HandleFunc("/dl/v0.2.0/toolbook_0.2.0_"+runtime.GOOS+"_"+runtime.GOARCH, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(binary) })
	mux.HandleFunc("/dl/v0.2.0/bin", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(binary) })
	mux.HandleFunc("/dl/v0.2.0/SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(sums)) })
	mux.HandleFunc("/dl/v0.2.0/sums", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(sums)) })
	mux.HandleFunc("/dl/v0.2.0/SHA256SUMS.sig", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(sig) })
	mux.HandleFunc("/dl/v0.2.0/sig", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(sig) })

	exe := filepath.Join(t.TempDir(), "toolbook")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	s := New("0.1.0")
	s.api, s.redirect, s.tagBase, s.assetBase, s.pub = srv.URL+"/api", srv.URL+"/redirect", srv.URL+"/tag/", srv.URL+"/dl/", pub
	s.exe = func() (string, error) { return exe, nil }
	return s, exe
}

func TestCheckAndApplyStandalone(t *testing.T) {
	bin := []byte("new-binary")
	h := sha256.Sum256(bin)
	s, exe := fixture(t, bin, hex.EncodeToString(h[:]))
	info := s.Check(context.Background(), true)
	if !info.Available || info.Latest != "0.2.0" || info.Method != "standalone" {
		t.Fatalf("info: %+v", info)
	}
	if runtime.GOOS != "windows" && !info.CanApply {
		t.Fatal("standalone install must be applicable")
	}
	if err := s.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "new-binary" {
		t.Fatalf("binary not replaced: %q", got)
	}
}

func TestApplyRejectsChecksumMismatch(t *testing.T) {
	s, exe := fixture(t, []byte("tampered"), "0000000000000000000000000000000000000000000000000000000000000000")
	if err := s.Apply(context.Background()); err == nil {
		t.Fatal("a checksum mismatch must fail")
	}
	if got, _ := os.ReadFile(exe); string(got) != "old" {
		t.Fatalf("binary must stay untouched, got %q", got)
	}
}

func TestDevBuildNeverChecks(t *testing.T) {
	s := New("dev")
	if info := s.Check(context.Background(), true); info.Method != "dev" || info.Available {
		t.Fatalf("%+v", info)
	}
}

func TestForeignAssetURLRefused(t *testing.T) {
	s := New("0.1.0")
	if _, err := s.download(context.Background(), "https://evil.example/x", 10); err == nil {
		t.Fatal("URLs outside the project's releases must be refused")
	}
}

func TestApplyRejectsBadSignature(t *testing.T) {
	bin := []byte("evil")
	h := sha256.Sum256(bin)
	s, exe := fixtureSigned(t, bin, hex.EncodeToString(h[:]), false)
	if err := s.Apply(context.Background()); err == nil {
		t.Fatal("a bad signature must refuse the update even when the checksum matches")
	}
	if got, _ := os.ReadFile(exe); string(got) != "old" {
		t.Fatalf("binary must stay untouched, got %q", got)
	}
}

func TestFetchFallsBackToAPIWhenRedirectFails(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound) // simulates the redirect host being unreachable/rate-limited
	})
	mux.HandleFunc("/api", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"tag_name":"v0.3.0","html_url":"https://example.com/r","assets":[]}`)
	})
	s := New("0.1.0")
	s.api, s.redirect = srv.URL+"/api", srv.URL+"/redirect"
	info := s.Check(context.Background(), true)
	if info.Latest != "0.3.0" {
		t.Fatalf("expected fallback to the API release, got %+v", info)
	}
}

func TestStandaloneActionOnWindowsGetsACommandNotApply(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(nil)
	cmd, canApply := standaloneAction("windows", pub)
	if cmd == "" || canApply {
		t.Fatalf("windows standalone must offer a command and never one-click apply, got cmd=%q canApply=%v", cmd, canApply)
	}
	cmd, canApply = standaloneAction("linux", pub)
	if cmd != "" || !canApply {
		t.Fatalf("linux standalone with a signing key must allow apply and need no command, got cmd=%q canApply=%v", cmd, canApply)
	}
	if _, canApply := standaloneAction("linux", nil); canApply {
		t.Fatal("standalone without an embedded signing key must never allow apply")
	}
}

func TestOneClickNeedsASigningKey(t *testing.T) {
	bin := []byte("x")
	h := sha256.Sum256(bin)
	s, _ := fixture(t, bin, hex.EncodeToString(h[:]))
	s.pub = nil
	if info := s.Check(context.Background(), true); info.CanApply {
		t.Fatal("without an embedded public key the one-click update must stay off")
	}
}
