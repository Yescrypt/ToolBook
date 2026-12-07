// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

// Icon describes where a tool's icon comes from (SPEC §10.6).
type Icon struct {
	Type  IconType `json:"type"`
	Value string   `json:"value,omitempty"`
}

// Install is one install-command row shown in the tool's Install tabs
// (SPEC §9.3).
type Install struct {
	Method  InstallMethod `json:"method"`
	Command string        `json:"command"`
}

// Tool is a single tool's metadata (SPEC §6.3 "tool" object).
type Tool struct {
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Section       string    `json:"section"`
	ExtraSections []string  `json:"extra_sections,omitempty"`
	Description   LangText  `json:"description"`
	Homepage      string    `json:"homepage,omitempty"`
	Repo          string    `json:"repo,omitempty"`
	Icon          *Icon     `json:"icon,omitempty"`
	OS            []OS      `json:"os"`
	Install       []Install `json:"install,omitempty"`
	Tags          []Tag     `json:"tags,omitempty"`
}

// Category is one grouping of commands within a tool (SPEC §6.3).
type Category struct {
	Slug  string   `json:"slug"`
	Order int      `json:"order"`
	Name  LangText `json:"name"`
}

// ToolFile is the full shape of data/tools/<slug>.json.
type ToolFile struct {
	Schema        string     `json:"$schema"`
	SchemaVersion int        `json:"schema_version"`
	Tool          Tool       `json:"tool"`
	Categories    []Category `json:"categories"`
	Commands      []Command  `json:"commands"`
}
