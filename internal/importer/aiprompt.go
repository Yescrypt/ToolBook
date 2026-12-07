// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	_ "embed"
	"strings"
)

// The two prompt texts are byte-identical to the fenced blocks in
// docs/AI_IMPORT_PROMPT.md (a test keeps them in sync).
//
//go:embed aiprompt_uz.txt
var aiPromptUZ string

//go:embed aiprompt_en.txt
var aiPromptEN string

// AIPrompt returns the ready-to-paste prompt for tool (a slug or a new
// tool's name) listing its existing categories. lang is "uz" or "en".
// ToolBook never sends this anywhere: the user copies it into whatever AI
// they like (SPEC §14.1.6).
func AIPrompt(tool string, categories []string, lang string) string {
	text, toolTok, catTok := aiPromptEN, "<TOOL>", "<CATEGORIES>"
	if lang == "uz" {
		text, catTok = aiPromptUZ, "<KATEGORIYALAR>"
	}
	cats := "-"
	if len(categories) > 0 {
		cats = strings.Join(categories, ", ")
	}
	if tool == "" {
		tool = "<TOOL>"
	}
	r := strings.NewReplacer(toolTok, tool, catTok, cats)
	return r.Replace(text)
}
