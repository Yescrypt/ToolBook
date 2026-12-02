// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

package icons

import (
	"strings"
	"testing"
)

func TestLetter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		slug, name, text, color string
	}{
		{"nmap", "Nmap", ">NM<", colors[fnv32("nmap")%8]},
		{"sqlmap-pro", "Sql Map", ">SM<", colors[fnv32("sqlmap-pro")%8]},
		{"x", "  curl  ", ">CU<", colors[fnv32("x")%8]},
		{"a", "<b>", ">&lt;B<", colors[fnv32("a")%8]},
	}
	for _, tt := range tests {
		got := string(Letter(tt.slug, tt.name))
		if !strings.Contains(got, tt.text) || !strings.Contains(got, `fill="`+tt.color+`"`) {
			t.Errorf("Letter(%q,%q) = %s", tt.slug, tt.name, got)
		}
	}
	// 0x811c9dc5 for "" and FNV-1a of "a" are well-known values.
	if fnv32("") != 0x811c9dc5 || fnv32("a") != 0xe40c292c {
		t.Fatalf("fnv32 mismatch: %x %x", fnv32(""), fnv32("a"))
	}
	if a, b := Letter("nmap", "Nmap"), Letter("nmap", "Nmap"); string(a) != string(b) {
		t.Fatal("not deterministic")
	}
}

func TestFindSimpleIcon(t *testing.T) {
	t.Parallel()
	tests := []struct {
		slug string
		want bool
	}{{"placeholder", true}, {"definitely-not-an-icon", false}, {"", false}, {"../x", false}}
	for _, tt := range tests {
		if b, ok := FindSimpleIcon(tt.slug); ok != tt.want || (ok && !strings.Contains(string(b), "<svg")) {
			t.Errorf("FindSimpleIcon(%q) ok=%v", tt.slug, ok)
		}
	}
}

func TestSearchSimpleIcons(t *testing.T) {
	t.Parallel()
	if got := SearchSimpleIcons("PLACEHOLD", 10); len(got) != 1 || got[0] != "placeholder" {
		t.Fatalf("got %v", got)
	}
	if got := SearchSimpleIcons("zzzz-none", 10); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	if got := SearchSimpleIcons("", 0); len(got) != 0 {
		t.Fatalf("limit 0 got %v", got)
	}
}

func TestBadgeWrapsGlyphOnALightPlate(t *testing.T) {
	raw, ok := FindSimpleIcon("docker")
	if !ok {
		t.Fatal("docker icon missing")
	}
	out := string(Badge(raw))
	if !strings.HasPrefix(out, "<svg") || !strings.Contains(out, "<circle") || !strings.Contains(out, "<path") {
		t.Fatalf("badge malformed: %.120s", out)
	}
	if strings.Count(out, "<svg") != 1 || !strings.HasSuffix(out, "</svg>") {
		t.Fatal("badge must be one svg document")
	}
	if string(Badge([]byte("not svg"))) != "not svg" {
		t.Fatal("non-svg input must pass through")
	}
}
