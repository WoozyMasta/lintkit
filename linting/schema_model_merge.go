// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// Merge returns merged config where argument values override receiver values.
//
// Merge strategy:
//   - Exclude: append base+overlay with normalization and dedupe.
//   - Rules: append base rules then overlay rules with normalization.
//   - SoftUnknownSelectors: last explicitly configured boolean wins.
//   - FailOn: overlay non-empty value overrides base value.
func (config RunPolicyConfig) Merge(
	overlay RunPolicyConfig,
) (RunPolicyConfig, error) {
	return MergeRunPolicyConfig(config, overlay)
}

// MergeRunPolicyConfig merges two policy configs (base then overlay).
func MergeRunPolicyConfig(
	base RunPolicyConfig,
	overlay RunPolicyConfig,
) (RunPolicyConfig, error) {
	if err := validateRunPolicyConfigFailOn(base.FailOn); err != nil {
		return RunPolicyConfig{}, err
	}

	if err := validateRunPolicyConfigFailOn(overlay.FailOn); err != nil {
		return RunPolicyConfig{}, err
	}

	failOn := base.FailOn
	if overlay.FailOn != "" {
		failOn = overlay.FailOn
	}

	merged := RunPolicyConfig{
		Exclude:              mergePatternLists(base.Exclude, overlay.Exclude),
		SoftUnknownSelectors: mergeOptionalBool(base.SoftUnknownSelectors, overlay.SoftUnknownSelectors),
		FailOn:               failOn,
		Rules:                make([]RunPolicyRuleConfig, 0, len(base.Rules)+len(overlay.Rules)),
	}

	if err := appendMergedRuleConfigs(&merged.Rules, base.Rules); err != nil {
		return RunPolicyConfig{}, err
	}

	if err := appendMergedRuleConfigs(&merged.Rules, overlay.Rules); err != nil {
		return RunPolicyConfig{}, err
	}

	if len(merged.Rules) == 0 {
		merged.Rules = nil
	}

	return merged, nil
}

// appendMergedRuleConfigs appends normalized rule configs to target.
func appendMergedRuleConfigs(
	target *[]RunPolicyRuleConfig,
	source []RunPolicyRuleConfig,
) error {
	if len(source) == 0 {
		return nil
	}

	for index := range source {
		rule := source[index].Rule
		settings := RuleSettings{
			Options:  source[index].Options,
			Enabled:  source[index].Enabled,
			Severity: source[index].Severity,
		}

		selector, err := parseRuleSelector(rule)
		if err != nil {
			return err
		}

		options, err := lint.CloneOptions(settings.Options)
		if err != nil {
			return err
		}

		settings.Options = options
		settings.Enabled = cloneBoolPtr(settings.Enabled)

		if settings.Severity != "" && !isSupportedSeverity(settings.Severity) {
			return fmt.Errorf("%w: invalid severity %q", ErrInvalidRunPolicy, settings.Severity)
		}

		*target = append(*target, RunPolicyRuleConfig{
			Rule:     selector.raw,
			Exclude:  normalizePatternList(source[index].Exclude),
			Options:  settings.Options,
			Enabled:  settings.Enabled,
			Severity: settings.Severity,
		})
	}

	return nil
}

// mergePatternLists appends pattern lists and normalizes result.
func mergePatternLists(base []string, overlay []string) []string {
	if len(base) == 0 && len(overlay) == 0 {
		return nil
	}

	combined := make([]string, 0, len(base)+len(overlay))
	combined = append(combined, base...)
	combined = append(combined, overlay...)

	return normalizePatternList(combined)
}

// mergeOptionalBool returns the last explicitly configured value.
func mergeOptionalBool(base *bool, overlay *bool) *bool {
	if overlay != nil {
		return BoolPtr(*overlay)
	}

	return cloneBoolPtr(base)
}
