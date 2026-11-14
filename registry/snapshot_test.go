// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package registry

import (
	"context"
	"errors"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestSnapshotFromProviders covers snapshot from providers behavior.
func TestSnapshotFromProviders(t *testing.T) {
	t.Parallel()

	snapshot, err := SnapshotFromProviders(testProvider{})
	if err != nil {
		t.Fatalf("SnapshotFromProviders() error: %v", err)
	}

	if len(snapshot.Rules) != 1 {
		t.Fatalf("len(snapshot.Rules)=%d, want 1", len(snapshot.Rules))
	}

	if snapshot.Rules[0].ID != "test.module.rule" {
		t.Fatalf("snapshot.Rules[0].ID=%q", snapshot.Rules[0].ID)
	}
}

// TestSnapshotFromProvidersMergesModuleDocumentationURL
// covers snapshot from providers merging of module documentation url.
func TestSnapshotFromProvidersMergesModuleDocumentationURL(t *testing.T) {
	t.Parallel()

	for _, order := range []string{"url-first", "url-last"} {
		t.Run(order, func(t *testing.T) {
			t.Parallel()

			documentationProvider, err := lint.NewDiagnosticProvider(
				lint.CodeCatalogConfig{
					Module:                 "module_alpha",
					CodePrefix:             "ALPHA",
					ModuleDocumentationURL: "https://example.com/module",
				},
				[]lint.CodeSpec{{Code: 1, Name: "first-rule", Message: "First rule."}},
				func(int) (lint.Code, lint.Diagnostic) {
					return 1, lint.Diagnostic{}
				},
			)
			if err != nil {
				t.Fatalf("NewDiagnosticProvider(documentation) error: %v", err)
			}

			plainProvider, err := lint.NewDiagnosticProvider(
				lint.CodeCatalogConfig{
					Module:     "module_alpha",
					CodePrefix: "ALPHA",
				},
				[]lint.CodeSpec{{Code: 2, Name: "second-rule", Message: "Second rule."}},
				func(int) (lint.Code, lint.Diagnostic) {
					return 2, lint.Diagnostic{}
				},
			)
			if err != nil {
				t.Fatalf("NewDiagnosticProvider(plain) error: %v", err)
			}

			providers := []lint.Provider{documentationProvider, plainProvider}
			if order == "url-last" {
				providers[0], providers[1] = providers[1], providers[0]
			}

			snapshot, err := SnapshotFromProviders(providers...)
			if err != nil {
				t.Fatalf("SnapshotFromProviders() error: %v", err)
			}

			if len(snapshot.Modules) != 1 ||
				snapshot.Modules[0].DocumentationURL != "https://example.com/module" {
				t.Fatalf("Snapshot().Modules=%+v, want shared module URL", snapshot.Modules)
			}

			if len(snapshot.Rules) != 2 {
				t.Fatalf("Snapshot().Rules=%+v, want both provider rules", snapshot.Rules)
			}
		})
	}
}

// TestSnapshotFromProvidersRejectsNilProvider
// covers snapshot from providers rejection of nil provider.
func TestSnapshotFromProvidersRejectsNilProvider(t *testing.T) {
	t.Parallel()

	_, err := SnapshotFromProviders(nil)
	if !errors.Is(err, lint.ErrNilRuleProvider) {
		t.Fatalf("SnapshotFromProviders(nil provider) error=%v, want ErrNilRuleProvider", err)
	}
}

// testProvider registers one test rule with the registry snapshot helper.
type testProvider struct{}

// Register contributes test module metadata and its runner.
func (testProvider) Register(registrar lint.Registrar) error {
	if err := registrar.RegisterModule(lint.ModuleSpec{ID: "test"}); err != nil {
		return err
	}

	return registrar.RegisterRunners(testRunner{})
}

// testRunner provides stable metadata without producing findings.
type testRunner struct{}

// RuleSpec returns the test rule metadata.
func (testRunner) RuleSpec() lint.RuleSpec {
	return lint.RuleSpec{
		ID:              "test.module.rule",
		Module:          "test",
		Code:            "TEST1001",
		Message:         "test rule",
		DefaultSeverity: lint.SeverityWarning,
	}
}

// Check is a no-op because snapshot creation does not execute rules.
func (testRunner) Check(_ context.Context, _ *lint.RuleContext, _ lint.DiagnosticEmit) error {
	return nil
}
