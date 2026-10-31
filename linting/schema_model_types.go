// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import "github.com/woozymasta/lintkit/lint"

// SchemaModel is schema root for lintkit public contract documentation.
//
// Use schemadoc `mod2schema` with this type name to generate JSON Schema.
type SchemaModel struct {
	// RuleSettings is one selector settings object.
	RuleSettings RuleSettings `json:"rule_settings" jsonschema:"required"`

	// RuleSpec is one rule metadata contract sample.
	RuleSpec lint.RuleSpec `json:"rule_spec" jsonschema:"required"`

	// RunResult is runtime output payload model.
	RunResult RunResult `json:"run_result" jsonschema:"required"`

	// RegistrySnapshot is exported registry payload model.
	RegistrySnapshot lint.RegistrySnapshot `json:"registry_snapshot" jsonschema:"required"`

	// RunPolicyConfig is schema-friendly lint policy config model.
	RunPolicyConfig RunPolicyConfig `json:"run_policy_config" jsonschema:"required"`

	// Target identifies one analysis subject.
	Target lint.Target `json:"target" jsonschema:"required"`

	// RunOptions is runtime execution options model.
	RunOptions RunOptions `json:"run_options" jsonschema:"required"`

	// Diagnostic is one normalized lint finding contract sample.
	Diagnostic lint.Diagnostic `json:"diagnostic" jsonschema:"required"`
}

// RunPolicyConfig is schema-friendly policy model for config files.
type RunPolicyConfig struct {
	// SoftUnknownSelectors enables soft mode for unknown selectors.
	// Default false means unknown selectors fail build/compile.
	SoftUnknownSelectors *bool `json:"soft_unknown_selectors,omitempty" yaml:"soft_unknown_selectors,omitempty" jsonschema:"default=false"`

	// FailOn defines minimum diagnostic severity that fails run result.
	// Empty value defaults to "error".
	FailOn lint.Severity `json:"fail_on,omitempty" yaml:"fail_on,omitempty" jsonschema:"default=error,enum=error,enum=warning,enum=info,enum=notice,example=error"`

	// Exclude stores optional global exclude path patterns.
	Exclude []string `json:"exclude,omitempty" yaml:"exclude,omitempty" jsonschema:"example=**/vendor/**,example=**/*.generated.*"`

	// Rules stores ordered selector-based rule settings.
	// Later entries override earlier entries.
	Rules []RunPolicyRuleConfig `json:"rules,omitempty" yaml:"rules,omitempty"`
}

// RunPolicyRuleConfig is one ordered rule policy entry.
type RunPolicyRuleConfig struct {
	// Options overrides current rule options payload when set.
	Options any `json:"options,omitempty" yaml:"options,omitempty" jsonschema:"description=Arbitrary rule options payload for runner-specific behavior."`

	// Enabled overrides rule enable state when set.
	Enabled *bool `json:"enabled,omitempty" yaml:"enabled,omitempty" jsonschema:"example=true"`

	// Rule is rule selector token.
	// Supported forms: `*`, `<module>.*`, `<module>.<scope>.*`, `<rule-id>`, `<CODE>`.
	Rule string `json:"rule,omitempty" yaml:"rule,omitempty" jsonschema:"required,example=*,example=module_alpha.*,example=module_alpha.parse.*,example=MODULE2001,example=module_alpha.parse.rule-name"`

	// Severity overrides effective diagnostic severity when set.
	Severity lint.Severity `json:"severity,omitempty" yaml:"severity,omitempty" jsonschema:"enum=error,enum=warning,enum=info,enum=notice,example=error"`

	// Exclude stores optional path patterns where this entry is not applied.
	Exclude []string `json:"exclude,omitempty" yaml:"exclude,omitempty" jsonschema:"example=**/generated/**,example=**/vendor/**"`
}

// PatternMatcherCompiler builds one path matcher from raw pattern list.
type PatternMatcherCompiler func(patterns []string) (PathMatcher, error)
