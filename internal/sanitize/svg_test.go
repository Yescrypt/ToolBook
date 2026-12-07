// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package sanitize

import (
	"strings"
	"testing"
)

func TestSVGAllowsCleanIcon(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><title>nmap</title>` +
		`<path d="M0 0h24v24H0z" fill="#000"/><g><circle cx="1" cy="1" r="1"/></g></svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, want := range []string{"<svg", "<title>nmap</title>", "<path", "<circle", "</g>", "</svg>"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output missing %q, got %q", want, out)
		}
	}
}

func TestSVGStripsScriptAndForeignObject(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script>` +
		`<foreignObject><div onclick="alert(2)">x</div></foreignObject><path d="M0 0"/></svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	for _, bad := range []string{"script", "alert", "foreignObject", "onclick", "<div"} {
		if strings.Contains(s, bad) {
			t.Errorf("output still contains %q: %s", bad, s)
		}
	}
	if !strings.Contains(s, "<path") {
		t.Errorf("legitimate sibling <path> was dropped: %s", s)
	}
}

func TestSVGStripsEventHandlerAttrs(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg"><path onload="alert(1)" onmouseover="alert(2)" d="M0 0" fill="red"/></svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "onload") || strings.Contains(s, "onmouseover") || strings.Contains(s, "alert") {
		t.Errorf("event handler attribute survived: %s", s)
	}
	if !strings.Contains(s, `fill="red"`) {
		t.Errorf("safe attribute was dropped: %s", s)
	}
}

func TestSVGHrefRules(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">` +
		`<path d="M0 0" xlink:href="#internal"/>` +
		`<path d="M0 0" xlink:href="https://evil.example/x.svg#foo"/>` +
		`<path d="M0 0" href="javascript:alert(1)"/>` +
		`</svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, `xlink:href="#internal"`) {
		t.Errorf("internal #id xlink:href should survive: %s", s)
	}
	if strings.Contains(s, "evil.example") || strings.Contains(s, "javascript:") {
		t.Errorf("external/javascript href survived: %s", s)
	}
}

func TestSVGStyleURLRule(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg">` +
		`<path d="M0 0" style="fill:url(https://evil.example/x.png)"/>` +
		`<path d="M0 0" style="fill:red"/>` +
		`</svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "url(") || strings.Contains(s, "evil.example") {
		t.Errorf("style with url() survived: %s", s)
	}
	if !strings.Contains(s, `style="fill:red"`) {
		t.Errorf("safe style attribute was dropped: %s", s)
	}
}

func TestSVGDropsDoctypeAndComments(t *testing.T) {
	in := `<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY xxe "pwned">]>` +
		`<!-- a comment --><svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "DOCTYPE") || strings.Contains(s, "comment") || strings.Contains(s, "pwned") {
		t.Errorf("doctype/comment content survived: %s", s)
	}
	if !strings.Contains(s, "<path") {
		t.Errorf("legitimate content was dropped: %s", s)
	}
}

func TestSVGEntityExpansionRejected(t *testing.T) {
	// Go's xml.Decoder in strict mode (default) does not support
	// custom DOCTYPE-defined entities — a reference to one is a parse
	// error, not silent expansion. This pins that behavior down.
	in := `<!DOCTYPE svg [<!ENTITY xxe "pwned">]><svg xmlns="http://www.w3.org/2000/svg"><title>&xxe;</title></svg>`
	_, err := SVG([]byte(in))
	if err == nil {
		t.Fatal("expected an error for an undefined custom entity, got none")
	}
}

func TestSVGMalformedInput(t *testing.T) {
	for _, in := range []string{"", "not xml at all", "<svg><path></svg>"} {
		if _, err := SVG([]byte(in)); err == nil {
			t.Errorf("SVG(%q): expected error, got none", in)
		}
	}
}

func TestSVGRejectsDisallowedElementEntirely(t *testing.T) {
	in := `<svg xmlns="http://www.w3.org/2000/svg"><image href="data:image/png;base64,AAAA"/><path d="M0 0"/></svg>`
	out, err := SVG([]byte(in))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "<image") || strings.Contains(s, "data:image") {
		t.Errorf("non-whitelisted <image> element survived: %s", s)
	}
	if !strings.Contains(s, "<path") {
		t.Errorf("legitimate sibling was dropped: %s", s)
	}
}
