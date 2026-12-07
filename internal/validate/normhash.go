// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
)

var spaceTabRun = regexp.MustCompile(`[ \t]+`)

// Normalize implements the 5 rules of SPEC §6.7: CRLF -> LF, join
// backslash-continued lines into one, trim the ends, collapse runs of
// spaces/tabs into one space. Placeholder names and letter case are left
// untouched on purpose — they are significant for duplicate detection.
func Normalize(command string) string {
	s := strings.ReplaceAll(command, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\\\n", " ")
	s = strings.TrimSpace(s)
	return spaceTabRun.ReplaceAllString(s, " ")
}

// NormHash is the first 16 hex characters of sha256(Normalize(command))
// (SPEC §6.7), used to detect exact duplicates within a tool.
func NormHash(command string) string {
	sum := sha256.Sum256([]byte(Normalize(command)))
	return hex.EncodeToString(sum[:])[:16]
}

// SortedTokenHash hashes the command's whitespace-separated tokens after
// sorting them, so flag-order permutations of the same command collapse to
// the same value (SPEC §6.7 "near duplicate": W_NEAR_DUPLICATE).
func SortedTokenHash(command string) string {
	tokens := strings.Fields(Normalize(command))
	sorted := append([]string(nil), tokens...)
	sort.Strings(sorted)
	sum := sha256.Sum256([]byte(strings.Join(sorted, " ")))
	return hex.EncodeToString(sum[:])[:16]
}
