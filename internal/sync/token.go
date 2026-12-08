// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "toolbook"
	keyringUser    = "github-token"
)

// ErrNoToken means no GitHub token is stored (not connected).
var ErrNoToken = errors.New("sync: no GitHub token configured")

// TokenDir is the data directory used for the token-file fallback when no OS
// keyring exists (headless Linux, containers, minimal WMs). Set once at
// startup; empty disables the fallback.
var TokenDir string

const tokenFileName = "github-token"

func tokenFile() string {
	if TokenDir == "" {
		return ""
	}
	return filepath.Join(TokenDir, tokenFileName)
}

// SetToken stores tok in the OS keyring (SPEC §12.6 — never in the DB, a
// log, or a backup). Without a usable keyring it falls back to an owner-only
// (0600) file in the data dir, the same trade-off `gh` makes.
func SetToken(tok string) error {
	kerr := keyring.Set(keyringService, keyringUser, tok)
	if kerr == nil {
		if f := tokenFile(); f != "" {
			_ = os.Remove(f) // keyring now holds it; drop any older plain copy
		}
		return nil
	}
	f := tokenFile()
	if f == "" {
		return kerr
	}
	return os.WriteFile(f, []byte(tok), 0o600)
}

// ClearToken removes any stored token.
func ClearToken() error {
	if f := tokenFile(); f != "" {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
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

// GetToken returns the stored GitHub token: the OS keyring first, then the
// owner-only token file fallback.
func GetToken(_ context.Context) (string, error) {
	if v, err := keyring.Get(keyringService, keyringUser); err == nil && v != "" {
		return v, nil
	}
	if f := tokenFile(); f != "" {
		if b, err := os.ReadFile(f); err == nil && strings.TrimSpace(string(b)) != "" {
			return strings.TrimSpace(string(b)), nil
		}
	}
	return "", ErrNoToken
}
