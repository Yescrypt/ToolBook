// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package schema embeds ToolBook's JSON Schema files so internal/validate
// (and anything else that needs them) gets them from the single binary,
// not a path relative to the current working directory.
package schema

import "embed"

//go:embed tool.v1.json workflow.v1.json
var FS embed.FS
