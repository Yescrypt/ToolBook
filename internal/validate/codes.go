// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Package validate implements every data-file check in SPEC §15.3, shared
// by the CLI (`toolbook validate`), the API write path, and CI.
package validate

// Severity ranks a Finding (SPEC §15.3).
type Severity string

const (
	SeverityError Severity = "error"
	SeverityWarn  Severity = "warning"
	SeverityInfo  Severity = "info"
)

// Code is one of the fixed check codes from SPEC §15.3.
type Code string

const (
	ESchema      Code = "E_SCHEMA"
	ESlugFile    Code = "E_SLUG_FILE"
	ESection     Code = "E_SECTION"
	ECategory    Code = "E_CATEGORY"
	EID          Code = "E_ID"
	EIDChanged   Code = "E_ID_CHANGED"
	EDuplicate   Code = "E_DUPLICATE"
	WNearDup     Code = "W_NEAR_DUPLICATE"
	EDescription Code = "E_DESCRIPTION"
	WTranslation Code = "W_TRANSLATION"
	EPlaceholder Code = "E_PLACEHOLDER"
	ERealIP      Code = "E_REAL_IP"
	ERealDomain  Code = "E_REAL_DOMAIN"
	ESecret      Code = "E_SECRET"
	EForbidden   Code = "E_FORBIDDEN"
	EHTML        Code = "E_HTML"
	ELength      Code = "E_LENGTH"
	WFileSize    Code = "W_FILE_SIZE"
	EWorkflowRef Code = "E_WORKFLOW_REF"
)

// severityOf returns the fixed severity for a code (SPEC §15.3 table).
func severityOf(c Code) Severity {
	switch c {
	case WNearDup, WTranslation, WFileSize:
		if c == WTranslation {
			return SeverityInfo
		}
		return SeverityWarn
	default:
		return SeverityError
	}
}
