// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "strings"

// NewCodeSpec builds normalized lint code metadata row.
func NewCodeSpec(spec CodeSpec) CodeSpec {
	out := spec
	out.Scope = strings.TrimSpace(out.Scope)
	out.ScopeDescription = strings.TrimSpace(out.ScopeDescription)
	out.Name = strings.TrimSpace(out.Name)
	out.ID = strings.TrimSpace(out.ID)
	out.Message = strings.TrimSpace(out.Message)
	out.Description = strings.TrimSpace(out.Description)
	out.PublicCode = strings.TrimSpace(out.PublicCode)

	if out.Severity == "" {
		out.Severity = SeverityWarning
	}

	return out
}

// ErrorCodeSpec builds code metadata with default error severity.
func ErrorCodeSpec(
	code Code,
	scope string,
	name string,
	message string,
) CodeSpec {
	return NewCodeSpec(CodeSpec{
		Code:     code,
		Scope:    strings.TrimSpace(scope),
		Name:     name,
		Severity: SeverityError,
		Message:  message,
	})
}

// WarningCodeSpec builds code metadata with default warning severity.
func WarningCodeSpec(
	code Code,
	scope string,
	name string,
	message string,
) CodeSpec {
	return NewCodeSpec(CodeSpec{
		Code:     code,
		Scope:    strings.TrimSpace(scope),
		Name:     name,
		Severity: SeverityWarning,
		Message:  message,
	})
}

// InfoCodeSpec builds code metadata with default info severity.
func InfoCodeSpec(
	code Code,
	scope string,
	name string,
	message string,
) CodeSpec {
	return NewCodeSpec(CodeSpec{
		Code:     code,
		Scope:    strings.TrimSpace(scope),
		Name:     name,
		Severity: SeverityInfo,
		Message:  message,
	})
}

// NoticeCodeSpec builds code metadata with default notice severity.
func NoticeCodeSpec(
	code Code,
	scope string,
	name string,
	message string,
) CodeSpec {
	return NewCodeSpec(CodeSpec{
		Code:     code,
		Scope:    strings.TrimSpace(scope),
		Name:     name,
		Severity: SeverityNotice,
		Message:  message,
	})
}

// WithCodeEnabled returns spec copy with default enabled state override.
func WithCodeEnabled(spec CodeSpec, enabled bool) CodeSpec {
	spec.Enabled = boolPtr(enabled)

	return spec
}

// WithCodeOptions returns spec copy with optional options payload.
func WithCodeOptions(spec CodeSpec, options any) CodeSpec {
	spec.Options = options

	return spec
}

// WithCodeSeverity returns spec copy with explicit default severity.
func WithCodeSeverity(spec CodeSpec, severity Severity) CodeSpec {
	spec.Severity = severity

	return spec
}

// boolPtr allocates one bool pointer value.
func boolPtr(value bool) *bool {
	return &value
}
