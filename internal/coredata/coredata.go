// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package coredata embeds the repository's data/ files (SPEC §6.8).
package coredata

import (
	"embed"
	"io/fs"
	"strings"
)

// files is filled by `make coredata` before `go build`.
//
//go:embed all:files
var files embed.FS

// FS returns the embedded data root (it holds tools/, workflows/ and icons/).
func FS() fs.FS {
	sub, err := fs.Sub(files, "files")
	if err != nil {
		panic("coredata: embed is broken: " + err.Error())
	}
	return sub
}

// Icon returns the embedded bytes of data/icons/<slug>.<ext>, and whether it exists.
func Icon(slug, ext string) ([]byte, bool) {
	if slug == "" || strings.ContainsAny(slug, "/\\.") || strings.ContainsAny(ext, "/\\.") {
		return nil, false
	}
	b, err := files.ReadFile("files/icons/" + slug + "." + ext)
	return b, err == nil
}
