// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

package validate

import "fmt"

// Finding is one validation result: "fayl:JSON-pointer: kod: xabar" (SPEC §15.3).
type Finding struct {
	File     string
	Pointer  string
	Code     Code
	Message  string
	Severity Severity
}

func newFinding(file, pointer string, code Code, format string, args ...any) Finding {
	return Finding{
		File:     file,
		Pointer:  pointer,
		Code:     code,
		Message:  fmt.Sprintf(format, args...),
		Severity: severityOf(code),
	}
}

// String renders the finding as "fayl:pointer: kod: xabar".
func (f Finding) String() string {
	return fmt.Sprintf("%s:%s: %s: %s", f.File, f.Pointer, f.Code, f.Message)
}

// Report collects findings across one or more files.
type Report struct {
	Findings []Finding
}

func (r *Report) add(f Finding) {
	r.Findings = append(r.Findings, f)
}

// HasErrors reports whether any finding has error severity.
func (r *Report) HasErrors() bool {
	for _, f := range r.Findings {
		if f.Severity == SeverityError {
			return true
		}
	}
	return false
}
