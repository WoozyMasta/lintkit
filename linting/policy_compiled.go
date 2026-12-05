// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// compiledRunPolicy stores validated selectors and detached settings.
type compiledRunPolicy struct {
	Include     PathMatcher         // Optional global path allow-list.
	Exclude     PathMatcher         // Optional global path block-list.
	Enabled     *bool               // Global policy enable switch.
	ByModule    map[string][]int    // Ordered indexes for module selectors.
	ByScope     map[string][]int    // Ordered indexes for scope selectors.
	ByCode      map[string][]int    // Ordered indexes for public code selectors.
	ByRule      map[string][]int    // Ordered indexes for exact rule selectors.
	Entries     []compiledRuleEntry // Validated ordered selector entries.
	Diagnostics []lint.Diagnostic   // Compile-time configuration diagnostics.
	All         []int               // Ordered indexes for wildcard selectors.
	HasMatchers bool                // Whether any entry has a path matcher.
}

// compiledRuleEntry stores one parsed immutable policy entry.
type compiledRuleEntry struct {
	Matcher          PathMatcher        // Optional path matcher for this entry.
	SeverityOverride *lint.Severity     // Immutable compiled severity override.
	Settings         RuleSettings       // Detached setting values.
	Selector         parsedRuleSelector // Parsed stable selector.
}

// PathEnabled reports whether policy allows lint run for one path.
func (policy *compiledRunPolicy) PathEnabled(path string, isDir bool) (bool, error) {
	if policy == nil {
		return true, nil
	}

	if policy.Enabled != nil && !*policy.Enabled {
		return false, nil
	}

	if policy.Include != nil {
		included, err := policy.Include.Match(path, isDir)
		if err != nil {
			return false, fmt.Errorf("match include path policy: %w", err)
		}

		if !included {
			return false, nil
		}
	}

	if policy.Exclude == nil {
		return true, nil
	}

	excluded, err := policy.Exclude.Match(path, isDir)
	if err != nil {
		return false, fmt.Errorf("match exclude path policy: %w", err)
	}

	return !excluded, nil
}

// compileRunPolicy validates and compiles one ordered policy.
func compileRunPolicy(policy *RunPolicy, registered []lint.RuleSpec) (*compiledRunPolicy, error) {
	if policy == nil {
		policy = &RunPolicy{}
	}

	compiled := &compiledRunPolicy{
		Enabled: cloneBoolPtr(policy.Enabled),
		Include: policy.Include,
		Exclude: policy.Exclude,
		Entries: make([]compiledRuleEntry, 0, len(policy.Entries)),
	}

	for i, entry := range policy.Entries {
		selector, err := parseRuleSelector(entry.Selector)
		if err != nil {
			return nil, fmt.Errorf("entries[%d]: %w", i, err)
		}

		if entry.Settings.Severity != "" && !isSupportedSeverity(entry.Settings.Severity) {
			return nil, fmt.Errorf(
				"entries[%d]: %w: invalid severity %q",
				i, ErrInvalidRunPolicy, entry.Settings.Severity,
			)
		}

		options, err := lint.CloneOptions(entry.Settings.Options)
		if err != nil {
			return nil, fmt.Errorf("entries[%d].options: %w", i, err)
		}

		stats := evaluatePolicySelector(selector, registered)
		if selector.kind != selectorKindAll && stats.Count == 0 && !policy.SoftUnknownSelectors {
			return nil, fmt.Errorf("entries[%d]: %w: unknown selector %q", i, ErrUnknownRuleSelector, selector.raw)
		}

		if selector.kind == selectorKindCode && stats.Count > 1 {
			return nil, fmt.Errorf("entries[%d]: %w: ambiguous selector %q", i, ErrAmbiguousRuleSelector, selector.raw)
		}

		if selector.kind != selectorKindAll && stats.Count == 0 {
			continue
		}

		settings := entry.Settings
		settings.Enabled = cloneBoolPtr(settings.Enabled)
		settings.Options = options

		var severityOverride *lint.Severity

		if settings.Severity != "" {
			severity := settings.Severity
			severityOverride = &severity
		}

		entryIndex := len(compiled.Entries)
		compiled.Entries = append(compiled.Entries, compiledRuleEntry{
			Matcher:          entry.Matcher,
			Selector:         selector,
			Settings:         settings,
			SeverityOverride: severityOverride,
		})

		if entry.Matcher != nil {
			compiled.HasMatchers = true
		}

		compiled.indexSelector(entryIndex, selector)
	}

	compiled.Diagnostics = collectPolicyServiceDiagnostics(policy, registered)

	return compiled, nil
}

// indexSelector adds an entry index to its ordered selector bucket.
func (policy *compiledRunPolicy) indexSelector(index int, selector parsedRuleSelector) {
	switch selector.kind {
	case selectorKindAll:
		policy.All = append(policy.All, index)

	case selectorKindModule:
		if policy.ByModule == nil {
			policy.ByModule = make(map[string][]int)
		}

		policy.ByModule[selector.module] = append(policy.ByModule[selector.module], index)

	case selectorKindScope:
		if policy.ByScope == nil {
			policy.ByScope = make(map[string][]int)
		}

		key := selector.module + "." + selector.scope
		policy.ByScope[key] = append(policy.ByScope[key], index)

	case selectorKindCode:
		if policy.ByCode == nil {
			policy.ByCode = make(map[string][]int)
		}

		policy.ByCode[selector.raw] = append(policy.ByCode[selector.raw], index)

	case selectorKindRule:
		if policy.ByRule == nil {
			policy.ByRule = make(map[string][]int)
		}

		policy.ByRule[selector.ruleID] = append(policy.ByRule[selector.ruleID], index)
	}
}

// resolve returns effective rule settings for one rule and target path.
func (policy *compiledRunPolicy) resolve(
	rule *lint.RuleSpec,
	path string,
	isDir bool,
	matcherCache map[int]bool,
) (RuleDecision, error) {
	decision := RuleDecision{
		Enabled:         true,
		DefaultSeverity: rule.DefaultSeverity,
		Options:         rule.DefaultOptions,
	}

	if rule.DefaultEnabled != nil {
		decision.Enabled = *rule.DefaultEnabled
	}

	if decision.DefaultSeverity == "" {
		decision.DefaultSeverity = lint.SeverityWarning
	}

	if policy == nil {
		return decision, nil
	}

	if policy.Enabled != nil && !*policy.Enabled {
		decision.Enabled = false

		return decision, nil
	}

	code := strings.TrimSpace(rule.Code)
	buckets := [5][]int{
		policy.All,
		policy.ByModule[rule.Module],
		policy.ByScope[rule.Module+"."+rule.Scope],
		policy.ByCode[code],
		policy.ByRule[rule.ID],
	}
	positions := [5]int{}

	for {
		selectedBucket := -1
		selectedIndex := len(policy.Entries)

		for bucketIndex, bucket := range buckets {
			if positions[bucketIndex] >= len(bucket) {
				continue
			}

			candidate := bucket[positions[bucketIndex]]
			if candidate < selectedIndex {
				selectedIndex = candidate
				selectedBucket = bucketIndex
			}
		}

		if selectedBucket < 0 {
			break
		}

		switch selectedBucket {
		case 0:
			positions[0]++

		case 1:
			positions[1]++

		case 2:
			positions[2]++

		case 3:
			positions[3]++

		case 4:
			positions[4]++
		}

		entry := policy.Entries[selectedIndex]
		if entry.Matcher != nil {
			matched, cached := matcherCache[selectedIndex]
			if !cached {
				matchResult, err := entry.Matcher.Match(path, isDir)
				if err != nil {
					return RuleDecision{}, fmt.Errorf(
						"entries[%d] path matcher: %w", selectedIndex, err,
					)
				}

				matched = matchResult
				if matcherCache != nil {
					matcherCache[selectedIndex] = matched
				}
			}

			if !matched {
				continue
			}
		}

		if entry.Settings.Enabled != nil {
			decision.Enabled = *entry.Settings.Enabled
		}

		if entry.Settings.Severity != "" {
			decision.SeverityOverride = entry.SeverityOverride
		}

		if entry.Settings.Options != nil {
			decision.Options = entry.Settings.Options
		}
	}

	return decision, nil
}

// cloneBoolPtr returns a detached optional boolean.
func cloneBoolPtr(value *bool) *bool {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
