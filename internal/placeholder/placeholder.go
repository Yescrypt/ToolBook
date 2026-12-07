// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package placeholder implements SPEC §7: the fixed `{{NAME}}` placeholder
// list, target-value validation (including shell-injection rejection), and
// client-independent substitution. web/src/lib/placeholders.ts mirrors this
// package's rules exactly; internal/placeholder/testdata/vectors.json is the
// single source of truth both sides' tests read.
package placeholder

import (
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/idna"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// Name is one of the fixed placeholder tokens (SPEC §7.1). Any other
// `{{...}}` token is a data-validation error, caught before it reaches here.
type Name string

const (
	IP        Name = "IP"
	CIDR      Name = "CIDR"
	DOMAIN    Name = "DOMAIN"
	SUBDOMAIN Name = "SUBDOMAIN"
	URL       Name = "URL"
	FILE      Name = "FILE"
	PORT      Name = "PORT"
	PORTS     Name = "PORTS"
	WORDLIST  Name = "WORDLIST"
	OUTPUT    Name = "OUTPUT"
	LHOST     Name = "LHOST"
	LPORT     Name = "LPORT"
	USER      Name = "USER"
	USERLIST  Name = "USERLIST"
	PASSLIST  Name = "PASSLIST"
	THREADS   Name = "THREADS"
	MAC       Name = "MAC"
	IFACE     Name = "IFACE"
	HOST      Name = "HOST"
	EMAIL     Name = "EMAIL"
	HASH      Name = "HASH"
	PASSWORD  Name = "PASSWORD"
	TAG       Name = "TAG"
)

// All is the fixed set of recognized placeholder names (SPEC §7.1).
var All = map[Name]bool{
	IP: true, CIDR: true, DOMAIN: true, SUBDOMAIN: true, URL: true, FILE: true,
	PORT: true, PORTS: true, WORDLIST: true, OUTPUT: true, LHOST: true, LPORT: true,
	USER: true, USERLIST: true, PASSLIST: true, THREADS: true,
	MAC: true, IFACE: true, HOST: true, EMAIL: true, HASH: true, PASSWORD: true, TAG: true,
}

var token = regexp.MustCompile(`\{\{([A-Z_]+)\}\}`)

// Defaults holds the user-configurable placeholder defaults (SPEC §7.1's
// "Manba: sozlamalar" column), persisted under the `settings` table.
type Defaults struct {
	Port, Ports, Wordlist, Output, LHost, LPort, User, UserList, PassList, Threads string
}

// DefaultSettings returns the built-in defaults (SPEC §7.1); LHOST/LPORT/USER/
// USERLIST/PASSLIST have no sane built-in default and stay empty until set.
func DefaultSettings() Defaults {
	return Defaults{
		Port:     "80",
		Ports:    "1-1000",
		Wordlist: "/usr/share/seclists/Discovery/Web-Content/common.txt",
		Output:   "out",
		Threads:  "50",
	}
}

// Target is the minimal shape Fill/ValuesFor need from a stored target row.
type Target struct {
	Kind  model.TargetKind
	Value string
}

// ValuesFor builds the substitution map for the active target plus settings
// defaults (SPEC §7.1, §7.3). target may be nil (no active target).
func ValuesFor(target *Target, d Defaults) map[Name]string {
	v := map[Name]string{
		PORT: d.Port, PORTS: d.Ports, WORDLIST: d.Wordlist, OUTPUT: d.Output,
		LHOST: d.LHost, LPORT: d.LPort, USER: d.User, USERLIST: d.UserList,
		PASSLIST: d.PassList, THREADS: d.Threads,
	}
	if target == nil || target.Value == "" {
		return v
	}
	switch target.Kind {
	case model.TargetIP:
		v[IP] = target.Value
	case model.TargetCIDR:
		v[CIDR] = target.Value
	case model.TargetDomain:
		v[DOMAIN] = target.Value
		v[URL] = "https://" + target.Value
	case model.TargetSubdomain:
		// §7.3: a subdomain target also fills {{DOMAIN}}; the reverse does not hold.
		v[SUBDOMAIN] = target.Value
		v[DOMAIN] = target.Value
		v[URL] = "https://" + target.Value
	case model.TargetURL:
		v[URL] = target.Value
	case model.TargetFile:
		v[FILE] = target.Value
	}
	return v
}

// Fill substitutes every recognized `{{NAME}}` token in command using values,
// and reports the distinct unfilled placeholder names in first-seen order
// (SPEC §7.3 highlight, §9.4 "unfilled placeholder" copy warning).
func Fill(command string, values map[Name]string) (filled string, unfilled []Name) {
	seen := map[Name]bool{}
	filled = token.ReplaceAllStringFunc(command, func(m string) string {
		name := Name(m[2 : len(m)-2])
		if v, ok := values[name]; ok && v != "" {
			return v
		}
		if !seen[name] {
			unfilled = append(unfilled, name)
			seen[name] = true
		}
		return m
	})
	return filled, unfilled
}

// baseForbiddenChars is the shared shell-injection character set (SPEC §7.2
// MUST) rejected in every target value. settingsForbiddenChars is the same
// set minus backslash, which settings placeholders allow for Windows paths.
const (
	baseForbiddenChars     = " ;|&$`()<>\\'\"*?!{}[]#"
	settingsForbiddenChars = " ;|&$`()<>'\"*?!{}[]#"
)

// urlForbiddenRe additionally guards URL target values (SPEC §7.2).
var urlForbiddenRe = regexp.MustCompile(`[\s"'` + "`" + `<>]`)

// domainRe implements SPEC §7.2's domain regex; the `(?=.{1,253}$)` length
// lookahead (unsupported by RE2) is checked separately in validDomain.
var domainRe = regexp.MustCompile(`^([a-z0-9](-?[a-z0-9])*\.)+[a-z]{2,63}$`)

func hasControlChar(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func validIP(s string) bool {
	if strings.Contains(s, "%") { // zone suffix forbidden (SPEC §7.2)
		return false
	}
	_, err := netip.ParseAddr(s)
	return err == nil
}

func validCIDR(s string) bool {
	_, err := netip.ParsePrefix(s)
	return err == nil
}

// toASCIIDomain lowercases and converts an IDN label to punycode (SPEC §7.2).
func toASCIIDomain(s string) (string, error) {
	return idna.ToASCII(strings.ToLower(strings.TrimSpace(s)))
}

func validDomain(ascii string) bool {
	return len(ascii) >= 1 && len(ascii) <= 253 && domainRe.MatchString(ascii)
}

func validSubdomain(ascii string) bool {
	return validDomain(ascii) && strings.Count(ascii, ".") >= 2
}

func validURL(s string) bool {
	if urlForbiddenRe.MatchString(s) {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.User == nil
}

// Validate checks a target value against SPEC §7.2's per-kind format rules
// and the shared shell-injection character set. It never executes or shells
// out to anything — it only inspects the string.
func Validate(kind model.TargetKind, value string) error {
	if value == "" {
		return fmt.Errorf("placeholder: empty value")
	}
	if hasControlChar(value) {
		return fmt.Errorf("placeholder: value contains a control character")
	}
	// url has its own, narrower forbidden set (SPEC §7.2) since `?`, `=`,
	// `/`, `:` are legitimate in a URL but sit in the generic shell-injection
	// list below; every other kind uses the shared MUST list.
	if kind == model.TargetURL {
		if !validURL(value) {
			return fmt.Errorf("placeholder: invalid url")
		}
		return nil
	}
	if strings.ContainsAny(value, baseForbiddenChars) {
		return fmt.Errorf("placeholder: value contains a forbidden character")
	}
	switch kind {
	case model.TargetIP:
		if !validIP(value) {
			return fmt.Errorf("placeholder: invalid ip")
		}
	case model.TargetCIDR:
		if !validCIDR(value) {
			return fmt.Errorf("placeholder: invalid cidr")
		}
	case model.TargetDomain:
		ascii, err := toASCIIDomain(value)
		if err != nil || !validDomain(ascii) {
			return fmt.Errorf("placeholder: invalid domain")
		}
	case model.TargetSubdomain:
		ascii, err := toASCIIDomain(value)
		if err != nil || !validSubdomain(ascii) {
			return fmt.Errorf("placeholder: invalid subdomain")
		}
	default:
		return fmt.Errorf("placeholder: unsupported target kind %q", kind)
	}
	return nil
}

// ValidateSetting checks a settings placeholder value (PORT, WORDLIST, …)
// against the looser settings character rule (SPEC §7.2).
func ValidateSetting(value string) error {
	if hasControlChar(value) || strings.ContainsAny(value, settingsForbiddenChars) {
		return fmt.Errorf("placeholder: value contains a forbidden character")
	}
	return nil
}

const (
	maxDomainsFileBytes = 5 * 1024 * 1024
	maxDomainsFileLines = 50_000
)

// NormalizeForFile lowercases and trims a domains.txt line the way a target
// value of the detected kind would be normalized before storage.
func NormalizeForFile(line string) string {
	return strings.ToLower(strings.TrimSpace(line))
}

// ParseDomainsFile validates a `domains.txt` upload (SPEC §7.2, §12.5):
// ≤5MB, ≤50 000 lines, each line a valid ip/domain/subdomain; invalid lines
// are dropped and counted rather than rejecting the whole file.
func ParseDomainsFile(r io.Reader) (accepted []string, rejected int, err error) {
	data, err := io.ReadAll(io.LimitReader(r, maxDomainsFileBytes+1))
	if err != nil {
		return nil, 0, err
	}
	if len(data) > maxDomainsFileBytes {
		return nil, 0, fmt.Errorf("placeholder: file exceeds %d bytes", maxDomainsFileBytes)
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > maxDomainsFileLines {
		return nil, 0, fmt.Errorf("placeholder: file exceeds %d lines", maxDomainsFileLines)
	}
	for _, raw := range lines {
		line := NormalizeForFile(raw)
		if line == "" {
			continue
		}
		switch {
		case Validate(model.TargetIP, line) == nil,
			Validate(model.TargetDomain, line) == nil,
			Validate(model.TargetSubdomain, line) == nil:
			accepted = append(accepted, line)
		default:
			rejected++
		}
	}
	return accepted, rejected, nil
}
