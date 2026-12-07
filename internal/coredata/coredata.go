// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package coredata embeds the repository's data/ files (SPEC §6.8).
package coredata

import (
	"embed"
	"io/fs"
)

// files is filled by `make coredata` before `go build`.
//
//go:embed all:files
var files embed.FS

// FS returns the embedded data root (it holds tools/ and workflows/).
func FS() fs.FS {
	sub, err := fs.Sub(files, "files")
	if err != nil {
		panic("coredata: embed is broken: " + err.Error())
	}
	return sub
}
