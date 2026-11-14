// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"errors"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestNewEngineComposesCatalogsAndRunner
// covers new engine composes catalogs and runner behavior.
func TestNewEngineComposesCatalogsAndRunner(t *testing.T) {
	left, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{
			Module:            "parser",
			CodePrefix:        "PARSER",
			ModuleDescription: "Parser diagnostics.",
		},
		[]lint.CodeSpec{{Code: 1001, Name: "native-issue", Message: "issue"}},
		func(value uint32) (lint.Code, lint.Diagnostic) {
			return lint.Code(value), lint.Diagnostic{Message: "native"}
		},
	)
	if err != nil {
		t.Fatalf("left provider: %v", err)
	}

	right, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{Module: "scanner", CodePrefix: "SCAN"},
		[]lint.CodeSpec{{Code: 1001, Name: "native-issue", Message: "issue"}},
		func(value uint32) (lint.Code, lint.Diagnostic) {
			return lint.Code(value), lint.Diagnostic{Message: "native"}
		},
	)
	if err != nil {
		t.Fatalf("right provider: %v", err)
	}

	runner := apiTestRunner{}
	runnerProvider := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterRunners(runner)
	})

	engine, err := NewEngine(left, right, runnerProvider)
	if err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	if got := len(engine.Rules()); got != 3 {
		t.Fatalf("registered rules=%d, want 3", got)
	}

	snapshot := engine.Snapshot()
	if len(snapshot.Modules) != 3 ||
		(snapshot.Modules[0].Description == "" &&
			snapshot.Modules[1].Description == "" &&
			snapshot.Modules[2].Description == "") {
		t.Fatalf("registered modules=%+v", snapshot.Modules)
	}

	if snapshot.Modules[0].ID != "parser" || snapshot.Modules[0].Description != "Parser diagnostics." {
		t.Fatalf("parser module metadata=%+v", snapshot.Modules[0])
	}
}

// TestNewEngineRejectsDuplicateIdentityAtomically
// covers new engine rejection of duplicate identity atomically.
func TestNewEngineRejectsDuplicateIdentityAtomically(t *testing.T) {
	one := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterDiagnostics(lint.RuleSpec{
			ID:      "module.rule-one",
			Module:  "module",
			Code:    "MOD1001",
			Message: "first",
		})
	})
	two := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterRunners(apiTestRunner{spec: lint.RuleSpec{
			ID:      "module.rule-two",
			Module:  "module",
			Code:    "MOD1001",
			Message: "second",
		}})
	})

	engine, err := NewEngine(one, two)
	if !errors.Is(err, ErrDuplicateRuleCode) {
		t.Fatalf("NewEngine() error=%v, want ErrDuplicateRuleCode", err)
	}

	if engine != nil {
		t.Fatalf("failed construction returned engine with %d rules", len(engine.Rules()))
	}
}

// TestNewEngineRejectsTypedNilAndClosesRegistrar
// covers new engine rejection of typed nil and closes registrar.
func TestNewEngineRejectsTypedNilAndClosesRegistrar(t *testing.T) {
	var nilProvider *apiNilProvider

	if engine, err := NewEngine(nilProvider); !errors.Is(err, lint.ErrNilRuleProvider) || engine != nil {
		t.Fatalf("typed nil result engine=%v error=%v", engine, err)
	}

	var retained lint.Registrar

	provider := lint.ProviderFunc(func(registrar lint.Registrar) error {
		retained = registrar

		return registrar.RegisterModule(lint.ModuleSpec{ID: "module"})
	})

	if _, err := NewEngine(provider); err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	if err := retained.RegisterModule(lint.ModuleSpec{ID: "later"}); !errors.Is(err, ErrRegistrarClosed) {
		t.Fatalf("retained registrar error=%v, want ErrRegistrarClosed", err)
	}
}

// TestNewEngineRejectsTypedNilRunner covers new engine rejection of typed nil runner.
func TestNewEngineRejectsTypedNilRunner(t *testing.T) {
	var runner *apiPointerRunner

	provider := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterRunners(runner)
	})

	if engine, err := NewEngine(provider); !errors.Is(err, ErrNilRuleRunner) || engine != nil {
		t.Fatalf("typed nil runner result engine=%v error=%v", engine, err)
	}
}

// TestNewEngineMergesModuleMetadataAndRejectsConflict
// covers new engine merging of module metadata and rejects conflict.
func TestNewEngineMergesModuleMetadataAndRejectsConflict(t *testing.T) {
	first := lint.ProviderFunc(func(registrar lint.Registrar) error {
		if err := registrar.RegisterModule(lint.ModuleSpec{ID: "module", Name: "Module"}); err != nil {
			return err
		}

		return registrar.RegisterDiagnostics(lint.RuleSpec{
			ID: "module.rule-one", Module: "module", Message: "first",
		})
	})

	second := lint.ProviderFunc(func(registrar lint.Registrar) error {
		if err := registrar.RegisterModule(lint.ModuleSpec{ID: "module", Description: "Shared module."}); err != nil {
			return err
		}

		return registrar.RegisterDiagnostics(lint.RuleSpec{
			ID: "module.rule-two", Module: "module", Message: "second",
		})
	})

	engine, err := NewEngine(first, second)
	if err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	if got := engine.Snapshot().Modules[0]; got.Name != "Module" || got.Description != "Shared module." {
		t.Fatalf("merged module=%+v", got)
	}

	conflict := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterModule(lint.ModuleSpec{ID: "module", Name: "Other"})
	})
	if _, err := NewEngine(first, conflict); !errors.Is(err, ErrConflictingModuleSpec) {
		t.Fatalf("conflicting module error=%v, want ErrConflictingModuleSpec", err)
	}
}

// apiNilProvider is a pointer-only provider used to test typed nil handling.
type apiNilProvider struct{}

// Register is a no-op for the typed nil provider test fixture.
func (*apiNilProvider) Register(lint.Registrar) error {
	return nil
}

// apiTestRunner is a configurable rule runner for engine tests.
type apiTestRunner struct {
	// spec overrides the default test rule when populated.
	spec lint.RuleSpec
}

// apiPointerRunner is a pointer-only runner used to test typed nil handling.
type apiPointerRunner struct{}

// RuleSpec returns empty metadata for the typed nil runner test fixture.
func (*apiPointerRunner) RuleSpec() lint.RuleSpec {
	return lint.RuleSpec{}
}

// Check is a no-op for the typed nil runner test fixture.
func (*apiPointerRunner) Check(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
	return nil
}

// RuleSpec returns configured metadata or a stable default rule.
func (runner apiTestRunner) RuleSpec() lint.RuleSpec {
	if runner.spec.ID == "" {
		return lint.RuleSpec{
			ID:      "runner.rule",
			Module:  "runner",
			Message: "runner rule",
		}
	}

	return runner.spec
}

// Check is a no-op because the engine API test only inspects registration.
func (apiTestRunner) Check(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
	return nil
}
