// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

const (
	// serviceRulesModuleID is module id for lintkit built-in policy diagnostics.
	serviceRulesModuleID = "lintkit"

	// serviceRulesScope is scope token for lintkit built-in policy diagnostics.
	serviceRulesScope = "policy"

	// serviceRulesScopeDescription describes built-in policy diagnostics scope.
	serviceRulesScopeDescription = "Lint policy configuration diagnostics."
)

var (
	// serviceRuleSpecs stores immutable metadata for built-in service rules.
	serviceRuleSpecs = []lint.RuleSpec{
		{
			ID:               ruleIDPolicyDeprecatedSelector,
			Module:           serviceRulesModuleID,
			Scope:            serviceRulesScope,
			ScopeDescription: serviceRulesScopeDescription,
			Code:             codePolicyDeprecatedSelector,
			Message:          "policy selector references deprecated rule",
			Description:      "Reports a selector that resolves to at least one deprecated rule.",
			DefaultSeverity:  lint.SeverityWarning,
		},
		{
			ID:               ruleIDPolicyUnknownSelector,
			Module:           serviceRulesModuleID,
			Scope:            serviceRulesScope,
			ScopeDescription: serviceRulesScopeDescription,
			Code:             codePolicyUnknownSelector,
			Message:          "unknown policy selector",
			Description:      "Reports a selector that matches no registered rules in soft unknown selector mode.",
			DefaultSeverity:  lint.SeverityWarning,
		},
		{
			ID:               ruleIDPolicyAmbiguousSelector,
			Module:           serviceRulesModuleID,
			Scope:            serviceRulesScope,
			ScopeDescription: serviceRulesScopeDescription,
			Code:             codePolicyAmbiguousSelector,
			Message:          "ambiguous code selector",
			Description:      "Reports a code selector that resolves to multiple registered rules in soft unknown selector mode.",
			DefaultSeverity:  lint.SeverityWarning,
		},
		{
			ID:               ruleIDPolicyShadowedEntry,
			Module:           serviceRulesModuleID,
			Scope:            serviceRulesScope,
			ScopeDescription: serviceRulesScopeDescription,
			Code:             codePolicyShadowedEntry,
			Message:          "policy entry is shadowed by later entry",
			Description:      "Reports a rule entry that is fully shadowed by a later entry with the same selector and matcher.",
			DefaultSeverity:  lint.SeverityNotice,
		},
	}
)

// ServiceModuleSpec returns built-in lintkit service diagnostics module metadata.
func ServiceModuleSpec() lint.ModuleSpec {
	return lint.ModuleSpec{
		ID:          serviceRulesModuleID,
		Name:        "lintkit policy diagnostics",
		Description: "Built-in diagnostics for lint policy configuration quality.",
	}
}

// ServiceRuleSpecs returns built-in lintkit service diagnostics rule metadata.
func ServiceRuleSpecs() []lint.RuleSpec {
	out := make([]lint.RuleSpec, len(serviceRuleSpecs))
	copy(out, serviceRuleSpecs)

	return out
}

// AppendServiceRules appends built-in service module and rules to snapshot.
//
// Existing service module/rules are not duplicated.
func AppendServiceRules(snapshot lint.RegistrySnapshot) (lint.RegistrySnapshot, error) {
	module := ServiceModuleSpec()
	rules := ServiceRuleSpecs()

	snapshot.Modules = append([]lint.ModuleSpec(nil), snapshot.Modules...)
	snapshot.Rules = append([]lint.RuleSpec(nil), snapshot.Rules...)

	hasModule := false

	for index := range snapshot.Modules {
		if strings.TrimSpace(snapshot.Modules[index].ID) != module.ID {
			continue
		}

		if snapshot.Modules[index] != module || hasModule {
			return lint.RegistrySnapshot{}, fmt.Errorf("%w: module %q", ErrReservedServiceIdentity, module.ID)
		}

		hasModule = true
	}

	if !hasModule {
		snapshot.Modules = append(snapshot.Modules, module)
	}

	canonicalRules := make(map[string]lint.RuleSpec, len(rules))
	for index := range rules {
		canonicalRules[rules[index].ID] = rules[index]
	}

	knownRules := make(map[string]lint.RuleSpec, len(snapshot.Rules))
	seenServiceRules := make(map[string]struct{}, len(rules))

	for index := range snapshot.Rules {
		spec := &snapshot.Rules[index]
		id := strings.TrimSpace(spec.ID)

		if isReservedServiceRule(spec) {
			canonical, exists := canonicalRules[id]
			if !exists || !reflect.DeepEqual(*spec, canonical) {
				return lint.RegistrySnapshot{}, fmt.Errorf("%w: rule %q", ErrReservedServiceIdentity, id)
			}

			if _, exists := seenServiceRules[id]; exists {
				return lint.RegistrySnapshot{}, fmt.Errorf("%w: duplicate rule %q", ErrReservedServiceIdentity, id)
			}

			seenServiceRules[id] = struct{}{}
		}

		if id != "" {
			knownRules[id] = *spec
		}
	}

	for index := range rules {
		spec := rules[index]
		id := strings.TrimSpace(spec.ID)

		if existing, exists := knownRules[id]; exists {
			if !reflect.DeepEqual(existing, spec) {
				return lint.RegistrySnapshot{}, fmt.Errorf("%w: rule %q", ErrReservedServiceIdentity, id)
			}

			continue
		}

		knownRules[id] = spec
		snapshot.Rules = append(snapshot.Rules, spec)
	}

	return snapshot, nil
}
