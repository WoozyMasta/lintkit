// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting_test

import (
	"context"
	"fmt"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// nativeFinding is an analyzer result converted by the package example.
type nativeFinding struct {
	// message is the user-facing text returned by the analyzer.
	message string
}

// exampleRunner emits one finding when its required input is present.
type exampleRunner struct{}

// RuleSpec returns the rule metadata used by ExamplePreparedRun.
func (exampleRunner) RuleSpec() lint.RuleSpec {
	return lint.RuleSpec{
		ID:               "example.validate.runner",
		Module:           "example",
		Scope:            "validate",
		ScopeDescription: "Validation diagnostics.",
		Message:          "runner finding",
		DefaultSeverity:  lint.SeverityWarning,
		DefaultOptions:   map[string]any{"enabled": true},
	}
}

// Check emits a finding when the example's prepared input is available.
func (exampleRunner) Check(_ context.Context, rule *lint.RuleContext, emit lint.DiagnosticEmit) error {
	if rule.Options.(map[string]any)["enabled"] == true && rule.Values["loaded"] == true {
		emit(lint.Diagnostic{Message: "runner finding"})
	}

	return nil
}

// ExamplePreparedRun demonstrates prepared run usage.
func ExamplePreparedRun() {
	native, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{Module: "example", CodePrefix: "EX"},
		[]lint.CodeSpec{{
			Code:             1,
			Name:             "native",
			Scope:            "parse",
			ScopeDescription: "Parser diagnostics.",
			Message:          "native finding",
		}},
		func(item nativeFinding) (lint.Code, lint.Diagnostic) {
			return 1, lint.Diagnostic{Message: item.message, Severity: lint.SeverityWarning}
		},
	)
	if err != nil {
		panic(err)
	}

	runners := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterRunners(exampleRunner{})
	})

	engine, err := linting.NewEngine(native, runners)
	if err != nil {
		panic(err)
	}

	profile, err := engine.Compile(linting.RunPolicy{Entries: []linting.PolicyRuleEntry{{
		Selector: "example.parse.native",
		Settings: linting.RuleSettings{Severity: lint.SeverityError},
	}}})
	if err != nil {
		panic(err)
	}

	findings, err := native.Convert(
		context.Background(), []nativeFinding{{message: "native finding"}},
	)
	if err != nil {
		panic(err)
	}

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "input.cfg", Kind: "cfg"}, linting.RunOptions{
			Suppressions: lint.SuppressionSetFunc(func(ruleID string, _ string, _, _ lint.Position) bool {
				return ruleID == "example.validate.runner"
			}),
		},
	)
	if err != nil {
		panic(err)
	}

	result, err := plan.Run(context.Background(), linting.RunInput{
		Findings: findings,
		Values:   map[string]any{"loaded": true},
	})
	if err != nil {
		panic(err)
	}

	failed, err := profile.ShouldFail(result)
	if err != nil {
		panic(err)
	}

	fmt.Printf(
		"%d diagnostic, %d suppressed, failed=%t\n",
		len(result.Diagnostics), len(result.Suppressed), failed,
	)

	// Output: 1 diagnostic, 1 suppressed, failed=true
}
