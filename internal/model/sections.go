// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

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
	{Slug: "osint", UZ: "OSINT", EN: "OSINT", Order: 2},
	{Slug: "scanning", UZ: "Skanerlash", EN: "Scanning", Order: 3},
	{Slug: "web", UZ: "Web", EN: "Web", Order: 4},
	{Slug: "exploitation", UZ: "Ekspluatatsiya va post-ekspluatatsiya", EN: "Exploitation & Post-exploitation", Order: 5},
	{Slug: "ad", UZ: "Active Directory va Windows", EN: "Active Directory & Windows", Order: 6},
	{Slug: "passwords", UZ: "Parollar va brute-force", EN: "Passwords & brute-force", Order: 7},
	{Slug: "wireless", UZ: "Simsiz tarmoqlar (WiFi, Bluetooth)", EN: "Wireless (WiFi, Bluetooth)", Order: 8},
	{Slug: "network", UZ: "Sniffing, MITM va tunnellar", EN: "Sniffing, MITM & tunnels", Order: 9},
	{Slug: "social", UZ: "Fishing va social engineering", EN: "Phishing & social engineering", Order: 10},
	{Slug: "forensics", UZ: "Forensika va reverse engineering", EN: "Forensics & reverse engineering", Order: 11},
	{Slug: "ai", UZ: "AI vositalar", EN: "AI tools", Order: 12},
	{Slug: "bugbounty", UZ: "Bug Bounty", EN: "Bug Bounty", Order: 13},
	{Slug: "workflows", UZ: "Workflow'lar", EN: "Workflows", Order: 14},
	{Slug: "basic", UZ: "Asosiy toollar", EN: "Basic tools", Order: 15},
	{Slug: "wordlists", UZ: "Wordlist va payloadlar", EN: "Wordlists & payloads", Order: 16},
	{Slug: "linux", UZ: "Linux buyruqlari", EN: "Linux commands", Order: 17},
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
