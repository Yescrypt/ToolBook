// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

// Package community describes the public book catalogue and its allowed links.
package community

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxCatalogueBytes = 2 << 20
	maxBooks          = 1000
)

type Book struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
	Uploader    string `json:"uploader,omitempty"`
	PDFURL      string `json:"pdf_url"`
	CoverURL    string `json:"cover_url,omitempty"`
	License     string `json:"license"`
	SourceURL   string `json:"source_url"`
	Owner       string `json:"owner"`
}

type Catalogue struct {
	Books []Book `json:"books"`
}

var (
	loginPattern    = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$`)
	idHashPattern   = regexp.MustCompile(`^[a-f0-9]{16,64}$`)
	dnsLabelPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
)

// Parse checks the size, structure, and contents of the official catalogue.
func Parse(data []byte) (Catalogue, error) {
	if len(data) > MaxCatalogueBytes || !utf8.Valid(data) {
		return Catalogue{}, errors.New("invalid community catalogue size or encoding")
	}

	var catalogue Catalogue
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&catalogue); err != nil {
		return Catalogue{}, fmt.Errorf("decode community catalogue: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return Catalogue{}, errors.New("unexpected data after community catalogue")
	}
	if catalogue.Books == nil || len(catalogue.Books) > maxBooks {
		return Catalogue{}, errors.New("invalid community catalogue book list")
	}

	ids := make(map[string]struct{}, len(catalogue.Books))
	for i, book := range catalogue.Books {
		if err := ValidateBook(book); err != nil {
			return Catalogue{}, fmt.Errorf("community book %d: %w", i+1, err)
		}
		if _, duplicate := ids[book.ID]; duplicate {
			return Catalogue{}, fmt.Errorf("community book %d: duplicate ID", i+1)
		}
		ids[book.ID] = struct{}{}
	}
	return catalogue, nil
}

// ValidateBook checks one public entry before it is committed.
func ValidateBook(book Book) error {
	if !loginPattern.MatchString(book.Owner) || strings.Contains(book.Owner, "--") {
		return errors.New("invalid GitHub owner")
	}
	suffix, owned := strings.CutPrefix(book.ID, book.Owner+"-")
	if !owned || !idHashPattern.MatchString(suffix) {
		return errors.New("invalid public book ID")
	}

	for _, field := range []struct {
		name     string
		text     string
		required bool
		maxRunes int
	}{
		{"title", book.Title, true, 240},
		{"author", book.Author, true, 160},
		{"description", book.Description, false, 8192},
		{"category", book.Category, false, 160},
		{"uploader", book.Uploader, false, 160},
		{"license", book.License, true, 500},
	} {
		if (field.required && strings.TrimSpace(field.text) == "") || utf8.RuneCountInString(field.text) > field.maxRunes {
			return fmt.Errorf("invalid %s", field.name)
		}
	}

	if !PublicURL(book.PDFURL) || !PublicURL(book.SourceURL) {
		return errors.New("PDF and source require public HTTPS URLs without credentials, query strings or fragments")
	}
	if book.CoverURL != "" && !CoverURL(book.CoverURL) {
		return errors.New("cover requires a public HTTPS URL on raw.githubusercontent.com or upload.wikimedia.org")
	}
	return nil
}

// PublicURL allows ordinary HTTPS URLs with public DNS names. IP literals,
// local names, and links that may carry access credentials are excluded.
func PublicURL(raw string) bool {
	if raw == "" || len(raw) > 2048 || strings.ContainsAny(raw, "\\?#") || strings.ContainsFunc(raw, func(r rune) bool {
		return unicode.IsControl(r) || unicode.IsSpace(r)
	}) {
		return false
	}

	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Host == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if len(host) > 253 || net.ParseIP(host) != nil || (parsed.Port() != "" && parsed.Port() != "443") {
		return false
	}

	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if !dnsLabelPattern.MatchString(label) {
			return false
		}
	}

	tld := labels[len(labels)-1]
	if tld[0] < 'a' || tld[0] > 'z' {
		return false
	}
	switch tld {
	case "localhost", "local", "localdomain", "internal", "invalid", "test", "example", "onion", "lan", "home", "arpa", "alt":
		return false
	}
	return true
}

// CoverURL restricts artwork fetched by ToolBook to established public hosts.
func CoverURL(raw string) bool {
	if !PublicURL(raw) {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "raw.githubusercontent.com", "upload.wikimedia.org":
		return true
	default:
		return false
	}
}
