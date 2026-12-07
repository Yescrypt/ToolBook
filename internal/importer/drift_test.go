// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
	"github.com/Yescrypt/ToolBook/internal/placeholder"
	"github.com/Yescrypt/ToolBook/schema"
)

// The sections and placeholders are listed in several places (Go model, schema,
// AI prompts, docs). They once drifted apart and produced confusing import
// errors, so this keeps them in step.
func TestListsStayInSync(t *testing.T) {
	// placeholders: validator set == runtime set
	for tok := range model.AllowedPlaceholders {
		name := placeholder.Name(strings.Trim(tok, "{}"))
		if !placeholder.All[name] {
			t.Errorf("%s is allowed by the validator but unknown to the placeholder package", tok)
		}
	}
	if len(model.AllowedPlaceholders) != len(placeholder.All) {
		t.Errorf("placeholder sets differ: %d vs %d", len(model.AllowedPlaceholders), len(placeholder.All))
	}

	raw, err := schema.FS.ReadFile("tool.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Defs map[string]json.RawMessage `json:"$defs"`
	}
	_ = json.Unmarshal(raw, &doc)
	schemaText := string(raw)

	prompts := map[string]string{}
	for _, f := range []string{"aiprompt_en.txt", "aiprompt_uz.txt", "../../docs/AI_IMPORT_PROMPT.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		prompts[f] = string(b)
	}
	for _, s := range model.Sections {
		if !strings.Contains(schemaText, `"`+s.Slug+`"`) {
			t.Errorf("section %q missing from schema/tool.v1.json", s.Slug)
		}
		for f, text := range prompts {
			if !strings.Contains(text, s.Slug) {
				t.Errorf("section %q missing from %s", s.Slug, f)
			}
		}
	}
	for tok := range model.AllowedPlaceholders {
		for f, text := range prompts {
			if !strings.Contains(text, tok) {
				t.Errorf("placeholder %s missing from %s", tok, f)
			}
		}
	}
}
