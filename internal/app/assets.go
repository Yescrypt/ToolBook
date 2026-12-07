// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package app

import (
	"embed"
	"io/fs"
)

// webout is populated by `make web` before `go build` runs (see Makefile and
// web/scripts/csp-hashes.mjs). It holds the Next.js static export plus
// csp-hashes.json. The "all:" prefix is required: Next's own _next/ asset
// directory starts with "_", which plain go:embed silently excludes.
//
//go:embed all:webout
var webout embed.FS

// WebAssets returns the embedded Next.js static export, rooted so paths
// like "index.html" and "csp-hashes.json" resolve directly.
func WebAssets() fs.FS {
	sub, err := fs.Sub(webout, "webout")
	if err != nil {
		panic("app: webout embed is broken: " + err.Error())
	}
	return sub
}
