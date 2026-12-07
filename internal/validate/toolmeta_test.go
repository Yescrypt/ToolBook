// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestToolMetaMirrorsSchemaRules(t *testing.T) {
	ok := model.Tool{Slug: "x", Section: "web", Homepage: "https://example.com", Install: []model.Install{{Method: "apt", Command: "sudo apt install x"}}}
	if hasErrors(ValidateToolMeta(ok)) {
		t.Fatalf("valid tool rejected: %+v", ValidateToolMeta(ok))
	}
	for name, bad := range map[string]model.Tool{
		"http homepage": {Slug: "x", Section: "web", Homepage: "http://example.com"},
		"http repo":     {Slug: "x", Section: "web", Repo: "http://example.com/r"},
		"empty command": {Slug: "x", Section: "web", Install: []model.Install{{Method: "apt", Command: " "}}},
		"empty method":  {Slug: "x", Section: "web", Install: []model.Install{{Method: "", Command: "x"}}},
	} {
		if !hasErrors(ValidateToolMeta(bad)) {
			t.Errorf("%s: accepted", name)
		}
	}
}

func hasErrors(fs []Finding) bool {
	for _, f := range fs {
		if f.Severity == SeverityError {
			return true
		}
	}
	return false
}
