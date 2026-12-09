// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"net/netip"
	"regexp"
	"strings"
)

// allowedIPPrefixes is the SPEC §15.3 "IP qoidasi" allow-list.
var allowedIPPrefixes = mustParsePrefixes(
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "0.0.0.0/32",
	"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24",
	"::1/128", "fe80::/10", "2001:db8::/32",
)

func mustParsePrefixes(cidrs ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, c := range cidrs {
		p, err := netip.ParsePrefix(c)
		if err != nil {
			panic("validate: bad allow-list CIDR " + c + ": " + err.Error())
		}
		out = append(out, p)
	}
	return out
}

// ipv4Candidate matches full 4-octet, word-bounded values only, so version
// numbers like "1.2.3" are never mistaken for an IP (SPEC §15.3).
var ipv4Candidate = regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`)

// ipv6Candidate matches hex-and-colon runs with at least two colons; actual
// validity is confirmed by netip.ParseAddr afterward.
var ipv6Candidate = regexp.MustCompile(`\b[0-9a-fA-F]{0,4}(?::[0-9a-fA-F]{0,4}){2,7}\b`)

// IsAllowedIP reports whether addr is inside the SPEC §15.3 allow-list.
func IsAllowedIP(addr netip.Addr) bool {
	for _, p := range allowedIPPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// inLongerNumberChain reports whether text[start:end] is a piece of a longer
// dotted-number sequence (more than four numeric labels, e.g. an SNMP OID).
func inLongerNumberChain(text string, start, end int) bool {
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	if end+1 < len(text) && text[end] == '.' && isDigit(text[end+1]) {
		return true
	}
	return start >= 2 && text[start-1] == '.' && isDigit(text[start-2])
}

// FindDisallowedIPs returns every IP literal in text that is not in the
// SPEC §15.3 allow-list (E_REAL_IP candidates).
func FindDisallowedIPs(text string) []string {
	var found []string
	seen := map[string]bool{}
	for _, loc := range ipv4Candidate.FindAllStringIndex(text, -1) {
		m := text[loc[0]:loc[1]]
		if inLongerNumberChain(text, loc[0], loc[1]) {
			continue // part of an SNMP OID such as .1.3.6.1.2.1.1.5.0, not an address
		}
		addr, err := netip.ParseAddr(m)
		if err != nil || IsAllowedIP(addr) || seen[m] {
			continue
		}
		seen[m] = true
		found = append(found, m)
	}
	for _, m := range ipv6Candidate.FindAllString(text, -1) {
		addr, err := netip.ParseAddr(m)
		if err != nil || IsAllowedIP(addr) || seen[m] {
			continue
		}
		seen[m] = true
		found = append(found, m)
	}
	return found
}

// domainCandidate matches dotted hostnames with a letters-only final label.
var domainCandidate = regexp.MustCompile(`\b(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,24}\b`)

var allowedDomainSuffixes = []string{
	"example.com", "example.org", "example.net", "test", "local",
}

// commonFileExtensions are letters-only final labels that would otherwise
// match domainCandidate (e.g. "results.txt", "main.go", "repo.git",
// "commit.gpgsign") — filenames and dotted config-key names in
// command-line text, not domains, so they are never treated as
// E_REAL_DOMAIN candidates. None of these are real TLDs — a genuine
// (even short) TLD like "co"/"io"/"tv" must never be added here, or a
// real malicious domain ending in it would slip past the check.
var commonFileExtensions = map[string]bool{}

func init() {
	for _, ext := range []string{
		"txt", "log", "json", "xml", "csv", "md", "git", "go", "py", "js", "ts", "jsx", "tsx",
		"sh", "bash", "zsh", "conf", "cfg", "ini", "yml", "yaml", "toml", "env", "lock", "sample",
		"pem", "key", "crt", "pub", "db", "sql", "bak", "zip", "tar", "gz", "tgz", "rar", "7z",
		"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx",
		"png", "jpg", "jpeg", "gif", "svg", "ico", "mp3", "mp4", "avi", "mov",
		"exe", "dll", "so", "dylib", "bin", "out", "o", "obj", "class", "jar", "war",
		"rb", "php", "c", "cpp", "h", "hpp", "rs", "java", "kt", "swift", "pl", "lua", "vim",
		"html", "htm", "css", "scss", "less",
		"bundle", "helper", "gpgsign", "ago", "unstage", "state",
		// capture, profile, wordlist and tool-specific data files (none of these are TLDs)
		"cap", "pcap", "pcapng", "prof", "pprof", "raw", "jsonl", "ndjson", "side", "wl", "sig",
		"apk", "aab", "dex", "odex", "smali", "arsc", "keystore", "jks", "ipa", "plist", "p12", "pfx", "der", "csr", "cer", "elf", "img", "iso", "ko", "py3", "yar", "yara", "yarc",
		"lst", "dic", "rule", "rules", "deb", "rpm", "xz", "bz2", "zst", "patch", "diff", "hccapx", "hccap", "pot", "potfile", "hash", "dat", "tmp", "har", "ovpn",
	} {
		commonFileExtensions[ext] = true
	}
}

// IsAllowedDomain reports whether domain is example.*, *.test, *.local,
// localhost, or exactly in extra (ci/allowed-domains.txt entries plus the
// tool's own homepage/repo host) (SPEC §15.3).
func IsAllowedDomain(domain string, extra map[string]bool) bool {
	d := strings.ToLower(strings.TrimSuffix(domain, "."))
	if d == "localhost" {
		return true
	}
	for _, suffix := range allowedDomainSuffixes {
		if d == suffix || strings.HasSuffix(d, "."+suffix) {
			return true
		}
	}
	return extra[d]
}

// FindDisallowedDomains returns every domain-like token in text that is
// not covered by IsAllowedDomain (E_REAL_DOMAIN candidates).
func FindDisallowedDomains(text string, extra map[string]bool) []string {
	var found []string
	seen := map[string]bool{}
	for _, loc := range domainCandidate.FindAllStringIndex(text, -1) {
		m := text[loc[0]:loc[1]]
		// a name right after a single "/" is a path segment (/usr/share/x/list.wl), not a host;
		// "https://host" and "//host" have two slashes and stay checked
		if loc[0] >= 1 && text[loc[0]-1] == '/' && (loc[0] < 2 || text[loc[0]-2] != '/') {
			continue
		}
		lower := strings.ToLower(m)
		_, finalLabel, _ := strings.Cut(lower, ".")
		if idx := strings.LastIndexByte(lower, '.'); idx >= 0 {
			finalLabel = lower[idx+1:]
		}
		if seen[lower] || IsAllowedDomain(lower, extra) || commonFileExtensions[finalLabel] {
			continue
		}
		// A bare numeric match like "123.456" was already handled as an IP
		// candidate elsewhere; domainCandidate's final label is
		// letters-only so purely numeric "hosts" cannot reach here.
		seen[lower] = true
		found = append(found, m)
	}
	return found
}

// secretPatterns are the named, high-confidence secret signatures from
// SPEC §15.3. The generic "high-entropy 32+ char string" heuristic is a
// fuzzy warning-only check the spec itself treats as secondary to these —
// not implemented here; gitleaks (SPEC §12.7, wired up in P8's CI) is the
// backstop for that class.
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{36,}`),
	regexp.MustCompile(`github_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]+`),
	regexp.MustCompile(`AIza[0-9A-Za-z_-]{35}`),
	regexp.MustCompile(`eyJ[\w-]+\.[\w-]+\.[\w-]+`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`Bearer [A-Za-z0-9._-]{20,}`),
}

// FindSecrets returns every substring of text that matches a known secret
// pattern (E_SECRET).
func FindSecrets(text string) []string {
	var found []string
	for _, re := range secretPatterns {
		found = append(found, re.FindAllString(text, -1)...)
	}
	return found
}

// htmlTagPattern flags any HTML tag or a javascript: URI (E_HTML).
var htmlTagPattern = regexp.MustCompile(`(?i)<\s*/?\s*[a-z!][^>]*>|javascript:`)

// secretPlaceholder is the SPEC §15.3 "<TOKEN>" redaction convention
// (all caps, no attributes) — not an HTML tag.
var secretPlaceholder = regexp.MustCompile(`^<[A-Z][A-Z0-9_]*>$`)

// ContainsHTML reports whether text contains an HTML tag or javascript:
// scheme (E_HTML), ignoring the SPEC §15.3 <TOKEN>-style placeholder.
func ContainsHTML(text string) bool {
	for _, m := range htmlTagPattern.FindAllString(text, -1) {
		if !secretPlaceholder.MatchString(m) {
			return true
		}
	}
	return false
}
