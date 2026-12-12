// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultDataDir returns os.UserConfigDir()/ToolBook, creating it (and
// uploads/targets subdirectories) with 0700 permissions if missing
// (SPEC §8.1).
func DefaultDataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("app: resolve user config dir: %w", err)
	}
	dir := filepath.Join(base, "ToolBook")
	if err := EnsureDataDir(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// EnsureDataDir creates dir (and its uploads/icons, targets subdirectories)
// with 0700 permissions.
func EnsureDataDir(dir string) error {
	for _, sub := range []string{"", "uploads/icons", "targets"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			return fmt.Errorf("app: create data dir %q: %w", filepath.Join(dir, sub), err)
		}
	}
	return nil
}

// AllowedHosts builds the exact Host header allow-list for the given port
// (SPEC §12.1): 127.0.0.1:<port>, localhost:<port>, [::1]:<port>.
func AllowedHosts(port int) map[string]struct{} {
	return map[string]struct{}{
		fmt.Sprintf("127.0.0.1:%d", port): {},
		fmt.Sprintf("localhost:%d", port): {},
		fmt.Sprintf("[::1]:%d", port):     {},
	}
}

// DevOrigins is the Origin allow-list for CSRF checking when running
// against `next dev`'s proxy (`make dev`, `toolbook serve --data-dir-repo`):
// the browser's real origin is the Next dev server (SPEC §16.1's fixed
// convention, port 3000), not the Go server's own, so the CSRF Origin
// check needs this in addition to AllowedHosts. It must never widen
// hostCheck's Host-header allow-list (DNS-rebinding protection) — only the
// separate Origin check that csrfCheck performs.
func DevOrigins() map[string]struct{} {
	return map[string]struct{}{
		"127.0.0.1:3000": {},
		"localhost:3000": {},
		"[::1]:3000":     {},
	}
}

// ListenHost returns the host part of the listen address: "127.0.0.1"
// unless TOOLBOOK_IN_DOCKER=1 is set, in which case "0.0.0.0" (SPEC §16.3).
// The --listen flag does not exist by design — this is the only escape
// hatch, and Host header checking still applies.
func ListenHost() string {
	if os.Getenv("TOOLBOOK_IN_DOCKER") == "1" {
		return "0.0.0.0"
	}
	return "127.0.0.1"
}

// BooksDir is shared by the PDF storage and the offline profile backup.
func BooksDir(dataDir string) string {
	if dir := os.Getenv("TOOLBOOK_BOOKS_DIR"); filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(dataDir, "books")
}

// TargetFilePath resolves a portable upload reference. Older profiles carry
// absolute paths, which retain their existing behavior.
func TargetFilePath(dataDir, value string) string {
	if name, ok := strings.CutPrefix(value, "targets/"); ok && filepath.IsLocal(name) && filepath.Base(name) == name {
		return filepath.Join(dataDir, "targets", name)
	}
	return value
}
