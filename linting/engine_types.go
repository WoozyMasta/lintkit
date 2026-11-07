// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"github.com/woozymasta/lintkit/lint"
	"go.yaml.in/yaml/v3"
)

var _ yaml.Marshaler = RunOptions{}

// RunOptions controls one prepared execution.
type RunOptions struct {
	// Suppressions stores optional inline or external suppression index.
	// It is applied centrally in emit pipeline after diagnostic normalization.
	Suppressions lint.SuppressionSet `json:"-" yaml:"-" jsonschema:"-"`

	// RuleIDs filters metadata findings and executable rules; nil means all and empty means none.
	RuleIDs []string `json:"rule_ids" yaml:"rule_ids" jsonschema:"example=module_alpha.parse.unexpected-token,module_beta.validate.asset-exists"`

	// StopOnRuleError stops execution after the first rule runtime error.
	StopOnRuleError bool `json:"stop_on_rule_error,omitempty" yaml:"stop_on_rule_error,omitempty" jsonschema:"default=false"`
}

// RunResult stores diagnostics and runtime errors from one engine run.
type RunResult struct {
	// Diagnostics are normalized findings from executed rules.
	Diagnostics []lint.Diagnostic `json:"diagnostics,omitempty" yaml:"diagnostics,omitempty"`

	// Suppressed stores suppressed diagnostic audit events.
	Suppressed []lint.SuppressionHit `json:"suppressed,omitempty" yaml:"suppressed,omitempty"`

	// RuleErrors stores non-fatal per-rule runtime failures.
	RuleErrors []RuleError `json:"rule_errors,omitempty" yaml:"rule_errors,omitempty"`
}

// RuleError stores one runtime rule execution error.
type RuleError struct {
	// Cause is runtime execution error.
	Cause error `json:"-" yaml:"-" jsonschema:"-"`

	// RuleID is source rule ID for this runtime error.
	RuleID string `json:"rule_id,omitempty" yaml:"rule_id,omitempty" jsonschema:"example=module_alpha.parse.unexpected-token"`
}

// Engine stores rule runners and shared registry metadata.
type Engine struct {
	runners             map[string]lint.RuleRunner // runners stores registered runners by stable rule ID.
	registry            *Registry                  // registry stores normalized rule metadata.
	runtimeByID         map[string]runtimeRule     // runtimeByID provides constant-time executable rule selection.
	ruleByID            map[string]*lint.RuleSpec  // ruleByID is immutable metadata lookup for compiled profiles and run plans.
	orderedRuntimeRules []runtimeRule              // orderedRuntimeRules stores deterministic runtime execution plan.
	runtimeFinalized    bool                       // runtimeFinalized records completed construction indexes.
}

// runtimeRule stores one resolved runtime rule pair.
type runtimeRule struct {
	// Runner stores registered rule runner instance.
	Runner lint.RuleRunner

	// Spec stores normalized rule metadata pointer.
	Spec *lint.RuleSpec
}

// MarshalYAML preserves nil and explicitly empty selection lists.
func (options RunOptions) MarshalYAML() (any, error) {
	var ruleIDs *[]string

	if options.RuleIDs != nil {
		ruleIDs = &options.RuleIDs
	}

	return struct {
		RuleIDs         *[]string `yaml:"rule_ids,omitempty"`
		StopOnRuleError bool      `yaml:"stop_on_rule_error,omitempty"`
	}{
		RuleIDs:         ruleIDs,
		StopOnRuleError: options.StopOnRuleError,
	}, nil
}
