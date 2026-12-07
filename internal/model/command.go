// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

// Flag documents one command-line flag inside an explanation.
type Flag struct {
	Flag string `json:"flag"`
	Desc string `json:"desc"`
}

// ExplanationBody is the per-language explanation of a command (SPEC §6.3).
// Summary is required whenever the body is present; Flags/Example/Notes are
// optional.
type ExplanationBody struct {
	Summary string `json:"summary"`
	Flags   []Flag `json:"flags,omitempty"`
	Example string `json:"example,omitempty"`
	Notes   string `json:"notes,omitempty"`
}

// Explanation holds the bilingual explanation of a command. At least one of
// UZ/EN MUST be set (SPEC §11); the validator enforces this.
type Explanation struct {
	UZ *ExplanationBody `json:"uz,omitempty"`
	EN *ExplanationBody `json:"en,omitempty"`
}

// Command is a single copyable command (SPEC §6.3 "commands[]" entry).
type Command struct {
	ID          string       `json:"id"`
	Category    string       `json:"category"`
	Title       LangText     `json:"title"`
	Command     string       `json:"command"`
	Explanation Explanation  `json:"explanation"`
	Targets     []TargetKind `json:"targets,omitempty"`
	Tags        []Tag        `json:"tags,omitempty"`
	Risk        Risk         `json:"risk"`
	OS          []OS         `json:"os,omitempty"`
	Author      string       `json:"author,omitempty"`
	Created     string       `json:"created,omitempty"`
	Updated     string       `json:"updated,omitempty"`
}
