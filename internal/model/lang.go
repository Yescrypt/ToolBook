// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

// LangText holds a piece of bilingual content. At least one of UZ/EN MUST
// be set (SPEC §11); the validator enforces this, the type does not.
type LangText struct {
	UZ string `json:"uz,omitempty"`
	EN string `json:"en,omitempty"`
}

// IsEmpty reports whether neither language has text.
func (t LangText) IsEmpty() bool {
	return t.UZ == "" && t.EN == ""
}
