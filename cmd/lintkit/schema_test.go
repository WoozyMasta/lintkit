// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/lintkit/linting"
)

// TestRunSchemaDefaultSelectorAll covers run schema default selector all behavior.
func TestRunSchemaDefaultSelectorAll(t *testing.T) {
	t.Parallel()

	input := testSnapshotJSONTwoModules(t)

	var stdout bytes.Buffer

	exitCode := runWithIO(
		[]string{"schema", "-", "-"},
		bytes.NewReader(input),
		&stdout,
		bytes.NewBuffer(nil),
	)
	if exitCode != 0 {
		t.Fatalf("runWithIO(schema default) exit=%d", exitCode)
	}

	enum := readSelectorEnumFromSchemaJSON(t, stdout.Bytes())
	assertContains(t, enum, "*")
	assertContains(t, enum, "module_alpha.*")
	assertContains(t, enum, "module_beta.*")
	assertContains(t, enum, "module_alpha.parse.*")
	assertContains(t, enum, "module_beta.validate.*")
	assertContains(t, enum, "module_alpha.parse.trailing-comma")
	assertContains(t, enum, "module_beta.validate.rule")
	assertContains(t, enum, "RVCFG2020")
	assertContains(t, enum, "RVMAT1001")

	text := stdout.String()
	if !strings.Contains(text, "SoftUnknownSelectors enables soft mode for unknown selectors.") {
		t.Fatalf("expected Go comment-based schema description, got: %q", text)
	}
}

// TestRunSchemaSelectorNonePriority covers run schema selector none priority behavior.
func TestRunSchemaSelectorNonePriority(t *testing.T) {
	t.Parallel()

	input := testSnapshotJSONTwoModules(t)

	var stdout bytes.Buffer

	exitCode := runWithIO(
		[]string{"schema", "-", "-", "--selector", "all", "--selector", "none", "--selector", "id"},
		bytes.NewReader(input),
		&stdout,
		bytes.NewBuffer(nil),
	)
	if exitCode != 0 {
		t.Fatalf("runWithIO(schema none priority) exit=%d", exitCode)
	}

	if hasSelectorEnumInSchemaJSON(t, stdout.Bytes()) {
		t.Fatal("expected selector enum to be disabled when --selector none is set")
	}
}

// TestRunSchemaSelectorExplicitAllEquivalence
// covers run schema selector explicit all equivalence behavior.
func TestRunSchemaSelectorExplicitAllEquivalence(t *testing.T) {
	t.Parallel()

	input := testSnapshotJSONTwoModules(t)

	var stdout bytes.Buffer

	exitCode := runWithIO(
		[]string{"schema", "-", "-", "--selector", "module", "--selector", "id", "--selector", "code"},
		bytes.NewReader(input),
		&stdout,
		bytes.NewBuffer(nil),
	)
	if exitCode != 0 {
		t.Fatalf("runWithIO(schema explicit all) exit=%d", exitCode)
	}

	enum := readSelectorEnumFromSchemaJSON(t, stdout.Bytes())
	assertContains(t, enum, "*")
	assertContains(t, enum, "module_alpha.*")
	assertContains(t, enum, "module_beta.*")
	assertContains(t, enum, "module_alpha.parse.*")
	assertContains(t, enum, "module_beta.validate.*")
	assertContains(t, enum, "module_alpha.parse.trailing-comma")
	assertContains(t, enum, "module_beta.validate.rule")
	assertContains(t, enum, "RVCFG2020")
	assertContains(t, enum, "RVMAT1001")
}

// TestRunSchemaOmitsServiceAndEmptyModuleSelectors checks selectable metadata.
func TestRunSchemaOmitsServiceAndEmptyModuleSelectors(t *testing.T) {
	t.Parallel()

	serviceModule := linting.ServiceModuleSpec()
	snapshot := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{
			{ID: "module_alpha"},
			{ID: "empty_module"},
			serviceModule,
		},
		Rules: append([]lint.RuleSpec{
			{
				ID:      "module_alpha.parse.rule",
				Module:  "module_alpha",
				Scope:   "parse",
				Code:    "ALPHA1001",
				Message: "Rule.",
			},
			{
				ID:      "module_alpha.numeric-rule",
				Module:  "module_alpha",
				Code:    "0007",
				Message: "Numeric rule.",
			},
		}, linting.ServiceRuleSpecs()...),
	}

	input, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}

	var stdout bytes.Buffer

	if exitCode := runWithIO(
		[]string{"schema", "-", "-"}, bytes.NewReader(input), &stdout, bytes.NewBuffer(nil),
	); exitCode != 0 {
		t.Fatalf("runWithIO(schema) exit=%d", exitCode)
	}

	enum := readSelectorEnumFromSchemaJSON(t, stdout.Bytes())
	for _, selector := range []string{
		"module_alpha.*",
		"module_alpha.parse.*",
		"module_alpha.parse.rule",
		"ALPHA1001",
		"0007",
	} {
		assertContains(t, enum, selector)
	}

	for _, selector := range []string{
		"empty_module.*",
		"lintkit.*",
		"lintkit.policy.*",
		"lintkit.policy.deprecated-selector",
		"LINTKIT1001",
		"LINTKIT1002",
	} {
		if slices.Contains(enum, selector) {
			t.Errorf("schema selector enum unexpectedly contains %q: %v", selector, enum)
		}
	}

	provider, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{Module: "module_alpha", CodePrefix: "ALPHA"},
		[]lint.CodeSpec{
			{
				Code:    1001,
				Name:    "rule",
				Scope:   "parse",
				Message: "Rule.",
			},
			{
				Code:       2002,
				Name:       "numeric-rule",
				PublicCode: "0007",
				Message:    "Numeric rule.",
			},
		},
		func(int) (lint.Code, lint.Diagnostic) { return 1001, lint.Diagnostic{} },
	)
	if err != nil {
		t.Fatalf("NewDiagnosticProvider() error: %v", err)
	}

	engine, err := linting.NewEngine(provider)
	if err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	entries := make([]linting.PolicyRuleEntry, 0, len(enum))
	for _, selector := range enum {
		entries = append(entries, linting.PolicyRuleEntry{Selector: selector})
	}

	if _, err := engine.Compile(linting.RunPolicy{Entries: entries}); err != nil {
		t.Fatalf("Compile(all advertised selectors) error: %v", err)
	}
}

// TestRunSchemaServiceOnlySnapshotAdvertisesNoServiceSelectors checks empty views.
func TestRunSchemaServiceOnlySnapshotAdvertisesNoServiceSelectors(t *testing.T) {
	t.Parallel()

	snapshot := lint.RegistrySnapshot{
		Modules: []lint.ModuleSpec{linting.ServiceModuleSpec()},
		Rules:   linting.ServiceRuleSpecs(),
	}

	input, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}

	var stdout bytes.Buffer

	if exitCode := runWithIO(
		[]string{"schema", "-", "-"}, bytes.NewReader(input), &stdout, bytes.NewBuffer(nil),
	); exitCode != 0 {
		t.Fatalf("runWithIO(schema) exit=%d", exitCode)
	}

	if got := readSelectorEnumFromSchemaJSON(t, stdout.Bytes()); !reflect.DeepEqual(got, []string{"*"}) {
		t.Fatalf("service-only selector enum=%v, want [*]", got)
	}

	engine, err := linting.NewEngine()
	if err != nil {
		t.Fatalf("NewEngine() error: %v", err)
	}

	if _, err := engine.Compile(linting.RunPolicy{
		Entries: []linting.PolicyRuleEntry{{Selector: "*"}},
	}); err != nil {
		t.Fatalf("Compile(service-only advertised selector) error: %v", err)
	}
}

// readSelectorEnumFromSchemaJSON extracts rules[].rule enum values.
func readSelectorEnumFromSchemaJSON(t *testing.T, payload []byte) []string {
	t.Helper()

	root := make(map[string]any)
	if err := json.Unmarshal(payload, &root); err != nil {
		t.Fatalf("unmarshal schema json: %v", err)
	}

	node := selectorSchemaNode(t, root)
	raw, ok := node["enum"].([]any)

	if !ok {
		t.Fatalf("selector enum missing: %#v", node)
	}

	result := make([]string, 0, len(raw))
	for index := range raw {
		value, ok := raw[index].(string)
		if !ok {
			t.Fatalf("selector enum contains non-string value: %#v", raw[index])
		}

		result = append(result, value)
	}

	return result
}

// hasSelectorEnumInSchemaJSON reports whether rules rule enum is present.
func hasSelectorEnumInSchemaJSON(t *testing.T, payload []byte) bool {
	t.Helper()

	root := make(map[string]any)
	if err := json.Unmarshal(payload, &root); err != nil {
		t.Fatalf("unmarshal schema json: %v", err)
	}

	node := selectorSchemaNode(t, root)
	_, ok := node["enum"]

	return ok
}

// selectorSchemaNode resolves rules[].rule node from reflected schema root.
func selectorSchemaNode(t *testing.T, root map[string]any) map[string]any {
	t.Helper()

	rootNode := root
	if ref, ok := root["$ref"].(string); ok && strings.HasPrefix(ref, "#/$defs/") {
		defs, ok := root["$defs"].(map[string]any)
		if !ok {
			t.Fatalf("schema $defs missing: %#v", root)
		}

		key := strings.TrimPrefix(ref, "#/$defs/")
		rootNode, ok = defs[key].(map[string]any)

		if !ok {
			t.Fatalf("schema root ref target missing for %q", ref)
		}
	}

	properties, ok := rootNode["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties missing: %#v", rootNode)
	}

	rules, ok := properties["rules"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties.rules missing: %#v", properties)
	}

	items, ok := rules["items"].(map[string]any)
	if !ok {
		t.Fatalf("schema rules.items missing: %#v", rules)
	}

	if ref, ok := items["$ref"].(string); ok && strings.HasPrefix(ref, "#/$defs/") {
		defs, ok := root["$defs"].(map[string]any)
		if !ok {
			t.Fatalf("schema $defs missing: %#v", root)
		}

		key := strings.TrimPrefix(ref, "#/$defs/")
		items, ok = defs[key].(map[string]any)

		if !ok {
			t.Fatalf("schema ref target missing for %q", ref)
		}
	}

	itemProperties, ok := items["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema items.properties missing: %#v", items)
	}

	selector, ok := itemProperties["rule"].(map[string]any)
	if !ok {
		t.Fatalf("schema rule property missing: %#v", itemProperties)
	}

	return selector
}

// assertContains fails when value does not exist in list.
func assertContains(t *testing.T, list []string, value string) {
	t.Helper()

	if slices.Contains(list, value) {
		return
	}

	t.Fatalf("value %q not found in %v", value, list)
}
