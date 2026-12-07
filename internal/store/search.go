// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package store

import (
	"errors"
	"strings"
)

// maxSearchTokens caps how many words of a search query are used, so a
// pathological input can't build an enormous MATCH expression.
const maxSearchTokens = 16

// ErrEmptyQuery is returned by BuildFTSQuery for a blank/whitespace-only query.
var ErrEmptyQuery = errors.New("store: empty search query")

// BuildFTSQuery turns a raw user search string into a safe FTS5 MATCH
// expression: every token is wrapped in a quoted string literal (so FTS5
// operators like AND/OR/NOT/NEAR/column: and parentheses are always
// treated as literal text, never syntax), and the last token gets a `*`
// prefix-match suffix (SPEC §8.4: "har bir token qo'shtirnoqqa olinadi,
// oxirgi tokenga prefiks *, xom FTS sintaksisi qabul qilinmaydi").
func BuildFTSQuery(q string) (string, error) {
	fields := strings.Fields(q)
	if len(fields) == 0 {
		return "", ErrEmptyQuery
	}
	if len(fields) > maxSearchTokens {
		fields = fields[:maxSearchTokens]
	}
	parts := make([]string, len(fields))
	for i, f := range fields {
		quoted := `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
		if i == len(fields)-1 {
			quoted += "*"
		}
		parts[i] = quoted
	}
	return strings.Join(parts, " "), nil
}
