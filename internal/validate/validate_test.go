// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yescrypt/ToolBook/internal/model"
)

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// baseTool returns a tool file that is valid against every check except
// W_TRANSLATION (it only ever fills in `uz`, on purpose, so individual
// tests can mutate exactly one thing without fighting unrelated noise).
func baseTool() model.ToolFile {
	return model.ToolFile{
		Schema:        "../../schema/tool.v1.json",
		SchemaVersion: 1,
		Tool: model.Tool{
			Slug:        "testtool",
			Name:        "TestTool",
			Section:     "scanning",
			Description: model.LangText{UZ: "Tavsif"},
			OS:          []model.OS{model.OSLinux},
		},
		Categories: []model.Category{
			{Slug: "cat1", Order: 10, Name: model.LangText{UZ: "Kategoriya"}},
		},
		Commands: []model.Command{{
			ID:          "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			Category:    "cat1",
			Title:       model.LangText{UZ: "Sarlavha"},
			Command:     "testtool -x {{IP}}",
			Explanation: model.Explanation{UZ: &model.ExplanationBody{Summary: "Bu nima qiladi"}},
			Risk:        model.RiskPassive,
		}},
	}
}

func marshal(t *testing.T, f model.ToolFile) []byte {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func hasCode(findings []Finding, code Code) bool {
	for _, f := range findings {
		if f.Code == code {
			return true
		}
	}
	return false
}

func TestBaseToolFileHasNoErrors(t *testing.T) {
	_, findings := ValidateToolFile("testtool.json", marshal(t, baseTool()), Options{})
	for _, f := range findings {
		if f.Severity == SeverityError {
			t.Errorf("unexpected error finding on the valid base case: %s", f)
		}
	}
}

func TestESchema_InvalidJSON(t *testing.T) {
	_, findings := ValidateToolFile("testtool.json", []byte("{not json"), Options{})
	if !hasCode(findings, ESchema) {
		t.Errorf("findings = %v, want E_SCHEMA", findings)
	}
}

func TestESchema_EmptyOS(t *testing.T) {
	f := baseTool()
	f.Tool.OS = nil
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ESchema) {
		t.Errorf("findings = %v, want E_SCHEMA", findings)
	}
}

func TestESlugFile(t *testing.T) {
	f := baseTool()
	f.Tool.Slug = "othername"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ESlugFile) {
		t.Errorf("findings = %v, want E_SLUG_FILE", findings)
	}
}

func TestESection(t *testing.T) {
	f := baseTool()
	f.Tool.Section = "bogus"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ESection) {
		t.Errorf("findings = %v, want E_SECTION", findings)
	}
}

func TestECategory_UnknownCommandCategory(t *testing.T) {
	f := baseTool()
	f.Commands[0].Category = "missing"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ECategory) {
		t.Errorf("findings = %v, want E_CATEGORY", findings)
	}
}

func TestECategory_DuplicateSlug(t *testing.T) {
	f := baseTool()
	f.Categories = append(f.Categories, model.Category{Slug: "cat1", Order: 20, Name: model.LangText{UZ: "Boshqa"}})
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ECategory) {
		t.Errorf("findings = %v, want E_CATEGORY", findings)
	}
}

func TestEID_BadULID(t *testing.T) {
	f := baseTool()
	f.Commands[0].ID = "not-a-ulid"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, EID) {
		t.Errorf("findings = %v, want E_ID", findings)
	}
}

func TestEID_GlobalDuplicateAcrossFiles(t *testing.T) {
	a := baseTool()
	b := baseTool()
	b.Tool.Slug = "testtool2"
	b.Commands[0].Command = "a different command {{DOMAIN}}"

	dir := t.TempDir()
	writeFile(t, dir+"/tools/testtool.json", marshal(t, a))
	writeFile(t, dir+"/tools/testtool2.json", marshal(t, b))

	report, err := Dir(dir, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(report.Findings, EID) {
		t.Errorf("findings = %v, want E_ID (duplicate id across files)", report.Findings)
	}
}

func TestEDuplicate_SameNormalizedCommand(t *testing.T) {
	f := baseTool()
	f.Commands = append(f.Commands, model.Command{
		ID: "01ARZ3NDEKTSV4RRFFQ69G5FBV", Category: "cat1", Title: model.LangText{UZ: "Boshqa"},
		Command:     "testtool   -x   {{IP}}", // same normalized text
		Explanation: model.Explanation{UZ: &model.ExplanationBody{Summary: "x"}}, Risk: model.RiskPassive,
	})
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, EDuplicate) {
		t.Errorf("findings = %v, want E_DUPLICATE", findings)
	}
}

func TestWNearDuplicate_FlagOrderPermutation(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "nmap -sV -p 80 {{IP}}"
	f.Commands = append(f.Commands, model.Command{
		ID: "01ARZ3NDEKTSV4RRFFQ69G5FBV", Category: "cat1", Title: model.LangText{UZ: "Boshqa"},
		Command:     "nmap -p 80 -sV {{IP}}", // same tokens, different order
		Explanation: model.Explanation{UZ: &model.ExplanationBody{Summary: "x"}}, Risk: model.RiskPassive,
	})
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, WNearDup) {
		t.Errorf("findings = %v, want W_NEAR_DUPLICATE", findings)
	}
}

func TestEDescription_NoTitleAnyLanguage(t *testing.T) {
	f := baseTool()
	f.Commands[0].Title = model.LangText{}
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, EDescription) {
		t.Errorf("findings = %v, want E_DESCRIPTION", findings)
	}
}

func TestWTranslation_OnlyOneLanguage(t *testing.T) {
	// baseTool's title only ever sets UZ, so the base case already
	// exercises this; assert it explicitly here.
	_, findings := ValidateToolFile("testtool.json", marshal(t, baseTool()), Options{})
	if !hasCode(findings, WTranslation) {
		t.Errorf("findings = %v, want W_TRANSLATION", findings)
	}
}

func TestEPlaceholder_Unknown(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool {{BOGUS}}"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, EPlaceholder) {
		t.Errorf("findings = %v, want E_PLACEHOLDER", findings)
	}
}

func TestERealIP(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool 8.8.8.8"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ERealIP) {
		t.Errorf("findings = %v, want E_REAL_IP", findings)
	}
}

func TestERealIP_AllowedRangeDoesNotFire(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool 10.0.0.1"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, ERealIP) {
		t.Errorf("findings = %v, did not want E_REAL_IP for an allow-listed IP", findings)
	}
}

func TestERealDomain(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool google.com"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, want E_REAL_DOMAIN", findings)
	}
}

func TestERealDomain_ExampleComDoesNotFire(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool example.com"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, did not want E_REAL_DOMAIN for example.com", findings)
	}
}

func TestERealDomain_FileExtensionDoesNotFire(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool -o results.txt main.go repo.git"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, did not want E_REAL_DOMAIN for filenames", findings)
	}
}

func TestERealDomain_DottedConfigKeyDoesNotFire(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "git bundle create repo.bundle --all; git config credential.helper store; git config commit.gpgsign true"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, did not want E_REAL_DOMAIN for dotted config keys", findings)
	}
}

// A real, short ccTLD must still be caught — the commonFileExtensions
// carve-out only lists words that are NOT working TLDs (see its comment).
func TestERealDomain_ShortTLDStillFires(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool evil.co"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, want E_REAL_DOMAIN for a real short TLD", findings)
	}
}

func TestESecret(t *testing.T) {
	f := baseTool()
	f.Commands[0].Explanation.UZ.Notes = "token: AKIAABCDEFGHIJKLMNOP"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ESecret) {
		t.Errorf("findings = %v, want E_SECRET", findings)
	}
}

func TestEForbidden(t *testing.T) {
	patterns, err := LoadForbiddenPatterns(strings.NewReader("rm\\s+-rf\\s+/(\\s|$)\tdangerous\n"))
	if err != nil {
		t.Fatal(err)
	}
	f := baseTool()
	f.Commands[0].Command = "rm -rf /"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{Forbidden: patterns})
	if !hasCode(findings, EForbidden) {
		t.Errorf("findings = %v, want E_FORBIDDEN", findings)
	}
}

func TestEHTML(t *testing.T) {
	f := baseTool()
	f.Commands[0].Explanation.UZ.Notes = "note <script>alert(1)</script>"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, EHTML) {
		t.Errorf("findings = %v, want E_HTML", findings)
	}
}

func TestEHTML_SecretPlaceholderDoesNotFire(t *testing.T) {
	f := baseTool()
	f.Commands[0].Explanation.UZ.Notes = "Authorization: Bearer <TOKEN>"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, EHTML) {
		t.Errorf("findings = %v, did not want E_HTML for the <TOKEN> placeholder", findings)
	}
}

func TestELength(t *testing.T) {
	f := baseTool()
	f.Commands[0].Command = "testtool " + strings.Repeat("a", 4000)
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ELength) {
		t.Errorf("findings = %v, want E_LENGTH", findings)
	}
}

func TestWFileSize(t *testing.T) {
	raw := marshal(t, baseTool())
	raw = append(raw, []byte(strings.Repeat(" ", maxFileSize+1))...)
	_, findings := ValidateToolFile("testtool.json", raw, Options{})
	if !hasCode(findings, WFileSize) {
		t.Errorf("findings = %v, want W_FILE_SIZE", findings)
	}
}

func TestEWorkflowRef_UnknownCommand(t *testing.T) {
	wf := model.WorkflowFile{
		Schema: "../../schema/workflow.v1.json", SchemaVersion: 1,
		Workflow: model.Workflow{
			Slug: "testflow", Title: model.LangText{UZ: "Test"}, Risk: model.RiskPassive,
			Steps: []model.WorkflowStep{{Order: 1, CommandID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"}},
		},
	}
	b, err := json.Marshal(wf)
	if err != nil {
		t.Fatal(err)
	}
	_, findings := ValidateWorkflowFile("testflow.json", b, Options{KnownCommands: map[string]model.Risk{}})
	if !hasCode(findings, EWorkflowRef) {
		t.Errorf("findings = %v, want E_WORKFLOW_REF", findings)
	}
}

func TestWorkflowRiskBelowStepRisk(t *testing.T) {
	wf := model.WorkflowFile{
		Schema: "../../schema/workflow.v1.json", SchemaVersion: 1,
		Workflow: model.Workflow{
			Slug: "testflow", Title: model.LangText{UZ: "Test"}, Risk: model.RiskPassive,
			Steps: []model.WorkflowStep{{Order: 1, CommandID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"}},
		},
	}
	b, err := json.Marshal(wf)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]model.Risk{"01ARZ3NDEKTSV4RRFFQ69G5FAV": model.RiskAttack}
	_, findings := ValidateWorkflowFile("testflow.json", b, Options{KnownCommands: known})
	if !hasCode(findings, ESchema) {
		t.Errorf("findings = %v, want a finding for workflow risk below its step's risk", findings)
	}
}

func TestValidateCommand_SingleCommandAPIPath(t *testing.T) {
	cmd := baseTool().Commands[0]
	cmd.Command = "testtool google.com" // real domain, should fail
	findings := ValidateCommand("/command", cmd, map[string]bool{"cat1": true}, Options{})
	if !hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, want E_REAL_DOMAIN", findings)
	}
}

func TestValidateCommand_ValidSingleCommandHasNoErrors(t *testing.T) {
	cmd := baseTool().Commands[0]
	findings := ValidateCommand("/command", cmd, map[string]bool{"cat1": true}, Options{})
	for _, f := range findings {
		if f.Severity == SeverityError {
			t.Errorf("unexpected error on a valid command: %s", f)
		}
	}
}

func TestValidateToolMeta_UnknownSection(t *testing.T) {
	tool := baseTool().Tool
	tool.Section = "bogus"
	findings := ValidateToolMeta(tool)
	if !hasCode(findings, ESection) {
		t.Errorf("findings = %v, want E_SECTION", findings)
	}
}

func TestValidateCategory_Duplicate(t *testing.T) {
	findings := ValidateCategory(model.Category{Slug: "cat1"}, map[string]bool{"cat1": true})
	if !hasCode(findings, ECategory) {
		t.Errorf("findings = %v, want E_CATEGORY", findings)
	}
}

func TestEIDChanged(t *testing.T) {
	base := baseTool()
	head := baseTool()
	head.Commands[0].ID = "01ARZ3NDEKTSV4RRFFQ69G5FBV" // same command text, different id

	findings := DetectIDChanged("testtool.json", &base, &head)
	if !hasCode(findings, EIDChanged) {
		t.Errorf("findings = %v, want E_ID_CHANGED", findings)
	}
}

func TestEIDChanged_UnrelatedEditDoesNotFire(t *testing.T) {
	base := baseTool()
	head := baseTool()
	head.Commands[0].Command = "testtool -y {{DOMAIN}}" // different command, same id is fine

	findings := DetectIDChanged("testtool.json", &base, &head)
	if hasCode(findings, EIDChanged) {
		t.Errorf("findings = %v, did not want E_ID_CHANGED for an ordinary edit", findings)
	}
}

// A tool's own homepage host is allowed in its own commands, but nowhere else.
func TestERealDomain_OwnHomepageAllowed(t *testing.T) {
	f := baseTool()
	f.Tool.Homepage = "https://Service.IO"
	f.Commands[0].Command = "xdg-open https://service.io"
	_, findings := ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, own homepage host must be allowed", findings)
	}
	f.Commands[0].Command = "xdg-open https://other.io"
	_, findings = ValidateToolFile("testtool.json", marshal(t, f), Options{})
	if !hasCode(findings, ERealDomain) {
		t.Errorf("findings = %v, another host must still be flagged", findings)
	}
}
