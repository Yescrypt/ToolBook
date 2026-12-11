// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

package catalogue

import (
	"regexp"
	"strings"
	"unicode"
)

type Collection struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Slugs []string `json:"slugs"`
}

type Search struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Query   string `json:"query"`
	Section string `json:"section"`
}

type Device struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Inventory Inventory `json:"inventory"`
}

type Project struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Slugs        []string      `json:"slugs"`
	Task         string        `json:"task"`
	OS           string        `json:"os"`
	Availability string        `json:"availability"`
	Requirements []Requirement `json:"requirements"`
}

type Requirement struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Evidence    string `json:"evidence"`
}

var ASVSRequirementID = regexp.MustCompile(`^V[1-9][0-9]?\.[1-9][0-9]?\.[1-9][0-9]?$`)

type Preferences struct {
	Projects    []Project         `json:"projects"`
	Collections []Collection      `json:"collections"`
	Searches    []Search          `json:"searches"`
	Watch       []string          `json:"watch"`
	Versions    map[string]string `json:"versions"`
	Devices     []Device          `json:"devices"`
}

var identifier = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,127}$`)
var toolSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]{0,127}$`)

func validText(value string, max int) bool {
	return strings.TrimSpace(value) != "" && len(value) <= max &&
		strings.IndexFunc(value, unicode.IsControl) == -1
}

func (p Preferences) Valid() bool {
	if len(p.Collections) > 50 || len(p.Searches) > 50 || len(p.Watch) > 500 ||
		len(p.Versions) > 500 || len(p.Devices) > 8 || len(p.Projects) > 50 {
		return false
	}
	ids := make(map[string]bool)
	for _, c := range p.Collections {
		if !identifier.MatchString(c.ID) || ids[c.ID] || !validText(c.Name, 200) || !uniqueSlugs(c.Slugs, 500) {
			return false
		}
		ids[c.ID] = true
	}
	for _, s := range p.Searches {
		if !identifier.MatchString(s.ID) || ids[s.ID] || !validText(s.Name, 200) ||
			len(s.Query) > 400 || strings.IndexFunc(s.Query, unicode.IsControl) >= 0 ||
			(s.Section != "" && !toolSlug.MatchString(s.Section)) || (s.Query == "" && s.Section == "") {
			return false
		}
		ids[s.ID] = true
	}
	for slug, version := range p.Versions {
		if !toolSlug.MatchString(slug) || !validText(version, 100) {
			return false
		}
	}
	for _, d := range p.Devices {
		if !identifier.MatchString(d.ID) || ids[d.ID] || !validText(d.Name, 200) || !d.Inventory.valid() {
			return false
		}
		ids[d.ID] = true
	}
	for _, project := range p.Projects {
		if ids[project.ID] || !project.valid() {
			return false
		}
		ids[project.ID] = true
	}
	return uniqueSlugs(p.Watch, 500)
}

func uniqueSlugs(slugs []string, max int) bool {
	if len(slugs) > max {
		return false
	}
	seen := make(map[string]bool, len(slugs))
	for _, slug := range slugs {
		if !toolSlug.MatchString(slug) || seen[slug] {
			return false
		}
		seen[slug] = true
	}
	return true
}

func (i Inventory) valid() bool {
	if !identifier.MatchString(i.OS) || !identifier.MatchString(i.Arch) ||
		i.ScannedAt.IsZero() || i.Tools == nil || len(i.Tools) > 2000 {
		return false
	}
	for slug, detection := range i.Tools {
		if !toolSlug.MatchString(slug) ||
			(detection.Binary != "" && !executableName.MatchString(detection.Binary)) ||
			(detection.Version != "" && !validText(detection.Version, 128)) {
			return false
		}
		switch detection.Status {
		case "found":
			if detection.Binary == "" {
				return false
			}
		case "package":
			if detection.Version == "" || detection.Binary != "" {
				return false
			}
		case "missing", "unsupported", "unavailable":
			if detection.Binary != "" || detection.Version != "" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (p Project) valid() bool {
	if !identifier.MatchString(p.ID) || !validText(p.Name, 200) || !uniqueSlugs(p.Slugs, 500) || len(p.Requirements) > 400 {
		return false
	}
	switch p.Task {
	case "", "files", "dependencies", "code", "images", "logs", "backups":
	default:
		return false
	}
	switch p.OS {
	case "", "linux", "macos", "windows":
	default:
		return false
	}
	switch p.Availability {
	case "", "installed", "missing", "unknown":
	default:
		return false
	}
	seen := make(map[string]bool)
	for _, req := range p.Requirements {
		if !ASVSRequirementID.MatchString(req.ID) || seen[req.ID] || !validText(req.Description, 4000) || len(req.Evidence) > 2000 {
			return false
		}
		switch req.Status {
		case "pending", "pass", "fail", "na":
		default:
			return false
		}
		seen[req.ID] = true
	}
	return true
}
