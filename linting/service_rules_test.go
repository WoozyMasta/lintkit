// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"errors"
	"reflect"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestAppendServiceRules covers append service rules behavior.
func TestAppendServiceRules(t *testing.T) {
	t.Parallel()

	input := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{
			{ID: "module_alpha"},
		},
		Rules: []lint.RuleSpec{
			{
				ID:      "module_alpha.parse.rule-a",
				Module:  "module_alpha",
				Message: "rule a",
			},
		},
	}

	output, err := AppendServiceRules(input)
	if err != nil {
		t.Fatal(err)
	}

	if len(output.Modules) <= len(input.Modules) {
		t.Fatalf("len(output.Modules)=%d, want > %d", len(output.Modules), len(input.Modules))
	}

	if len(output.Rules) <= len(input.Rules) {
		t.Fatalf("len(output.Rules)=%d, want > %d", len(output.Rules), len(input.Rules))
	}
}

// TestAppendServiceRulesRejectsForgedIdentityWithoutMutatingInput
// covers append service rules rejection of forged identity without mutating input.
func TestAppendServiceRulesRejectsForgedIdentityWithoutMutatingInput(t *testing.T) {
	input := lint.RegistrySnapshot{
		Modules: make([]lint.ModuleSpec, 0, 2),
		Rules: []lint.RuleSpec{{
			ID:      "lintkit.policy.unknown-selector",
			Module:  "lintkit",
			Message: "forged",
			Code:    "LINTKIT1002",
		}},
	}
	_, err := AppendServiceRules(input)

	if !errors.Is(err, ErrReservedServiceIdentity) {
		t.Fatalf("AppendServiceRules() error=%v, want ErrReservedServiceIdentity", err)
	}

	if len(input.Modules) != 0 || len(input.Rules) != 1 || input.Rules[0].Message != "forged" {
		t.Fatalf("input snapshot mutated: %+v", input)
	}
}

// TestAppendServiceRulesRejectsAllReservedIdentityConflicts validates snapshots.
func TestAppendServiceRulesRejectsAllReservedIdentityConflicts(t *testing.T) {
	t.Parallel()

	canonicalModule := ServiceModuleSpec()
	canonicalRule := ServiceRuleSpecs()[0]

	for _, test := range []struct {
		name     string
		snapshot lint.RegistrySnapshot
	}{
		{
			name: "foreign rule uses reserved code",
			snapshot: lint.RegistrySnapshot{Rules: []lint.RuleSpec{{
				ID:      "module_alpha.rule",
				Module:  "module_alpha",
				Code:    "LINTKIT1001",
				Message: "forged",
			}}},
		},
		{
			name: "unknown lintkit rule",
			snapshot: lint.RegistrySnapshot{Rules: []lint.RuleSpec{{
				ID:      "lintkit.policy.extra",
				Module:  "lintkit",
				Code:    "LINTKIT1999",
				Message: "extra",
			}}},
		},
		{
			name: "conflicting canonical rule",
			snapshot: lint.RegistrySnapshot{Rules: []lint.RuleSpec{{
				ID:      canonicalRule.ID,
				Module:  canonicalRule.Module,
				Code:    canonicalRule.Code,
				Message: "modified",
			}}},
		},
		{
			name:     "duplicate canonical rule",
			snapshot: lint.RegistrySnapshot{Rules: []lint.RuleSpec{canonicalRule, canonicalRule}},
		},
		{
			name:     "duplicate canonical module",
			snapshot: lint.RegistrySnapshot{Modules: []lint.ModuleSpec{canonicalModule, canonicalModule}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			beforeModules := append([]lint.ModuleSpec(nil), test.snapshot.Modules...)
			beforeRules := append([]lint.RuleSpec(nil), test.snapshot.Rules...)
			_, err := AppendServiceRules(test.snapshot)

			if !errors.Is(err, ErrReservedServiceIdentity) {
				t.Fatalf("AppendServiceRules() error=%v, want ErrReservedServiceIdentity", err)
			}

			if !reflect.DeepEqual(test.snapshot.Modules, beforeModules) ||
				!reflect.DeepEqual(test.snapshot.Rules, beforeRules) {
				t.Fatalf("AppendServiceRules() mutated input: %+v", test.snapshot)
			}
		})
	}
}

// TestAppendServiceRulesIdempotent covers append service rules idempotent behavior.
func TestAppendServiceRulesIdempotent(t *testing.T) {
	t.Parallel()

	first, err := AppendServiceRules(lint.RegistrySnapshot{})
	if err != nil {
		t.Fatal(err)
	}

	second, err := AppendServiceRules(first)
	if err != nil {
		t.Fatal(err)
	}

	if len(second.Modules) != len(first.Modules) {
		t.Fatalf("len(second.Modules)=%d, want %d", len(second.Modules), len(first.Modules))
	}

	if len(second.Rules) != len(first.Rules) {
		t.Fatalf("len(second.Rules)=%d, want %d", len(second.Rules), len(first.Rules))
	}
}

// TestCollectPolicyServiceDiagnostics covers collect policy service diagnostics behavior.
func TestCollectPolicyServiceDiagnostics(t *testing.T) {
	t.Parallel()

	registered := []lint.RuleSpec{
		{ID: "module_alpha.old", Code: "SHARED2001", Deprecated: true},
		{ID: "module_beta.current", Code: "SHARED2001"},
	}
	policy := &RunPolicy{
		SoftUnknownSelectors: true,
		Entries: []PolicyRuleEntry{
			{Selector: "module_alpha.old"},
			{Selector: "missing.rule"},
			{Selector: "SHARED2001"},
			{Selector: "module_alpha.old", Settings: RuleSettings{Severity: lint.SeverityError}},
			{Selector: "module_alpha.old", Settings: RuleSettings{Severity: lint.SeverityWarning}},
		},
	}

	got := collectPolicyServiceDiagnostics(policy, registered)
	wantCodes := []string{
		codePolicyDeprecatedSelector,
		codePolicyUnknownSelector,
		codePolicyAmbiguousSelector,
		codePolicyDeprecatedSelector,
		codePolicyDeprecatedSelector,
		codePolicyDeprecatedSelector,
		codePolicyShadowedEntry,
	}

	if len(got) != len(wantCodes) {
		t.Fatalf("len(diagnostics)=%d, want %d: %+v", len(got), len(wantCodes), got)
	}

	for i, want := range wantCodes {
		if got[i].Code != want {
			t.Errorf("diagnostics[%d].Code=%q, want %q", i, got[i].Code, want)
		}
	}
}
