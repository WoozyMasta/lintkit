// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestParseRuleSelectorRequiresCanonicalTokens rejects trimmed token segments.
func TestParseRuleSelectorRequiresCanonicalTokens(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"module .*",
		"module. scope.*",
		"module .scope.*",
		"module .rule",
		"module.rule\t.more",
		"module.\u00a0rule",
	} {
		if _, err := parseRuleSelector(value); err == nil {
			t.Errorf("parseRuleSelector(%q) error=nil, want invalid selector", value)
		}
	}

	for _, value := range []string{
		" module_alpha.parse.rule ",
		"module_alpha.*",
		"module_alpha.parse.*",
	} {
		if _, err := parseRuleSelector(value); err != nil {
			t.Errorf("parseRuleSelector(%q) error=%v, want valid selector", value, err)
		}
	}
}

// TestNumericOnlyPublicCodeSelectorPreservesText checks compile and runtime.
func TestNumericOnlyPublicCodeSelectorPreservesText(t *testing.T) {
	t.Parallel()

	selector, err := CodeSelector(" 0007 ")
	if err != nil {
		t.Fatalf("CodeSelector() error: %v", err)
	}

	if selector != "0007" {
		t.Fatalf("CodeSelector()=%q, want original numeric token", selector)
	}

	provider, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{Module: "module_alpha", CodePrefix: "ALPHA"},
		[]lint.CodeSpec{{
			Code: 7, Name: "numeric-rule", PublicCode: "0007", Message: "Numeric rule.",
		}},
		func(int) (lint.Code, lint.Diagnostic) {
			return 7, lint.Diagnostic{Message: "found"}
		},
	)
	if err != nil {
		t.Fatalf("NewDiagnosticProvider() error: %v", err)
	}

	engine, err := NewEngine(provider)
	if err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	profile, err := engine.Compile(RunPolicy{Entries: []PolicyRuleEntry{{
		Selector: selector,
		Settings: RuleSettings{Severity: lint.SeverityError},
	}}})
	if err != nil {
		t.Fatalf("Compile(numeric selector) error: %v", err)
	}

	ctx := context.Background()

	plan, err := profile.Prepare(ctx, lint.Target{Path: "input.cfg"}, RunOptions{})
	if err != nil {
		t.Fatalf("Prepare() error: %v", err)
	}

	result, err := plan.Run(ctx, RunInput{Findings: []lint.Diagnostic{{
		RuleID:  "module_alpha.numeric-rule",
		Message: "found",
	}}})
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	if len(result.Diagnostics) != 1 ||
		result.Diagnostics[0].Code != "0007" ||
		result.Diagnostics[0].Severity != lint.SeverityError {
		t.Fatalf("Run() diagnostics=%+v, want code 0007 with error severity", result.Diagnostics)
	}
}

// FuzzPolicySelector checks selector parsing across arbitrary input strings.
func FuzzPolicySelector(f *testing.F) {
	for _, seed := range []string{
		"*",
		"module_alpha.*",
		"module_alpha.parse.*",
		"module_alpha.parse.rule",
		"ALPHA2001",
		" ",
		"module_alpha..*",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		selector, err := parseRuleSelector(raw)
		if err != nil {
			return
		}

		parsedAgain, err := parseRuleSelector(selector.raw)
		if err != nil {
			t.Fatalf("parse normalized selector %q: %v", selector.raw, err)
		}

		if parsedAgain != selector {
			t.Fatalf("parseRuleSelector(%q)=%+v, second parse=%+v", raw, selector, parsedAgain)
		}
	})
}
