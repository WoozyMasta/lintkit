// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import "github.com/woozymasta/lintkit/lint"

const (
	// RuleSelectorAll is wildcard selector for all registered rules.
	RuleSelectorAll = "*"
)

// RunPolicy stores global and path-scoped rule execution settings.
type RunPolicy struct {
	// Enabled controls global lint execution enablement.
	// Nil means "enabled".
	Enabled *bool `json:"enabled,omitempty" yaml:"enabled,omitempty" jsonschema:"default=true,example=true"`

	// Include is optional path allow-list matcher.
	// When set and path does not match, no rules are executed.
	Include PathMatcher `json:"-" yaml:"-"`

	// Exclude is optional path block-list matcher.
	// When set and path matches, no rules are executed.
	Exclude PathMatcher `json:"-" yaml:"-"`

	// Entries stores ordered selector settings. Later matching entries win per field.
	Entries []PolicyRuleEntry `json:"entries,omitempty" yaml:"entries,omitempty"`

	// SoftUnknownSelectors skips unknown selectors and reports them as diagnostics.
	SoftUnknownSelectors bool `json:"soft_unknown_selectors,omitempty" yaml:"soft_unknown_selectors,omitempty"`
}

// PathMatcher reports whether one path matches policy condition.
type PathMatcher interface {
	// Match reports whether the path satisfies matcher or an evaluation error.
	Match(path string, isDir bool) (bool, error)
}

// PathMatcherFunc adapts function values to PathMatcher interface.
type PathMatcherFunc func(path string, isDir bool) (bool, error)

// PolicyRuleEntry stores one ordered selector rule settings entry.
type PolicyRuleEntry struct {
	// Matcher decides whether this entry applies to current path.
	Matcher PathMatcher `json:"-" yaml:"-"`

	// Selector stores one normalized selector token.
	Selector string `json:"selector,omitempty" yaml:"selector,omitempty"`

	// Settings stores resolved selector settings payload.
	Settings RuleSettings `json:"settings" yaml:"settings"`
}

// RuleSettings stores optional rule enablement and severity overrides.
type RuleSettings struct {
	// Options overrides current rule options payload when set.
	Options any `json:"options,omitempty" yaml:"options,omitempty" jsonschema:"description=Arbitrary rule options payload for runner-specific behavior."`

	// Enabled overrides rule enable state when set.
	Enabled *bool `json:"enabled,omitempty" yaml:"enabled,omitempty" jsonschema:"example=true"`

	// Severity overrides effective diagnostic severity when set.
	Severity lint.Severity `json:"severity,omitempty" yaml:"severity,omitempty" jsonschema:"enum=error,enum=warning,enum=info,enum=notice,example=error"`
}

// RuleDecision stores resolved effective settings for one rule and path.
type RuleDecision struct {
	// Options stores resolved current rule options payload.
	Options any `json:"options,omitempty" yaml:"options,omitempty" jsonschema:"description=Resolved arbitrary rule options payload."`

	// SeverityOverride is an explicit policy severity, if set.
	SeverityOverride *lint.Severity `json:"severity_override,omitempty" yaml:"severity_override,omitempty"`

	// DefaultSeverity is the registered default severity.
	DefaultSeverity lint.Severity `json:"default_severity" yaml:"default_severity" jsonschema:"required,enum=error,enum=warning,enum=info,enum=notice"`

	// Enabled is effective rule enable state.
	Enabled bool `json:"enabled" yaml:"enabled" jsonschema:"required"`
}
