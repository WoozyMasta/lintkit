// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// Build converts schema-friendly config model to runtime RunPolicy.
func (config RunPolicyConfig) Build(compiler PatternMatcherCompiler) (RunPolicy, error) {
	if err := validateRunPolicyConfigFailOn(config.FailOn); err != nil {
		return RunPolicy{}, err
	}

	policy := RunPolicy{
		SoftUnknownSelectors: config.SoftUnknownSelectors != nil && *config.SoftUnknownSelectors,
		Entries:              make([]PolicyRuleEntry, 0, len(config.Rules)),
	}

	excludePatterns := normalizePatternList(config.Exclude)
	if len(excludePatterns) > 0 {
		if compiler == nil {
			return RunPolicy{}, ErrNilPatternMatcherCompiler
		}

		matcher, err := compiler(excludePatterns)
		if err != nil {
			return RunPolicy{}, fmt.Errorf("compile exclude matcher: %w", err)
		}

		policy.Exclude = matcher
	}

	for index := range config.Rules {
		entry, err := buildRuleConfigEntry(
			compiler,
			index,
			config.Rules[index],
		)
		if err != nil {
			return RunPolicy{}, err
		}

		policy.Entries = append(policy.Entries, entry)
	}

	if len(policy.Entries) == 0 {
		policy.Entries = nil
	}

	return policy, nil
}

// ShouldFail reports whether run result should fail by this policy config.
//
// Runtime rule errors are always treated as critical failures.
func (config RunPolicyConfig) ShouldFail(result RunResult) (bool, error) {
	if err := validateRunPolicyConfigFailOn(config.FailOn); err != nil {
		return false, err
	}

	return result.ShouldFail(config.FailOn, true)
}

// buildRuleConfigEntry builds one ordered runtime rule entry from config.
func buildRuleConfigEntry(
	compiler PatternMatcherCompiler,
	index int,
	config RunPolicyRuleConfig,
) (PolicyRuleEntry, error) {
	rule := strings.TrimSpace(config.Rule)
	if rule == "" {
		return PolicyRuleEntry{}, fmt.Errorf(
			"%w: rules[%d].rule is empty",
			ErrInvalidRunPolicy,
			index,
		)
	}

	settings := RuleSettings{
		Options:  config.Options,
		Enabled:  config.Enabled,
		Severity: config.Severity,
	}

	selector, err := parseRuleSelector(rule)
	if err != nil {
		return PolicyRuleEntry{}, fmt.Errorf("rules[%d]: %w", index, err)
	}

	options, err := lint.CloneOptions(settings.Options)
	if err != nil {
		return PolicyRuleEntry{}, fmt.Errorf("rules[%d].options: %w", index, err)
	}

	settings.Options = options
	settings.Enabled = cloneBoolPtr(settings.Enabled)

	if settings.Severity != "" && !isSupportedSeverity(settings.Severity) {
		return PolicyRuleEntry{}, fmt.Errorf(
			"rules[%d]: %w: invalid severity %q",
			index,
			ErrInvalidRunPolicy,
			settings.Severity,
		)
	}

	entry := PolicyRuleEntry{
		Selector: selector.raw,
		Settings: settings,
	}

	excludePatterns := normalizePatternList(config.Exclude)
	if len(excludePatterns) == 0 {
		return entry, nil
	}

	if compiler == nil {
		return PolicyRuleEntry{}, fmt.Errorf("rules[%d]: %w", index, ErrNilPatternMatcherCompiler)
	}

	excludeMatcher, err := compiler(excludePatterns)
	if err != nil {
		return PolicyRuleEntry{}, fmt.Errorf("compile rules[%d] exclude matcher: %w", index, err)
	}

	entry.Matcher = PathMatcherFunc(func(path string, isDir bool) (bool, error) {
		excluded, err := excludeMatcher.Match(path, isDir)
		if err != nil {
			return false, err
		}

		return !excluded, nil
	})

	return entry, nil
}

// normalizePatternList trims empty entries and deduplicates patterns in order.
func normalizePatternList(patterns []string) []string {
	if len(patterns) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(patterns))
	out := make([]string, 0, len(patterns))

	for index := range patterns {
		pattern := strings.TrimSpace(patterns[index])
		if pattern == "" {
			continue
		}

		if _, exists := seen[pattern]; exists {
			continue
		}

		seen[pattern] = struct{}{}
		out = append(out, pattern)
	}

	return out
}

// validateRunPolicyConfigFailOn validates config fail threshold severity.
func validateRunPolicyConfigFailOn(value lint.Severity) error {
	if value == "" {
		return nil
	}

	if !isSupportedSeverity(value) {
		return fmt.Errorf("%w: fail_on %q", ErrInvalidRunPolicy, value)
	}

	return nil
}
