// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "toolbook"
	keyringUser    = "github-token"
)

// ghBinary is the `gh` fallback's command name; tests point it at a name
// that can't resolve to force the keyring-only path.
var ghBinary = "gh"

// DisableGHFallbackForTest points the `gh` fallback at a binary that can't
// exist, so GetToken/HasToken reflect the keyring only — for tests run on a
// machine where `gh auth login` is already active (this package's own and
// internal/api's). Restore with the returned func.
func DisableGHFallbackForTest() (restore func()) {
	old := ghBinary
	ghBinary = "toolbook-gh-does-not-exist"
	return func() { ghBinary = old }
}

// ErrNoToken means no GitHub token is available from the keyring or `gh`.
var ErrNoToken = errors.New("sync: no GitHub token configured")

// SetToken stores tok in the OS keyring (SPEC §12.6 — never in the DB, a
// log, or a backup).
func SetToken(tok string) error {
	if err := keyring.Set(keyringService, keyringUser, tok); err != nil {
		return err
	}
	return nil
}

// ClearToken removes any stored token.
func ClearToken() error {
	err := keyring.Delete(keyringService, keyringUser)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// HasToken reports whether a token is available without returning it.
func HasToken() bool {
	_, err := GetToken(context.Background())
	return err == nil
}

// GetToken resolves the GitHub token: the OS keyring first, then `gh auth
// token` (a fixed, argument-less CLI invocation, no shell) when the `gh`
// CLI is installed and logged in (SPEC §12.6).
func GetToken(ctx context.Context) (string, error) {
	if v, err := keyring.Get(keyringService, keyringUser); err == nil && v != "" {
		return v, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, ghBinary, "auth", "token").Output()
	if err != nil {
		return "", ErrNoToken
	}
	tok := strings.TrimSpace(string(out))
	if tok == "" {
		return "", ErrNoToken
	}
	return tok, nil
}
