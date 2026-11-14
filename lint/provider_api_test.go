// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"context"
	"errors"
	"testing"
)

// nativeTestDiagnostic is the source value converted by provider API tests.
type nativeTestDiagnostic struct {
	code    Code
	message string
}

// apiCaptureRegistrar records registrations made by provider API tests.
type apiCaptureRegistrar struct {
	modules     []ModuleSpec
	diagnostics []RuleSpec
	runners     []RuleRunner
}

// RegisterModule captures module metadata registered by the provider.
func (registrar *apiCaptureRegistrar) RegisterModule(spec ModuleSpec) error {
	registrar.modules = append(registrar.modules, spec)

	return nil
}

// RegisterDiagnostics captures rule metadata registered by the provider.
func (registrar *apiCaptureRegistrar) RegisterDiagnostics(specs ...RuleSpec) error {
	registrar.diagnostics = append(registrar.diagnostics, specs...)

	return nil
}

// RegisterRunners captures executable rules registered by the provider.
func (registrar *apiCaptureRegistrar) RegisterRunners(runners ...RuleRunner) error {
	registrar.runners = append(registrar.runners, runners...)

	return nil
}

// TestDiagnosticProviderRegistersMetadataAndConvertsNativeItems
// covers diagnostic provider registration of metadata and converts native items.
func TestDiagnosticProviderRegistersMetadataAndConvertsNativeItems(t *testing.T) {
	provider, err := NewDiagnosticProvider(
		CodeCatalogConfig{
			Module:                 "parser",
			CodePrefix:             "PARSER",
			ModuleDescription:      "Native parser diagnostics.",
			ModuleDocumentationURL: "https://example.com/parser",
			ScopeDescriptions: map[string]string{
				"parse": "Parser findings.",
			},
		},
		[]CodeSpec{{
			Code:       1001,
			Name:       "unexpected-token",
			Scope:      "parse",
			Severity:   SeverityWarning,
			Message:    "unexpected token",
			References: []Reference{{ID: "language.basics"}},
		}},
		func(item nativeTestDiagnostic) (Code, Diagnostic) {
			return item.code, Diagnostic{Message: item.message}
		},
	)
	if err != nil {
		t.Fatalf("NewDiagnosticProvider() error: %v", err)
	}

	var registrar apiCaptureRegistrar

	if err := provider.Register(&registrar); err != nil {
		t.Fatalf("Register() error: %v", err)
	}

	if len(registrar.modules) != 1 ||
		registrar.modules[0].Description != "Native parser diagnostics." ||
		registrar.modules[0].DocumentationURL != "https://example.com/parser" {
		t.Fatalf("registered modules=%+v", registrar.modules)
	}

	if len(registrar.diagnostics) != 1 ||
		len(registrar.runners) != 0 {
		t.Fatalf(
			"registered diagnostics=%d runners=%d",
			len(registrar.diagnostics), len(registrar.runners),
		)
	}

	if len(registrar.diagnostics[0].References) != 1 ||
		registrar.diagnostics[0].References[0].ID != "language.basics" {
		t.Fatalf("registered references=%+v", registrar.diagnostics[0].References)
	}

	got, err := provider.Convert(context.Background(), []nativeTestDiagnostic{
		{code: 1001, message: "native message"},
	})
	if err != nil {
		t.Fatalf("Convert() error: %v", err)
	}

	if len(got) != 1 || got[0].RuleID != "parser.parse.unexpected-token" || got[0].Code != "PARSER1001" {
		t.Fatalf("Convert()=%+v", got)
	}

	if got[0].Message != "native message" {
		t.Fatalf("message=%q, want native message", got[0].Message)
	}
}

// TestDiagnosticProviderRejectsUnknownAndForgedIdentity
// covers diagnostic provider rejection of unknown and forged identity.
func TestDiagnosticProviderRejectsUnknownAndForgedIdentity(t *testing.T) {
	provider := newTestDiagnosticProvider(t)

	_, err := provider.Convert(context.Background(), []nativeTestDiagnostic{{code: 9999}})
	if !errors.Is(err, ErrUnknownCodeCatalogCode) {
		t.Fatalf("unknown code error=%v, want ErrUnknownCodeCatalogCode", err)
	}

	provider.convert = func(nativeTestDiagnostic) (Code, Diagnostic) {
		return 1001, Diagnostic{RuleID: "parser.other.rule"}
	}
	_, err = provider.Convert(context.Background(), []nativeTestDiagnostic{{code: 1001}})

	if !errors.Is(err, ErrInvalidDiagnosticIdentity) {
		t.Fatalf("forged identity error=%v, want ErrInvalidDiagnosticIdentity", err)
	}
}

// TestDiagnosticProviderChecksCancellationDuringConversion
// covers diagnostic provider checks for cancellation during conversion.
func TestDiagnosticProviderChecksCancellationDuringConversion(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	provider, err := NewDiagnosticProvider(
		CodeCatalogConfig{Module: "parser", CodePrefix: "PARSER"},
		[]CodeSpec{{Code: 1001, Name: "issue", Message: "issue"}},
		func(item int) (Code, Diagnostic) {
			if item == 1 {
				cancel()
			}

			return 1001, Diagnostic{Message: "issue"}
		},
	)
	if err != nil {
		t.Fatalf("NewDiagnosticProvider() error: %v", err)
	}

	got, err := provider.Convert(ctx, []int{1, 2})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Convert() error=%v, want context.Canceled", err)
	}

	if got != nil {
		t.Fatalf("Convert() returned partial findings: %+v", got)
	}
}

// TestDiagnosticProviderChecksCancellationAfterLastConversion
// covers diagnostic provider checks for cancellation after last conversion.
func TestDiagnosticProviderChecksCancellationAfterLastConversion(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	provider, err := NewDiagnosticProvider(
		CodeCatalogConfig{Module: "parser", CodePrefix: "PARSER"},
		[]CodeSpec{{Code: 1001, Name: "issue", Message: "issue"}},
		func(int) (Code, Diagnostic) {
			cancel()

			return 1001, Diagnostic{Message: "issue"}
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err := provider.Convert(ctx, []int{1})
	if !errors.Is(err, context.Canceled) || got != nil {
		t.Fatalf("Convert()=(%v, %v), want canceled and no partial result", got, err)
	}
}

// TestCodeCatalogUsesStableIdentityAndDetachedOptions
// covers code catalog use of stable identity and detached options.
func TestCodeCatalogUsesStableIdentityAndDetachedOptions(t *testing.T) {
	options := map[string]any{"nested": []any{"before"}}
	fileKinds := []FileKind{"source.cfg"}
	rows := []CodeSpec{{
		Code:       1001,
		Name:       "same-rule",
		Message:    "old wording",
		Options:    options,
		FileKinds:  fileKinds,
		PublicCode: "CUSTOM1001",
	}}
	config := CodeCatalogConfig{
		Module:     "parser",
		CodePrefix: "PARSER",
		FileKinds:  []FileKind{"default.cfg"},
	}

	catalog, err := NewCodeCatalog(config, rows)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	options["nested"].([]any)[0] = "mutated input"
	fileKinds[0] = "mutated.cfg"
	rows[0].Message = "mutated input"
	config.FileKinds[0] = "mutated.cfg"

	rule, ok := catalog.Rule(1001)
	if !ok {
		t.Fatal("Rule(1001) not found")
	}

	if rule.ID != "parser.same-rule" ||
		rule.Message != "old wording" ||
		rule.Code != "CUSTOM1001" {
		t.Fatalf("stored rule=%+v", rule)
	}

	if len(rule.FileKinds) != 1 ||
		rule.FileKinds[0] != "source.cfg" {
		t.Fatalf("stored file kinds=%v", rule.FileKinds)
	}

	nested := rule.DefaultOptions.(map[string]any)["nested"].([]any)
	nested[0] = "mutated output"
	again, ok := catalog.Rule(1001)

	if !ok || again.DefaultOptions.(map[string]any)["nested"].([]any)[0] != "before" {
		t.Fatalf("catalog options changed through returned rule: %+v", again.DefaultOptions)
	}

	changedMessage, err := NewCodeCatalog(
		CodeCatalogConfig{
			Module:     "parser",
			CodePrefix: "PARSER",
		},
		[]CodeSpec{{
			Code:    1001,
			Name:    "same-rule",
			Message: "new wording",
		}},
	)
	if err != nil {
		t.Fatalf("NewCodeCatalog(changed message) error: %v", err)
	}

	if got, _ := changedMessage.RuleID(1001); got != rule.ID {
		t.Fatalf("message changed identity to %q", got)
	}
}

// TestCodeCatalogRejectsNormalizedScopeDuplicates
// covers code catalog rejection of normalized scope duplicates.
func TestCodeCatalogRejectsNormalizedScopeDuplicates(t *testing.T) {
	paddedScope := " parse "
	_, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "parser",
		CodePrefix: "PARSER",
		ScopeDescriptions: map[string]string{
			"parse":     "First.",
			paddedScope: "Second.",
		},
	}, nil)

	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("NewCodeCatalog() error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestCloneOptionsRejectsUnsupportedValuesAndCycles
// covers cloning of options rejects unsupported values and cycles.
func TestCloneOptionsRejectsUnsupportedValuesAndCycles(t *testing.T) {
	if _, err := CloneOptions(map[string]any{"bad": make(chan int)}); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("CloneOptions(unsupported) error=%v, want ErrInvalidOptions", err)
	}

	cycle := map[string]any{}
	cycle["self"] = cycle

	if _, err := CloneOptions(cycle); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("CloneOptions(cycle) error=%v, want ErrInvalidOptions", err)
	}
}

// newTestDiagnosticProvider builds a diagnostic provider for API tests.
func newTestDiagnosticProvider(t *testing.T) *DiagnosticProvider[nativeTestDiagnostic] {
	t.Helper()

	provider, err := NewDiagnosticProvider(
		CodeCatalogConfig{Module: "parser", CodePrefix: "PARSER"},
		[]CodeSpec{{Code: 1001, Name: "issue", Message: "issue"}},
		func(item nativeTestDiagnostic) (Code, Diagnostic) {
			return item.code, Diagnostic{Message: item.message}
		},
	)
	if err != nil {
		t.Fatalf("NewDiagnosticProvider() error: %v", err)
	}

	return provider
}
