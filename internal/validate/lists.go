// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// LoadAllowedDomains reads ci/allowed-domains.txt: one domain per line,
// blank lines and `#` comments ignored. Returned as a lowercase set for
// IsAllowedDomain's `extra` parameter.
func LoadAllowedDomains(r io.Reader) (map[string]bool, error) {
	out := map[string]bool{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[strings.ToLower(line)] = true
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("validate: read allowed-domains: %w", err)
	}
	return out, nil
}

// ForbiddenPattern is one compiled line of ci/forbidden-patterns.txt.
type ForbiddenPattern struct {
	Regexp  *regexp.Regexp
	Comment string
}

// LoadForbiddenPatterns reads ci/forbidden-patterns.txt: each non-comment,
// non-blank line is `<regex><TAB><comment>` (SPEC §15.3).
func LoadForbiddenPatterns(r io.Reader) ([]ForbiddenPattern, error) {
	var out []ForbiddenPattern
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		pattern, comment, _ := strings.Cut(line, "\t")
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("validate: bad forbidden pattern %q: %w", pattern, err)
		}
		out = append(out, ForbiddenPattern{Regexp: re, Comment: strings.TrimSpace(comment)})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("validate: read forbidden-patterns: %w", err)
	}
	return out, nil
}

// FindForbidden returns the first forbidden pattern that matches text, if
// any (E_FORBIDDEN).
func FindForbidden(text string, patterns []ForbiddenPattern) *ForbiddenPattern {
	for i := range patterns {
		if patterns[i].Regexp.MatchString(text) {
			return &patterns[i]
		}
	}
	return nil
}
