// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import "github.com/woozymasta/lintkit/lint"

// isSupportedSeverity reports whether severity value is supported.
func isSupportedSeverity(severity lint.Severity) bool {
	return lint.IsSupportedSeverity(severity)
}

// isValidRuleID reports whether rule ID has stable dot-separated token form.
func isValidRuleID(value string) bool {
	return lint.IsValidRuleID(value)
}

// isValidModule reports whether module namespace token is valid.
func isValidModule(value string) bool {
	return lint.IsValidModuleToken(value)
}

// isValidScope reports whether scope token is valid.
func isValidScope(value string) bool {
	return lint.IsValidScopeToken(value)
}
