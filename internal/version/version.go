// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package version holds build-time version metadata and the authorship banner.
package version

import (
	"fmt"
	"strings"
)

// Set via -ldflags at build time (see Makefile).
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Author is the fixed authorship string required everywhere (SPEC §19).
const Author = "Omadbek Xusanboyev / Yescrypt"

// Banner returns the full version line, e.g.:
// "ToolBook v0.1.0 (abc1234, 2026-11-30) — built by Omadbek Xusanboyev / Yescrypt".
func Banner() string {
	return fmt.Sprintf("ToolBook v%s (%s, %s) — built by %s", strings.TrimPrefix(Version, "v"), Commit, Date, Author)
}
