// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// riskLevel maps a Risk to the integer ordering used by the DB schema
// (SPEC §6.6: 0 passive, 1 noisy, 2 attack) so workflow risk can be
// compared against its steps'.
func riskLevel(r model.Risk) int {
	switch r {
	case model.RiskPassive:
		return 0
	case model.RiskNoisy:
		return 1
	case model.RiskAttack:
		return 2
	default:
		return -1
	}
}

// ValidateWorkflowFile validates one data/workflows/<slug>.json file:
// JSON Schema (E_SCHEMA) plus every per-file business rule, including
// E_WORKFLOW_REF against opts.KnownCommands (built from all tool files —
// see Dir).
func ValidateWorkflowFile(filename string, raw []byte, opts Options) (*model.WorkflowFile, []Finding) {
	var findings []Finding

	if len(raw) > maxFileSize {
		findings = append(findings, newFinding(filename, "/", WFileSize,
			"fayl %d bayt, 20 MB limitidan katta", len(raw)))
	}

	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		findings = append(findings, newFinding(filename, "/", ESchema, "JSON parse qilinmadi: %s", err))
		return nil, findings
	}
	findings = append(findings, validateSchema(workflowSchema, generic, filename)...)

	var wf model.WorkflowFile
	if err := json.Unmarshal(raw, &wf); err != nil {
		findings = append(findings, newFinding(filename, "/", ESchema, "struktura mos emas: %s", err))
		return nil, findings
	}

	expectedSlug := strings.TrimSuffix(filename, ".json")
	if wf.Slug != "" && wf.Slug != expectedSlug {
		findings = append(findings, newFinding(filename, "/slug", ESlugFile,
			"slug (%q) fayl nomiga (%q) teng emas", wf.Slug, expectedSlug))
	}

	if wf.Title.IsEmpty() {
		findings = append(findings, newFinding(filename, "/title", EDescription, "sarlavha hech qaysi tilda yo'q"))
	} else if wf.Title.UZ == "" || wf.Title.EN == "" {
		findings = append(findings, newFinding(filename, "/title", WTranslation, "sarlavha faqat bitta tilda bor"))
	}

	// A step's command_id/inline exclusivity is already enforced by the
	// JSON Schema's oneOf (SPEC §6.4); only the cross-file reference check
	// needs Go code.
	maxStepRisk := -1
	for i, step := range wf.Steps {
		if step.CommandID == "" {
			continue
		}
		ptr := fmt.Sprintf("/steps/%d/command_id", i)
		risk, known := opts.KnownCommands[step.CommandID]
		if !known {
			findings = append(findings, newFinding(filename, ptr, EWorkflowRef, "buyruq %q topilmadi", step.CommandID))
			continue
		}
		if lvl := riskLevel(risk); lvl > maxStepRisk {
			maxStepRisk = lvl
		}
	}

	if wf.Risk != "" && maxStepRisk >= 0 && riskLevel(wf.Risk) < maxStepRisk {
		findings = append(findings, newFinding(filename, "/risk", ESchema,
			"workflow riski (%s) qadamlardagi eng yuqori riskdan past bo'lishi mumkin emas", wf.Risk))
	}

	return &wf, findings
}
