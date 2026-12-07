// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

// InlineStep is a workflow step's command when it has no own data/tools
// entry (SPEC §6.4).
type InlineStep struct {
	Command string   `json:"command"`
	Title   LangText `json:"title,omitempty"`
}

// WorkflowStep is one ordered step of a workflow. Exactly one of CommandID
// or Inline MUST be set; the validator enforces this.
type WorkflowStep struct {
	Order     int         `json:"order"`
	CommandID string      `json:"command_id,omitempty"`
	Inline    *InlineStep `json:"inline,omitempty"`
	Note      LangText    `json:"note,omitempty"`
}

// Workflow is an ordered chain of commands (SPEC §6.4).
type Workflow struct {
	Slug        string         `json:"slug"`
	Title       LangText       `json:"title"`
	Description LangText       `json:"description,omitempty"`
	Targets     []TargetKind   `json:"targets,omitempty"`
	Risk        Risk           `json:"risk"`
	Tags        []Tag          `json:"tags,omitempty"`
	Steps       []WorkflowStep `json:"steps"`
	Author      string         `json:"author,omitempty"`
	Created     string         `json:"created,omitempty"`
	Updated     string         `json:"updated,omitempty"`
}

// WorkflowFile is the full shape of data/workflows/<slug>.json — the
// Workflow fields sit flat at the top level, alongside $schema/schema_version.
type WorkflowFile struct {
	Schema        string `json:"$schema"`
	SchemaVersion int    `json:"schema_version"`
	Workflow
}
