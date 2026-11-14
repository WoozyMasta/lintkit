// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"errors"
	"testing"
)

// TestCloneRuleSpecNormalizesAndDetachesReferences
// covers cloning of rule spec normalizes and detaches references.
func TestCloneRuleSpecNormalizesAndDetachesReferences(t *testing.T) {
	t.Parallel()

	input := []Reference{
		{ID: "  local Topic/Case  ", Title: "  First line\nsecond line  "},
		{URL: "  javascript:resource  ", Title: "  External  "},
	}

	cloned, err := CloneRuleSpec(RuleSpec{
		ID:         "module_alpha.rule",
		Module:     "module_alpha",
		Scope:      "parse",
		Message:    "Rule.",
		References: input,
	})
	if err != nil {
		t.Fatalf("CloneRuleSpec() error: %v", err)
	}

	if len(cloned.References) != 2 {
		t.Fatalf("CloneRuleSpec().References=%+v, want two references", cloned.References)
	}

	if cloned.References[0] != (Reference{ID: "local Topic/Case", Title: "First line\nsecond line"}) {
		t.Fatalf("first normalized reference=%+v", cloned.References[0])
	}

	if cloned.References[1] != (Reference{URL: "javascript:resource", Title: "External"}) {
		t.Fatalf("second normalized reference=%+v", cloned.References[1])
	}

	input[0].ID = "mutated input"
	cloned.References[0].ID = "mutated output"

	if input[0].ID == cloned.References[0].ID {
		t.Fatal("CloneRuleSpec() retained the input reference slice")
	}
}

// TestCloneRuleSpecAllowsEmptyAndUnscopedReferences
// covers cloning of rule spec allows empty and unscoped references.
func TestCloneRuleSpecAllowsEmptyAndUnscopedReferences(t *testing.T) {
	t.Parallel()

	for _, references := range [][]Reference{nil, {}} {
		cloned, err := CloneRuleSpec(RuleSpec{
			ID:         "module_alpha.scoped-rule",
			Module:     "module_alpha",
			Scope:      "parse",
			Message:    "Rule.",
			References: references,
		})
		if err != nil {
			t.Fatalf("CloneRuleSpec(references=%v) error: %v", references, err)
		}

		if len(cloned.References) != 0 {
			t.Fatalf("CloneRuleSpec().References=%v, want empty", cloned.References)
		}
	}
}

// TestCloneRuleSpecRejectsInvalidReferences
// covers cloning of rule spec rejects invalid references.
func TestCloneRuleSpecRejectsInvalidReferences(t *testing.T) {
	t.Parallel()

	for _, reference := range []Reference{
		{Title: "title without an identifier"},
		{ID: " \t ", URL: "\n", Title: "empty after trim"},
		{ID: "invalid\x00id"},
		{URL: "https://example.com/line\nbreak"},
		{URL: "https://example.com/control\x7f"},
	} {
		_, err := CloneRuleSpec(RuleSpec{
			ID:         "module_alpha.rule",
			Module:     "module_alpha",
			Message:    "Rule.",
			References: []Reference{reference},
		})
		if !errors.Is(err, ErrInvalidRuleSpec) {
			t.Errorf("CloneRuleSpec(reference=%+v) error=%v, want ErrInvalidRuleSpec", reference, err)
		}
	}
}

// TestNormalizeCodeCatalogConfigModuleDocumentationURL
// covers normalization of code catalog config module documentation url.
func TestNormalizeCodeCatalogConfigModuleDocumentationURL(t *testing.T) {
	t.Parallel()

	config, err := normalizeCodeCatalogConfig(CodeCatalogConfig{
		Module:                 "module_alpha",
		CodePrefix:             "ALPHA",
		ModuleDocumentationURL: "  https://example.com/module  ",
	})
	if err != nil {
		t.Fatalf("normalizeCodeCatalogConfig() error: %v", err)
	}

	if config.ModuleDocumentationURL != "https://example.com/module" {
		t.Fatalf("ModuleDocumentationURL=%q, want trimmed URL", config.ModuleDocumentationURL)
	}

	_, err = normalizeCodeCatalogConfig(CodeCatalogConfig{
		Module:                 "module_alpha",
		CodePrefix:             "ALPHA",
		ModuleDocumentationURL: "https://example.com/line\nbreak",
	})
	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("normalizeCodeCatalogConfig(control URL) error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestCodeCatalogAllowsScopedRulesWithoutDescription
// covers code catalog support for scoped rules without description.
func TestCodeCatalogAllowsScopedRulesWithoutDescription(t *testing.T) {
	t.Parallel()

	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "example",
		CodePrefix: "EX",
	}, []CodeSpec{
		{Code: 1, Name: "missing-token", Message: "Missing token."},
		{Code: 2, Scope: "syntax", Name: "extra-token", Message: "Extra token."},
	})
	if err != nil {
		t.Fatalf("NewCodeCatalog(minimal scoped rows) error: %v", err)
	}

	first, ok := catalog.Rule(1)
	if !ok || first.ID != "example.missing-token" || first.DefaultSeverity != SeverityWarning {
		t.Fatalf("first rule=%+v, found=%t", first, ok)
	}

	second, ok := catalog.Rule(2)
	if !ok || second.ID != "example.syntax.extra-token" || second.ScopeDescription != "" {
		t.Fatalf("second rule=%+v, found=%t", second, ok)
	}
}

// TestIsValidRuleIDRequiresCanonicalSegments rejects trimmed sub-tokens.
func TestIsValidRuleIDRequiresCanonicalSegments(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		" module_alpha.rule",
		"module_alpha.rule ",
		"module_alpha. rule",
		"module_alpha .rule",
		"module_alpha.rule\t.more",
		"module_alpha.\u00a0rule",
		"module_alpha..rule",
		".module_alpha.rule",
		"module_alpha.rule.",
	} {
		if IsValidRuleID(value) {
			t.Errorf("IsValidRuleID(%q)=true, want false", value)
		}
	}

	for _, value := range []string{
		"module_alpha.rule",
		"module_alpha.parse.rule",
		"module_alpha.legacy.deep.rule",
	} {
		if !IsValidRuleID(value) {
			t.Errorf("IsValidRuleID(%q)=false, want true", value)
		}
	}
}

// TestCloneRuleSpecTrimsOnlyTheFullRuleIDBoundary keeps canonical segments.
func TestCloneRuleSpecTrimsOnlyTheFullRuleIDBoundary(t *testing.T) {
	t.Parallel()

	spec, err := CloneRuleSpec(RuleSpec{
		ID:      "  module_alpha.legacy.deep.rule  ",
		Module:  " module_alpha ",
		Message: "Rule.",
	})
	if err != nil {
		t.Fatalf("CloneRuleSpec() error: %v", err)
	}

	if spec.ID != "module_alpha.legacy.deep.rule" {
		t.Fatalf("ID=%q, want outer whitespace trimmed", spec.ID)
	}

	for _, id := range []string{
		"module_alpha. rule",
		"module_alpha .rule",
		"module_alpha.rule\t.more",
		"module_alpha.\u00a0rule",
	} {
		_, err := CloneRuleSpec(RuleSpec{ID: id, Module: "module_alpha", Message: "Rule."})
		if !errors.Is(err, ErrInvalidRuleSpec) {
			t.Errorf("CloneRuleSpec(ID=%q) error=%v, want ErrInvalidRuleSpec", id, err)
		}
	}
}

// TestCodeCatalogRequiresNameToken validates generated ID names as one token.
func TestCodeCatalogRequiresNameToken(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"nested.name", "has space", "has\ttab", "na\u00a0me"} {
		_, err := NewCodeCatalog(CodeCatalogConfig{
			Module:     "module_alpha",
			CodePrefix: "ALPHA",
		}, []CodeSpec{{Code: 1, Name: name, Message: "Rule."}})
		if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
			t.Errorf("NewCodeCatalog(Name=%q) error=%v, want ErrInvalidCodeCatalogConfig", name, err)
		}
	}
}
