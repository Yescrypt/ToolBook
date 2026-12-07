// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package sanitize cleans text before it is stored, so the importer and the
// API write handlers go through the same rules (SPEC §12.4). It never
// decides whether content is too long — internal/validate owns length
// limits (E_LENGTH).
package sanitize

import (
	"strings"
	"unicode"

	"github.com/microcosm-cc/bluemonday"
)

var markdownPolicy = bluemonday.StrictPolicy()

// Text sanitizes a single-line field (titles, summaries, flag text,
// author names, …): invalid UTF-8 is dropped, and NUL plus every control
// character — including newlines and tabs — is removed.
func Text(s string) string {
	return stripControl(s, false)
}

// CommandText sanitizes the command field: invalid UTF-8 is dropped and
// NUL/control characters are removed, but \n and \t are kept since
// multi-line commands rely on them (SPEC §12.4).
func CommandText(s string) string {
	return stripControl(s, true)
}

// Markdown sanitizes a Markdown-bearing field (command notes, workflow
// step notes): invalid UTF-8 is dropped, NUL and control characters other
// than \n are removed (paragraphs/lists need the newline), and any HTML
// tag is stripped via bluemonday.StrictPolicy — the Markdown text itself
// survives, only raw HTML does not (SPEC §12.4).
func Markdown(s string) string {
	cleaned := stripControlExcept(s, '\n')
	return markdownPolicy.Sanitize(cleaned)
}

func stripControl(s string, keepTabAndNewline bool) string {
	if keepTabAndNewline {
		return stripControlExcept(s, '\n', '\t')
	}
	return stripControlExcept(s)
}

// stripControlExcept drops invalid UTF-8 and every Unicode control
// character except those listed in keep.
func stripControlExcept(s string, keep ...rune) string {
	valid := strings.ToValidUTF8(s, "")
	return strings.Map(func(r rune) rune {
		if !unicode.IsControl(r) {
			return r
		}
		for _, k := range keep {
			if r == k {
				return r
			}
		}
		return -1
	}, valid)
}
