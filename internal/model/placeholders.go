// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package model

import "regexp"

// PlaceholderPattern matches any `{{NAME}}` token in a command string,
// regardless of whether NAME is one of the known placeholders below
// (SPEC §7.1).
var PlaceholderPattern = regexp.MustCompile(`\{\{[A-Z_]+\}\}`)

// AllowedPlaceholders is the closed set of placeholder names a command may
// use. Adding one requires a SPEC change.
var AllowedPlaceholders = map[string]bool{
	"{{IP}}":        true,
	"{{CIDR}}":      true,
	"{{DOMAIN}}":    true,
	"{{SUBDOMAIN}}": true,
	"{{URL}}":       true,
	"{{FILE}}":      true,
	"{{PORT}}":      true,
	"{{PORTS}}":     true,
	"{{WORDLIST}}":  true,
	"{{OUTPUT}}":    true,
	"{{LHOST}}":     true,
	"{{LPORT}}":     true,
	"{{USER}}":      true,
	"{{USERLIST}}":  true,
	"{{PASSLIST}}":  true,
	"{{THREADS}}":   true,
	"{{MAC}}":       true,
	"{{IFACE}}":     true,
	"{{HOST}}":      true,
	"{{EMAIL}}":     true,
	"{{HASH}}":      true,
	"{{PASSWORD}}":  true,
	"{{TAG}}":       true,
}
