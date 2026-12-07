// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package placeholder

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

type vectorFile struct {
	Valid []struct {
		Kind  string `json:"kind"`
		Value string `json:"value"`
	} `json:"valid"`
	Invalid []struct {
		Kind  string `json:"kind"`
		Value string `json:"value"`
	} `json:"invalid"`
}

func loadVectors(t *testing.T) vectorFile {
	t.Helper()
	data, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectorFile
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestValidateVectors(t *testing.T) {
	v := loadVectors(t)
	for _, c := range v.Valid {
		if err := Validate(model.TargetKind(c.Kind), c.Value); err != nil {
			t.Errorf("Validate(%q, %q) = %v, want nil", c.Kind, c.Value, err)
		}
	}
	for _, c := range v.Invalid {
		if err := Validate(model.TargetKind(c.Kind), c.Value); err == nil {
			t.Errorf("Validate(%q, %q) = nil, want error", c.Kind, c.Value)
		}
	}
}

func TestFill(t *testing.T) {
	values := map[Name]string{IP: "10.0.0.1", PORTS: "1-1000"}
	filled, unfilled := Fill("nmap -p {{PORTS}} {{IP}} -A {{USER}}", values)
	if want := "nmap -p 1-1000 10.0.0.1 -A {{USER}}"; filled != want {
		t.Errorf("filled = %q, want %q", filled, want)
	}
	if len(unfilled) != 1 || unfilled[0] != USER {
		t.Errorf("unfilled = %v, want [USER]", unfilled)
	}
}

func TestValuesForSubdomainAlsoFillsDomain(t *testing.T) {
	v := ValuesFor(&Target{Kind: model.TargetSubdomain, Value: "api.example.com"}, Defaults{})
	if v[DOMAIN] != "api.example.com" || v[URL] != "https://api.example.com" {
		t.Errorf("subdomain target should also fill DOMAIN/URL, got %+v", v)
	}
}
