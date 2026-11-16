// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

const (
	// ruleIDPolicyDeprecatedSelector identifies deprecated-selector findings.
	ruleIDPolicyDeprecatedSelector = "lintkit.policy.deprecated-selector"
	// ruleIDPolicyUnknownSelector identifies unmatched-selector findings.
	ruleIDPolicyUnknownSelector = "lintkit.policy.unknown-selector"
	// ruleIDPolicyAmbiguousSelector identifies ambiguous-code findings.
	ruleIDPolicyAmbiguousSelector = "lintkit.policy.ambiguous-code-selector"
	// ruleIDPolicyShadowedEntry identifies entries fully replaced by later ones.
	ruleIDPolicyShadowedEntry = "lintkit.policy.shadowed-entry"
	// codePolicyDeprecatedSelector is the public code for deprecated selectors.
	codePolicyDeprecatedSelector = "LINTKIT1001"
	// codePolicyUnknownSelector is the public code for unmatched selectors.
	codePolicyUnknownSelector = "LINTKIT1002"
	// codePolicyAmbiguousSelector is the public code for ambiguous selectors.
	codePolicyAmbiguousSelector = "LINTKIT1003"
	// codePolicyShadowedEntry is the public code for shadowed entries.
	codePolicyShadowedEntry = "LINTKIT1004"
)

// policySelectorStats stores selector match summary.
type policySelectorStats struct {
	// Deprecated contains matched rules marked as deprecated.
	Deprecated []lint.RuleSpec
	// Count is the number of registered rules matched by the selector.
	Count int
}

// collectPolicyServiceDiagnostics builds deterministic configuration diagnostics.
func collectPolicyServiceDiagnostics(policy *RunPolicy, registered []lint.RuleSpec) []lint.Diagnostic {
	if policy == nil {
		return nil
	}

	out := make([]lint.Diagnostic, 0, 4)

	for i, entry := range policy.Entries {
		parsed, err := parseRuleSelector(entry.Selector)
		if err != nil {
			continue
		}

		stats := evaluatePolicySelector(parsed, registered)
		if stats.Count == 0 && policy.SoftUnknownSelectors && parsed.kind != selectorKindAll {
			out = append(out, lint.Diagnostic{
				RuleID:   ruleIDPolicyUnknownSelector,
				Code:     codePolicyUnknownSelector,
				Severity: lint.SeverityWarning,
				Message:  fmt.Sprintf("unknown policy selector %q at entries[%d]", parsed.raw, i),
			})

			continue
		}

		if stats.Count > 1 && parsed.kind == selectorKindCode {
			out = append(out, lint.Diagnostic{
				RuleID:   ruleIDPolicyAmbiguousSelector,
				Code:     codePolicyAmbiguousSelector,
				Severity: lint.SeverityWarning,
				Message:  fmt.Sprintf("ambiguous code selector %q at entries[%d]", parsed.raw, i),
			})
		}

		for index := range stats.Deprecated {
			rule := &stats.Deprecated[index]
			out = append(out, lint.Diagnostic{
				RuleID:   ruleIDPolicyDeprecatedSelector,
				Code:     codePolicyDeprecatedSelector,
				Severity: lint.SeverityWarning,
				Message:  fmt.Sprintf("policy selector %q references deprecated rule %q", parsed.raw, rule.ID),
			})
		}
	}

	// Shadow analysis is limited to identical unconditional selectors
	// because matcher-dependent overlap cannot be determined without a target path.
	for i, entry := range policy.Entries {
		if entry.Matcher != nil {
			continue
		}

		for j := i + 1; j < len(policy.Entries); j++ {
			later := policy.Entries[j]
			if later.Matcher != nil || strings.TrimSpace(entry.Selector) != strings.TrimSpace(later.Selector) {
				continue
			}

			if settingsCover(entry.Settings, later.Settings) {
				out = append(out, lint.Diagnostic{
					RuleID:   ruleIDPolicyShadowedEntry,
					Code:     codePolicyShadowedEntry,
					Severity: lint.SeverityNotice,
					Message: fmt.Sprintf(
						"entries[%d] selector %q is shadowed by entries[%d]",
						i,
						strings.TrimSpace(entry.Selector),
						j,
					),
				})

				break
			}
		}
	}

	return out
}

// settingsCover reports whether later settings replace every explicit earlier field.
func settingsCover(earlier RuleSettings, later RuleSettings) bool {
	if earlier.Enabled == nil && earlier.Severity == "" && earlier.Options == nil {
		return false
	}

	return (earlier.Enabled == nil || later.Enabled != nil) &&
		(earlier.Severity == "" || later.Severity != "") &&
		(earlier.Options == nil || later.Options != nil)
}

// evaluatePolicySelector returns matched and deprecated rule stats for selector.
func evaluatePolicySelector(selector parsedRuleSelector, registered []lint.RuleSpec) policySelectorStats {
	stats := policySelectorStats{}

	for index := range registered {
		rule := &registered[index]
		if !selectorMatchesRule(selector, rule) {
			continue
		}

		stats.Count++
		if rule.Deprecated {
			stats.Deprecated = append(stats.Deprecated, *rule)
		}
	}

	return stats
}
