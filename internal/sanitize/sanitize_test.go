// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sanitize

import "testing"

func TestText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"strips NUL", "abc\x00def", "abcdef"},
		{"strips newline and tab", "abc\ndef\tghi", "abcdefghi"},
		{"strips invalid UTF-8", "abc\xffdef", "abcdef"},
		{"keeps ordinary text", "Servis versiyasini aniqlash", "Servis versiyasini aniqlash"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Text(tt.in); got != tt.want {
				t.Errorf("Text(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCommandText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"strips NUL but keeps newline/tab", "nmap\x00 -sV\n\t{{IP}}", "nmap -sV\n\t{{IP}}"},
		{"strips other control chars", "nmap\x01 -sV {{IP}}", "nmap -sV {{IP}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CommandText(tt.in); got != tt.want {
				t.Errorf("CommandText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"strips script tags", "note <script>alert(1)</script> here", "note  here"},
		{"strips html but keeps markdown text", "**bold** and _italic_", "**bold** and _italic_"},
		{"keeps newlines for paragraphs", "line one\nline two", "line one\nline two"},
		{"strips NUL", "a\x00b", "ab"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Markdown(tt.in); got != tt.want {
				t.Errorf("Markdown(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
