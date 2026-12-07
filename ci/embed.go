// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package ci embeds the data-quality lists (SPEC §15.3) so the single
// binary carries them — `toolbook serve`'s live API needs the exact same
// allow/forbid lists as `toolbook validate` and CI, with no dependency on
// a ci/ directory existing next to the running binary.
package ci

import "embed"

//go:embed allowed-domains.txt forbidden-patterns.txt
var FS embed.FS
