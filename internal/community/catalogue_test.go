// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package community

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPublishedCatalogue(t *testing.T) {
	data, err := os.ReadFile("../../docs/site/community-books.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err != nil {
		t.Fatal(err)
	}
}

func TestParsePublicCatalogue(t *testing.T) {
	book := Book{
		ID: "example-user-ab0123456789cdef", Owner: "example-user", Title: "Example manual", Author: "Example team",
		PDFURL: "https://publisher.example.org/books/manual.pdf", SourceURL: "https://publisher.example.org/manual",
		CoverURL: "https://upload.wikimedia.org/example/cover.jpg", License: "CC BY 4.0",
	}
	data, err := json.Marshal(Catalogue{Books: []Book{book}})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(data)
	if err != nil || len(parsed.Books) != 1 || parsed.Books[0] != book {
		t.Fatalf("Parse(data) = %+v, %v", parsed, err)
	}
	duplicate, err := json.Marshal(Catalogue{Books: []Book{book, book}})
	if err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]string{
		"private field": strings.Replace(string(data), `"license":`, `"private_note":"local only","license":`, 1),
		"wrong owner":   strings.ReplaceAll(string(data), `"owner":"example-user"`, `"owner":"other-user"`),
		"duplicate IDs": string(duplicate),
		"null books":    `{"books":null}`,
		"trailing":      string(data) + ` {}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(bad)); err == nil {
				t.Fatal("invalid catalogue accepted")
			}
		})
	}
}

func TestPublicBookLinks(t *testing.T) {
	for _, raw := range []string{
		"file:///books/manual.pdf",
		"http://publisher.example.org/manual.pdf",
		"https://user@publisher.example.org/manual.pdf",
		"https://publisher.example.org/manual.pdf?token=test",
		"https://publisher.example.org/manual.pdf#secret",
		"https://localhost/manual.pdf",
		"https://printer.local/manual.pdf",
		"https://localhost.localdomain/manual.pdf",
		"https://127.0.0.1/manual.pdf",
		"https://[::1]/manual.pdf",
		"https://publisher.example.org:8443/manual.pdf",
		"https://publisher.example.org\\@evil.org/manual.pdf",
	} {
		t.Run(raw, func(t *testing.T) {
			if PublicURL(raw) {
				t.Fatal("unsafe public URL accepted")
			}
		})
	}
	if !PublicURL("https://publisher.example.org:443/manual.pdf") {
		t.Fatal("valid public URL refused")
	}
	if !CoverURL("https://raw.githubusercontent.com/example/books/main/cover.png") {
		t.Fatal("valid cover URL refused")
	}
	if CoverURL("https://upload.wikimedia.org.evil.org/cover.png") {
		t.Fatal("unapproved cover host accepted")
	}
}
