// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

// Package model holds the Go types for ToolBook's data model (SPEC §6):
// tools, categories, commands and workflows, plus the fixed enums they use.
package model

// Section is one of the fixed top-level groupings a tool belongs to
// (SPEC §6.1). The list is closed — adding one requires a SPEC change.
type Section struct {
	Slug  string
	UZ    string
	EN    string
	Order int
}

// Sections is the exhaustive, ordered list of sections.
var Sections = []Section{
	{Slug: "recon", UZ: "Razvedka (Recon)", EN: "Recon", Order: 1},
	{Slug: "scanning", UZ: "Skanerlash", EN: "Scanning", Order: 2},
	{Slug: "web", UZ: "Web", EN: "Web", Order: 3},
	{Slug: "exploitation", UZ: "Ekspluatatsiya va post-ekspluatatsiya", EN: "Exploitation & Post-exploitation", Order: 4},
	{Slug: "bugbounty", UZ: "Bug Bounty", EN: "Bug Bounty", Order: 5},
	{Slug: "workflows", UZ: "Workflow'lar", EN: "Workflows", Order: 6},
	{Slug: "basic", UZ: "Asosiy toollar", EN: "Basic tools", Order: 7},
	{Slug: "wordlists", UZ: "Wordlist va payloadlar", EN: "Wordlists & payloads", Order: 8},
}

// ValidSection reports whether slug is one of the fixed Sections.
func ValidSection(slug string) bool {
	for _, s := range Sections {
		if s.Slug == slug {
			return true
		}
	}
	return false
}
