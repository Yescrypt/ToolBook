// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package icons serves tool icons: server-rendered letter avatars and the
// embedded Simple Icons set (SPEC §10.6).
package icons

import (
	"embed"
	"fmt"
	"html"
	"sort"
	"strings"
	"unicode"
)

//go:embed simpleicons/*.svg
var simpleFS embed.FS

// Same order as the --color-avatar-* tokens in web/src/styles/tokens.css.
var colors = [8]string{"#2563eb", "#7c3aed", "#be185d", "#dc2626", "#b45309", "#047857", "#0e7490", "#4f46e5"}

func fnv32(s string) uint32 {
	h := uint32(0x811c9dc5)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 0x01000193
	}
	return h
}

func initials(name string) string {
	words := strings.Fields(name)
	var out []rune
	if len(words) >= 2 {
		out = []rune{[]rune(words[0])[0], []rune(words[1])[0]}
	} else {
		out = []rune(strings.TrimSpace(name))
		if len(out) > 2 {
			out = out[:2]
		}
	}
	return strings.ToUpper(string(out))
}

// Letter renders a server-side SVG letter avatar (SPEC §10.6 priority 3),
// matching web/src/components/ToolIcon.tsx's fnv32+initials algorithm
// exactly so the visual result doesn't change when upgraded from a
// client-rendered span to this server-rendered <img>.
func Letter(slug, name string) []byte {
	text := html.EscapeString(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, initials(name)))
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40" width="40" height="40">`+
		`<rect width="40" height="40" rx="8" fill="%s"/>`+
		`<text x="20" y="20" fill="#ffffff" font-family="system-ui,sans-serif" font-size="16" font-weight="600" `+
		`text-anchor="middle" dominant-baseline="central">%s</text></svg>`, colors[fnv32(slug)%8], text))
}

// FindSimpleIcon returns the embedded Simple Icons SVG for slug (exact
// filename match, e.g. "nmap" -> simpleicons/nmap.svg), and whether it exists.
func FindSimpleIcon(slug string) ([]byte, bool) {
	if slug == "" || strings.ContainsAny(slug, "/\\.") {
		return nil, false
	}
	b, err := simpleFS.ReadFile("simpleicons/" + slug + ".svg")
	return b, err == nil
}

// SearchSimpleIcons returns up to limit embedded icon slugs whose filename
// contains query (case-insensitive substring match), sorted alphabetically.
// Used by the frontend's icon-picker search.
func SearchSimpleIcons(query string, limit int) []string {
	entries, _ := simpleFS.ReadDir("simpleicons") // embedded; cannot fail
	q := strings.ToLower(query)
	out := []string{}
	for _, e := range entries {
		slug := strings.TrimSuffix(e.Name(), ".svg")
		if strings.Contains(slug, q) {
			out = append(out, slug)
		}
	}
	sort.Strings(out)
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Badge puts a monochrome Simple Icons glyph on a light round plate so it
// stays readable on both the dark and the light theme (the raw glyphs default
// to black) and matches the round letter avatars. Anything that is not a
// plain <svg>…</svg> document is returned unchanged.
func Badge(svg []byte) []byte {
	s := string(svg)
	open := strings.Index(s, "<svg")
	end := strings.LastIndex(s, "</svg>")
	if open < 0 || end < 0 {
		return svg
	}
	gt := strings.Index(s[open:], ">")
	if gt < 0 {
		return svg
	}
	inner := s[open+gt+1 : end]
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" role="img">` +
		`<circle cx="12" cy="12" r="12" fill="#eef1f7"/>` +
		`<g transform="translate(5 5) scale(0.583)" fill="#14213d">` + inner + `</g></svg>`)
}
