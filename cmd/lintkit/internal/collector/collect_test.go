// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package collector

import (
	"context"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestDetectProviderImportPaths covers detect provider import paths behavior.
func TestDetectProviderImportPaths(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	providerDir := filepath.Join(root, "provider")

	if err := os.MkdirAll(providerDir, 0o750); err != nil {
		t.Fatal(err)
	}

	contents := `package provider

type Provider struct{}

func NewLintProvider() (Provider, error) { return Provider{}, nil }
func (Provider) NewLintProvider() (Provider, error) { return Provider{}, nil }
func NewLintProviderWithArgs(int) (Provider, error) { return Provider{}, nil }
`
	providerPath := filepath.Join(providerDir, "provider.go")

	if err := os.WriteFile(providerPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := detectProviderImportPaths(context.Background(), []listedPackage{{
		ImportPath: "example.com/provider",
		Dir:        providerDir,
		GoFiles:    []string{"provider.go"},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0] != "example.com/provider" {
		t.Fatalf("detectProviderImportPaths()=%v, want provider candidate", got)
	}
}

// TestDetectProviderImportPathsChecksCgoFilesAndParseErrors
// covers detect provider import paths checks for cgo files and parse errors.
func TestDetectProviderImportPathsChecksCgoFilesAndParseErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(root, "provider.go"),
		[]byte("package provider\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		filepath.Join(root, "provider_cgo.go"),
		[]byte(`package provider
import "C"
func NewLintProvider() (any, error) { return nil, nil }
`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	got, err := detectProviderImportPaths(context.Background(), []listedPackage{{
		ImportPath: "example.com/provider",
		Dir:        root,
		CgoFiles:   []string{"provider_cgo.go"},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(got, []string{"example.com/provider"}) {
		t.Fatalf("detectProviderImportPaths()=%v, want cgo provider", got)
	}

	if err := os.WriteFile(
		filepath.Join(root, "broken.go"),
		[]byte("package provider\nfunc ("),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	_, err = detectProviderImportPaths(context.Background(), []listedPackage{{
		ImportPath: "example.com/provider",
		Dir:        root,
		GoFiles:    []string{"broken.go"},
	}})
	if err == nil || !strings.Contains(err.Error(), "example.com/provider") ||
		!strings.Contains(err.Error(), "broken.go") {
		t.Fatalf("detectProviderImportPaths(parse error)=%v, want package and file context", err)
	}
}

// TestResolvePackagesRequiresGoModuleForDiscovery checks discovery prerequisites.
func TestResolvePackagesRequiresGoModuleForDiscovery(t *testing.T) {
	t.Parallel()

	_, err := ResolvePackages(t.TempDir(), nil)
	if err == nil {
		t.Fatal("ResolvePackages() error=nil, want missing module error")
	}
}

// TestResolvePackagesWithModulesSkipsDiscovery checks explicit package selection.
func TestResolvePackagesWithModulesSkipsDiscovery(t *testing.T) {
	t.Parallel()

	packages, err := ResolvePackages(t.TempDir(), []string{
		"github.com/example/a",
		"github.com/example/a",
		"github.com/example/b",
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Join(packages, ",") != "github.com/example/a,github.com/example/b" {
		t.Fatalf("ResolvePackages(modules)=%v, want sorted unique values", packages)
	}
}

// TestBuildCollectorProgramQuotesImportsAndUsesFactory checks generated imports and factory calls.
func TestBuildCollectorProgramQuotesImportsAndUsesFactory(t *testing.T) {
	t.Parallel()

	program, err := BuildCollectorProgram([]string{"example.com/provider/path", "example.com/other"})
	if err != nil {
		t.Fatal(err)
	}

	text := string(program)
	for _, expected := range []string{
		`provider_0 "example.com/provider/path"`,
		"provider_0.NewLintProvider()",
		"provider_1.NewLintProvider()",
		"registry.SnapshotFromProviders(providers...)",
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("generated collector missing %q:\n%s", expected, text)
		}
	}

	if strings.Contains(text, "RegisterRules") || strings.Contains(text, "reflect.") {
		t.Fatalf("generated collector contains legacy provider handling:\n%s", text)
	}
}

// TestBuildCollectorProgramQuotesFailureMessage
// covers construction of collector program quotes failure message.
func TestBuildCollectorProgramQuotesFailureMessage(t *testing.T) {
	program, err := BuildCollectorProgram([]string{`example.com/provider"slash\path`})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parser.ParseFile(
		token.NewFileSet(), "collector.go", program, parser.AllErrors,
	); err != nil {
		t.Fatalf("generated collector source is invalid: %v", err)
	}
}

// TestFilterSnapshot checks rule order, module selection and empty matches.
func TestFilterSnapshot(t *testing.T) {
	t.Parallel()

	snapshot := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{
			{ID: "a", Name: "First"},
			{ID: "b", Name: "Second"},
			{ID: "c", Name: "Third"},
		},
		Rules: []lint.RuleSpec{
			{Module: "a", Scope: "parse"},
			{Module: "a", Scope: "validate"},
			{Module: "b", Scope: "other"},
			{Module: "c", Scope: "parse"},
		},
	}

	if got := filterSnapshot(snapshot, nil); !reflect.DeepEqual(got, snapshot) {
		t.Fatalf("unfiltered snapshot = %+v", got)
	}

	if got := filterSnapshot(snapshot, []string{"missing"}); len(got.Rules)+len(got.Modules) != 0 {
		t.Fatalf("unexpected matches = %+v", got)
	}

	want := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{snapshot.Modules[0], snapshot.Modules[2]},
		Rules:   []lint.RuleSpec{snapshot.Rules[0], snapshot.Rules[1], snapshot.Rules[3]},
	}
	if got := filterSnapshot(snapshot, []string{"parse", "validate"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("filtered snapshot = %+v, want %+v", got, want)
	}
}

// TestNormalizeOptionsScopeTokens covers normalization of options scope tokens.
func TestNormalizeOptionsScopeTokens(t *testing.T) {
	t.Parallel()

	options, err := normalizeOptions(Options{
		WorkDir: ".",
		Scopes:  []string{" parse ", "validate", "parse"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if strings.Join(options.Scopes, ",") != "parse,validate" {
		t.Fatalf("normalized scopes=%v, want [parse validate]", options.Scopes)
	}
}

// TestRunCollectorCancellationCleansGeneratedSource
// covers run collector cancellation cleans generated source behavior.
func TestRunCollectorCancellationCleansGeneratedSource(t *testing.T) {
	t.Parallel()

	collectorDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := RunCollector(
		ctx,
		t.TempDir(),
		collectorDir,
		false,
		nil,
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RunCollector(canceled) error=%v, want context.Canceled", err)
	}

	entries, err := os.ReadDir(collectorDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Fatalf("collector temp dir has %d entries after cancellation", len(entries))
	}
}

// TestCollectSnapshotProviderFactory checks collection, filtering, and factory failures.
func TestCollectSnapshotProviderFactory(t *testing.T) {
	if testing.Short() {
		t.Skip("collector executes a generated Go program")
	}

	// This fixture is an independent consumer, not a member of the parent workspace.
	t.Setenv("GOWORK", "off")

	root := t.TempDir()

	moduleRoot, err := lintkitModuleRoot()
	if err != nil {
		t.Fatal(err)
	}

	pathrulesRoot := filepath.Join(filepath.Dir(moduleRoot), "pathrules")

	goMod := `module example.com/fixture

go 1.25.0

require github.com/woozymasta/lintkit v0.0.0

replace github.com/woozymasta/lintkit => ` + filepath.ToSlash(moduleRoot) + "\n"
	if _, err := os.Stat(filepath.Join(pathrulesRoot, "go.mod")); err == nil {
		goMod += "replace github.com/woozymasta/pathrules => " + filepath.ToSlash(pathrulesRoot) + "\n"
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat pathrules module: %v", err)
	}

	writeFixtureFile(t, filepath.Join(root, "go.mod"), goMod)
	copyFixtureFile(t, filepath.Join(moduleRoot, "go.sum"), filepath.Join(root, "go.sum"))

	// Expose rule metadata and a runner that must not execute during collection.
	writeFixtureFile(t, filepath.Join(root, "provider", "provider.go"), `package provider

import (
	"context"

	"github.com/woozymasta/lintkit/lint"
)

type nativeDiagnostic struct{}
type forbiddenRunner struct{}

func (forbiddenRunner) RuleSpec() lint.RuleSpec {
	return lint.RuleSpec{
		ID:               "fixture.validate.runner",
		Module:           "fixture",
		Scope:            "validate",
		ScopeDescription: "Validation diagnostics.",
		Message:          "runner must not execute",
		References:       []lint.Reference{{URL: "https://example.com/runner"}},
	}
}

func (forbiddenRunner) Check(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
	panic("collector executed a rule")
}

func NewLintProvider() (lint.Provider, error) {
	parser, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{
			Module:            "fixture",
			CodePrefix:        "FIX",
			ModuleName:        "Fixture module",
			ModuleDescription: "Fixture provider metadata.",
			ModuleDocumentationURL: "https://example.com/fixture",
			FileKinds:         []lint.FileKind{"cfg"},
		},
		[]lint.CodeSpec{
			{
				Code:             7,
				Name:             "bad-input",
				Message:          "bad input",
				Scope:            "parse",
				ScopeDescription: "Parser diagnostics.",
				Description:      "First provider.",
				References: []lint.Reference{
					{ID: "language.basics"},
					{URL: "https://example.com/fixture/bad-input", Title: "Rule reference"},
				},
			},
		},
		func(nativeDiagnostic) (lint.Code, lint.Diagnostic) { panic("conversion must not run") },
	)
	if err != nil {
		return nil, err
	}

	validator, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{
			Module:     "fixture",
			CodePrefix: "ALT",
			FileKinds:  []lint.FileKind{"cfg"},
		},
		[]lint.CodeSpec{
			{
				Code:             7,
				Name:             "other-input",
				Message:          "other input",
				Scope:            "parse",
				ScopeDescription: "Parser diagnostics.",
				Description:      "Second provider.",
			},
		},
		func(nativeDiagnostic) (lint.Code, lint.Diagnostic) { panic("conversion must not run") },
	)
	if err != nil {
		return nil, err
	}

	runner := lint.ProviderFunc(func(registrar lint.Registrar) error {
		return registrar.RegisterRunners(forbiddenRunner{})
	})
	return lint.ComposeProviders(parser, validator, runner), nil
}
`)

	snapshot, err := CollectSnapshot(context.Background(), Options{
		WorkDir: root,
		Modules: []string{"example.com/fixture/provider"},
	})
	if err != nil {
		t.Fatalf("CollectSnapshot() error: %v", err)
	}

	if len(snapshot.Modules) != 1 ||
		snapshot.Modules[0].ID != "fixture" ||
		snapshot.Modules[0].Name != "Fixture module" ||
		snapshot.Modules[0].Description != "Fixture provider metadata." ||
		snapshot.Modules[0].DocumentationURL != "https://example.com/fixture" {
		t.Fatalf("snapshot modules=%+v", snapshot.Modules)
	}

	if len(snapshot.Rules) != 3 ||
		snapshot.Rules[0].ID != "fixture.parse.bad-input" ||
		snapshot.Rules[1].ID != "fixture.parse.other-input" ||
		snapshot.Rules[2].ID != "fixture.validate.runner" {
		t.Fatalf("snapshot rules=%+v", snapshot.Rules)
	}

	if got := snapshot.Rules[0].References; len(got) != 2 ||
		got[0].ID != "language.basics" || got[1].URL != "https://example.com/fixture/bad-input" {
		t.Fatalf("catalog references=%+v", got)
	}

	if got := snapshot.Rules[2].References; len(got) != 1 || got[0].URL != "https://example.com/runner" {
		t.Fatalf("runner references=%+v", got)
	}

	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}

	if !json.Valid(encoded) {
		t.Fatalf("snapshot JSON is invalid: %s", encoded)
	}

	autoSnapshot, err := CollectSnapshot(context.Background(), Options{WorkDir: root})
	if err != nil {
		t.Fatalf("CollectSnapshot() with discovery: %v", err)
	}

	if !reflect.DeepEqual(snapshot, autoSnapshot) {
		t.Fatalf("snapshots differ:\nexplicit=%+v\ndiscovered=%+v", snapshot, autoSnapshot)
	}

	filtered, err := CollectSnapshot(context.Background(), Options{
		WorkDir: root,
		Modules: []string{"example.com/fixture/provider"},
		Scopes:  []string{"validate"},
	})
	if err != nil {
		t.Fatalf("scope-filtered CollectSnapshot() error: %v", err)
	}

	if len(filtered.Rules) != 1 || filtered.Rules[0].ID != "fixture.validate.runner" {
		t.Fatalf("scope-filtered snapshot rules=%+v", filtered.Rules)
	}

	// Exercise errors from factories and provider validation without changing the fixture module.
	for _, fixture := range []struct {
		name string // Subpackage name used by the generated import.
		body string // Go source for the provider package.
		want string // Error text expected from collection.
	}{
		{
			name: "factoryerror",
			body: `package factoryerror

import (
	"errors"

	"github.com/woozymasta/lintkit/lint"
)

func NewLintProvider() (lint.Provider, error) {
	return nil, errors.New("factory failure")
}
`,
			want: "factory failure",
		},
		{
			name: "typednil",
			body: `package typednil

import "github.com/woozymasta/lintkit/lint"

type provider struct{}

func (*provider) Register(lint.Registrar) error {
	return nil
}

func NewLintProvider() (lint.Provider, error) {
	var value *provider
	return value, nil
}
`,
			want: "rule provider is nil",
		},
		{
			name: "duplicate",
			body: `package duplicate

import "github.com/woozymasta/lintkit/lint"

func NewLintProvider() (lint.Provider, error) {
	provider, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{
			Module:     "duplicate",
			CodePrefix: "DUP",
		},
		[]lint.CodeSpec{
			{
				Code:    1,
				Name:    "same",
				Message: "same",
			},
		},
		func(string) (lint.Code, lint.Diagnostic) {
			return 1, lint.Diagnostic{Message: "same"}
		},
	)
	if err != nil {
		return nil, err
	}

	return lint.ComposeProviders(provider, provider), nil
}
`,
			want: "duplicate rule id",
		},
		{
			name: "malformed",
			body: `package malformed

import "github.com/woozymasta/lintkit/lint"

func NewLintProvider(string) (lint.Provider, error) {
	return nil, nil
}
`,
			want: "not enough arguments",
		},
	} {
		writeFixtureFile(t, filepath.Join(root, fixture.name, "provider.go"), fixture.body)

		_, err := CollectSnapshot(context.Background(), Options{
			WorkDir: root,
			Modules: []string{"example.com/fixture/" + fixture.name},
		})
		if err == nil || !strings.Contains(err.Error(), fixture.want) {
			t.Errorf("CollectSnapshot(%s) error=%v, want containing %q", fixture.name, err, fixture.want)
		}
	}

	discovered, err := resolvePackages(context.Background(), root, nil)
	if err != nil {
		t.Fatalf("resolve discovered fixture packages: %v", err)
	}

	if !slices.Contains(discovered, "example.com/fixture/provider") ||
		slices.Contains(discovered, "example.com/fixture/malformed") {
		t.Fatalf("discovered packages=%v, want valid factory and no malformed factory", discovered)
	}
}

// writeFixtureFile creates a fixture's parent directory and writes its contents.
func writeFixtureFile(t *testing.T, path string, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

// lintkitModuleRoot resolves the lintkit module from the test source location.
func lintkitModuleRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("resolve collector test source path")
	}

	moduleRoot, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
	if err != nil {
		return "", err
	}

	return filepath.Clean(moduleRoot), nil
}

// copyFixtureFile copies a fixture file without changing its contents.
func copyFixtureFile(t *testing.T, source string, destination string) {
	t.Helper()

	input, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := input.Close(); err != nil {
			t.Errorf("Close() error: %v", err)
		}
	})

	contents, err := io.ReadAll(input)
	if err != nil {
		t.Fatal(err)
	}

	writeFixtureFile(t, destination, string(contents))
}
