// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import "errors"

// ErrNotFound is returned by single-row lookups (GetTool, GetCommand, …)
// when the row doesn't exist or is soft-deleted.
var ErrNotFound = errors.New("store: not found")
