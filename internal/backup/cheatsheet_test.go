// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package backup

import (
	"errors"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/store"
)

type testEnv struct {
	s   *store.Store
	dir string
}

func TestCheatsheet(t *testing.T) {
	ctx, a := seed(t)
	if _, err := a.s.AddTarget(ctx, "ip", "10.9.9.9", ""); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, cat, lang string
		want, notWant   []string
	}{
		{"en all", "", "en", []string{"# Nmap\n", "## A\n", "### T\n", "```\nnmap -sV {{IP}}\n```", "S\n"}, []string{"10.9.9.9", "| Flag"}},
		{"uz falls back to en", "", "uz", []string{"### T\n", "## A\n"}, nil},
		{"unknown category", "zzz", "en", []string{"# Nmap"}, []string{"##"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := Cheatsheet(ctx, a.s, "nmap", tc.cat, tc.lang)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("missing %q in:\n%s", w, out)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(string(out), w) {
					t.Errorf("unexpected %q in:\n%s", w, out)
				}
			}
		})
	}
	if _, err := Cheatsheet(ctx, a.s, "nope", "", "en"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
