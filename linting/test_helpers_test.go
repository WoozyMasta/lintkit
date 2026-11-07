// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// testRunner adapts a callback to the rule runner contract in tests.
type testRunner struct {
	// spec is the metadata returned by RuleSpec.
	spec lint.RuleSpec

	// run optionally supplies custom behavior for Check.
	run func(ctx context.Context, run *lint.RuleContext, emit lint.DiagnosticEmit) error
}

// RuleSpec returns the fixture metadata.
func (runner testRunner) RuleSpec() lint.RuleSpec { return runner.spec }

// Check delegates to the optional test callback.
func (runner testRunner) Check(ctx context.Context, run *lint.RuleContext, emit lint.DiagnosticEmit) error {
	if runner.run == nil {
		return nil
	}

	return runner.run(ctx, run, emit)
}

// newEngineForTest allocates an empty mutable engine for package tests.
func newEngineForTest() *Engine {
	return newUnpublishedEngine()
}

// mustCompileTestProfile compiles an empty policy or fails the current test.
func mustCompileTestProfile(t *testing.T, engine *Engine) *Profile {
	t.Helper()

	profile, err := engine.Compile(RunPolicy{})
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	return profile
}
