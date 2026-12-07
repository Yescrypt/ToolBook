// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"os"
	"strings"
	"testing"
)

func TestAIPromptMatchesDocs(t *testing.T) {
	doc, err := os.ReadFile("../../docs/AI_IMPORT_PROMPT.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]string{"uz": aiPromptUZ, "en": aiPromptEN} {
		if !strings.Contains(string(doc), strings.TrimSuffix(p, "\n")) {
			t.Errorf("%s prompt differs from docs/AI_IMPORT_PROMPT.md", name)
		}
	}
}

func TestAIPromptFillsToolAndCategories(t *testing.T) {
	p := AIPrompt("wireshark", []string{"ip-filters", "dns"}, "en")
	if !strings.Contains(p, "Tool: wireshark") || !strings.Contains(p, "ip-filters, dns") {
		t.Fatalf("prompt not filled:\n%s", p[:300])
	}
	if strings.Contains(p, "<TOOL>") && !strings.Contains(p, `"tool": "wireshark"`) {
		t.Fatal("tool placeholder left in the format block")
	}
	if !strings.Contains(AIPrompt("", nil, "uz"), "Mavjud kategoriyalar: -") {
		t.Fatal("empty categories not rendered as -")
	}
}
