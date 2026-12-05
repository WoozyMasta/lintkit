// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestEngineCompileUsesOneOrderedPolicy covers engine compile use of one ordered policy.
func TestEngineCompileUsesOneOrderedPolicy(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{
		ID:               "module_alpha.parse.rule",
		Module:           "module_alpha",
		Scope:            "parse",
		ScopeDescription: "Parser",
		Message:          "rule",
		DefaultSeverity:  lint.SeverityWarning,
		DefaultOptions:   map[string]any{"base": true},
	}

	if err := engine.registerRunners(testRunner{spec: spec}); err != nil {
		t.Fatal(err)
	}

	options := map[string]any{"first": "value"}

	profile, err := engine.Compile(RunPolicy{Entries: []PolicyRuleEntry{
		{
			Selector: "*",
			Settings: RuleSettings{Enabled: BoolPtr(false), Options: options},
		},
		{
			Selector: "module_alpha.parse.rule",
			Settings: RuleSettings{Severity: lint.SeverityError},
		},
	}})
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	options["first"] = "mutated"

	decision, err := profile.policy.resolve(&spec, "file.cfg", false, nil)
	if err != nil {
		t.Fatal(err)
	}

	if decision.Enabled {
		t.Fatal("decision.Enabled=true, want false")
	}

	if decision.SeverityOverride == nil || *decision.SeverityOverride != lint.SeverityError {
		t.Fatalf("SeverityOverride=%v", decision.SeverityOverride)
	}

	if decision.DefaultSeverity != lint.SeverityWarning {
		t.Fatalf("DefaultSeverity=%q", decision.DefaultSeverity)
	}

	if decision.Options.(map[string]any)["first"] != "value" {
		t.Fatalf("Options=%v", decision.Options)
	}
}

// TestEngineCompileStrictAndSoftUnknownSelectors
// covers engine compile strict and soft unknown selectors behavior.
func TestEngineCompileStrictAndSoftUnknownSelectors(t *testing.T) {
	engine := newEngineForTest()
	if err := engine.registerRunners(testRunner{
		spec: lint.RuleSpec{
			ID:      "module_alpha.rule",
			Module:  "module_alpha",
			Message: "rule",
		},
	}); err != nil {
		t.Fatal(err)
	}

	unknown := RunPolicy{
		Entries: []PolicyRuleEntry{{
			Selector: "module_alpha.missing",
			Settings: RuleSettings{Enabled: BoolPtr(false)},
		}},
	}
	if _, err := engine.Compile(unknown); !errors.Is(err, ErrUnknownRuleSelector) {
		t.Fatalf("Compile(strict) error=%v", err)
	}

	unknown.SoftUnknownSelectors = true

	profile, err := engine.Compile(unknown)
	if err != nil {
		t.Fatalf("Compile(soft) error: %v", err)
	}

	if got := profile.Diagnostics(); len(got) != 1 || got[0].Code != codePolicyUnknownSelector {
		t.Fatalf("Diagnostics()=%v", got)
	}

	got := profile.Diagnostics()
	got[0].Message = "mutated"

	if profile.Diagnostics()[0].Message == "mutated" {
		t.Fatal("Diagnostics() returned shared slice")
	}
}

// TestEngineCompileRejectsWhitespaceWithinSelectorTokens checks strict parsing.
func TestEngineCompileRejectsWhitespaceWithinSelectorTokens(t *testing.T) {
	t.Parallel()

	engine := newEngineForTest()
	if err := engine.registerRunners(testRunner{spec: lint.RuleSpec{
		ID: "module_alpha.parse.rule", Module: "module_alpha", Scope: "parse",
		Message: "Rule.",
	}}); err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		"module .*",
		"module. scope.*",
		"module .scope.*",
		"module .rule",
		"module.rule\t.more",
		"module.\u00a0rule",
	} {
		_, err := engine.Compile(RunPolicy{Entries: []PolicyRuleEntry{{Selector: selector}}})
		if !errors.Is(err, ErrInvalidRunPolicy) {
			t.Errorf("Compile(selector=%q) error=%v, want ErrInvalidRunPolicy", selector, err)
		}
	}

	profile, err := engine.Compile(RunPolicy{
		Entries: []PolicyRuleEntry{{
			Selector: "  module_alpha.parse.rule  ",
		}},
	})
	if err != nil || profile == nil {
		t.Fatalf("Compile(outer-trimmed exact selector)=(%v, %v), want profile", profile, err)
	}
}

// TestCompileConfigOverlayCanRestoreStrictMode
// covers compile config overlay can restore strict mode behavior.
func TestCompileConfigOverlayCanRestoreStrictMode(t *testing.T) {
	engine := newEngineForTest()
	if err := engine.registerRunners(testRunner{
		spec: lint.RuleSpec{
			ID:      "module_alpha.rule",
			Module:  "module_alpha",
			Message: "rule",
		},
	}); err != nil {
		t.Fatal(err)
	}

	base := RunPolicyConfig{SoftUnknownSelectors: BoolPtr(true)}
	overlay := RunPolicyConfig{
		SoftUnknownSelectors: BoolPtr(false),
		Rules:                []RunPolicyRuleConfig{{Rule: "module_alpha.missing"}},
	}

	if _, err := engine.CompileConfig(
		base, []RunPolicyConfig{overlay}, nil,
	); !errors.Is(err, ErrUnknownRuleSelector) {
		t.Fatalf("CompileConfig() error=%v", err)
	}

	merged, err := MergeRunPolicyConfig(base, overlay)
	if err != nil {
		t.Fatal(err)
	}

	if merged.SoftUnknownSelectors == nil || *merged.SoftUnknownSelectors {
		t.Fatalf("SoftUnknownSelectors=%v, want false", merged.SoftUnknownSelectors)
	}
}

// TestOrderedPolicyDecisionIsFieldWiseAndSelectorOrderWins
// covers ordered policy decision is field wise and selector order wins behavior.
func TestOrderedPolicyDecisionIsFieldWiseAndSelectorOrderWins(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{
		ID:               "module_alpha.parse.rule",
		Module:           "module_alpha",
		Scope:            "parse",
		ScopeDescription: "Parser",
		Message:          "rule",
		Code:             "ALPHA2001",
		DefaultSeverity:  lint.SeverityWarning,
	}

	if err := engine.registerRunners(testRunner{spec: spec}); err != nil {
		t.Fatal(err)
	}

	policy := RunPolicy{Entries: []PolicyRuleEntry{
		{
			Selector: "*",
			Settings: RuleSettings{
				Enabled: BoolPtr(false),
				Options: map[string]any{"base": true},
			},
		},
		{
			Selector: "module_alpha.*",
			Settings: RuleSettings{Severity: lint.SeverityInfo},
		},
		{
			Selector: "module_alpha.parse.*",
			Settings: RuleSettings{Options: map[string]any{"scope": true}},
		},
		{
			Selector: "ALPHA2001",
			Settings: RuleSettings{Severity: lint.SeverityError},
		},
		{
			Selector: spec.ID,
			Settings: RuleSettings{Enabled: BoolPtr(true)},
		},
		{
			Selector: "*",
			Settings: RuleSettings{Severity: lint.SeverityNotice},
		},
	}}

	profile, err := engine.Compile(policy)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	decision, err := plan.Decision(context.Background(), spec.ID)
	if err != nil {
		t.Fatal(err)
	}

	if !decision.Enabled {
		t.Fatal("later exact selector did not re-enable the rule")
	}

	if decision.SeverityOverride == nil || *decision.SeverityOverride != lint.SeverityNotice {
		t.Fatalf("SeverityOverride=%v", decision.SeverityOverride)
	}

	if !reflect.DeepEqual(decision.Options, map[string]any{"scope": true}) {
		t.Fatalf("Options=%v", decision.Options)
	}
}
