// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import (
	"strconv"

	"github.com/Yescrypt/ToolBook/internal/model"
)

// DetectIDChanged compares a tool file's commands against its version on
// the PR's base branch and flags any command whose text (by NormHash) is
// unchanged but whose id is not — the one thing an id must never do
// (SPEC §15.3 E_ID_CHANGED: "PR'da mavjud buyruq ID'si o'zgargan").
//
// shortcut: matching "the same command" across versions by its normalized
// command text, not a stable key (ids are exactly what might have
// changed). A command edited so its text AND id both change at once
// won't be matched, so it won't be flagged here — that case is just an
// ordinary edit as far as this check can tell. Upgrade if that proves to
// miss real incidents.
func DetectIDChanged(filename string, base, head *model.ToolFile) []Finding {
	if base == nil || head == nil {
		return nil
	}

	baseByHash := map[string]string{} // norm_hash -> id
	for _, cmd := range base.Commands {
		baseByHash[NormHash(cmd.Command)] = cmd.ID
	}

	var findings []Finding
	for i, cmd := range head.Commands {
		baseID, known := baseByHash[NormHash(cmd.Command)]
		if known && baseID != cmd.ID {
			findings = append(findings, newFinding(filename, ptrForCommand(i), EIDChanged,
				"buyruq matni o'zgarmagan, lekin ID %s dan %s ga o'zgargan", baseID, cmd.ID))
		}
	}
	return findings
}

func ptrForCommand(i int) string {
	return "/commands/" + strconv.Itoa(i)
}
