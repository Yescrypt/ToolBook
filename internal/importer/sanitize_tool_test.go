// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package importer

import (
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func TestSanitizeToolFixesWhatTheSchemaRejects(t *testing.T) {
	f := SanitizeTool(model.ToolFile{Tool: model.Tool{
		Homepage: "http://example.com/a", Repo: "https://github.com/x/y",
		Install: []model.Install{{Method: "apt", Command: "sudo apt install x"}, {Method: "apt", Command: "  "}},
	}})
	if f.Tool.Homepage != "https://example.com/a" || f.Tool.Repo != "https://github.com/x/y" {
		t.Errorf("links = %q %q", f.Tool.Homepage, f.Tool.Repo)
	}
	if len(f.Tool.Install) != 1 {
		t.Errorf("install = %+v, want the empty row dropped", f.Tool.Install)
	}
}
