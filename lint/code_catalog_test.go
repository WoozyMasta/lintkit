// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"errors"
	"testing"
)

// TestApplyAndRebaseCodePrefix covers application of and rebase code prefix.
func TestApplyAndRebaseCodePrefix(t *testing.T) {
	t.Parallel()

	if got := ApplyCodePrefix("RVCFG", 2001); got != "RVCFG2001" {
		t.Fatalf("ApplyCodePrefix()=%q, want RVCFG2001", got)
	}

	if got := RebaseCodePrefix("MYAPP", "RVCFG2001"); got != "MYAPP2001" {
		t.Fatalf("RebaseCodePrefix(prefixed)=%q, want MYAPP2001", got)
	}

	if got := RebaseCodePrefix("MYAPP", "2001"); got != "MYAPP2001" {
		t.Fatalf("RebaseCodePrefix(raw)=%q, want MYAPP2001", got)
	}

	if got := RebaseCodePrefix("MYAPP", "P3D9001"); got != "MYAPP9001" {
		t.Fatalf("RebaseCodePrefix(P3D9001)=%q, want MYAPP9001", got)
	}
}

// TestParsePublicCode covers parsing of public code.
func TestParsePublicCode(t *testing.T) {
	t.Parallel()

	code, ok := ParsePublicCode("RVCFG2001")
	if !ok || code != 2001 {
		t.Fatalf("ParsePublicCode(RVCFG2001)=%d,%v, want 2001,true", code, ok)
	}

	code, ok = ParsePublicCode("2002")
	if !ok || code != 2002 {
		t.Fatalf("ParsePublicCode(2002)=%d,%v, want 2002,true", code, ok)
	}

	code, ok = ParsePublicCode("P3D9001")
	if !ok || code != 9001 {
		t.Fatalf("ParsePublicCode(P3D9001)=%d,%v, want 9001,true", code, ok)
	}

	code, ok = ParsePublicCode("RVCFG#2001")
	if ok || code != 0 {
		t.Fatalf("ParsePublicCode(RVCFG#2001)=%d,%v, want 0,false", code, ok)
	}
}

// TestSeverityHelpers covers severity helpers behavior.
func TestSeverityHelpers(t *testing.T) {
	t.Parallel()

	if !IsSupportedSeverity(SeverityError) {
		t.Fatal("IsSupportedSeverity(error)=false, want true")
	}

	if IsSupportedSeverity(Severity("fatal")) {
		t.Fatal("IsSupportedSeverity(fatal)=true, want false")
	}

	if SeverityRank(SeverityError) <= SeverityRank(SeverityWarning) {
		t.Fatal("SeverityRank(error) <= SeverityRank(warning), want higher")
	}
}

// TestValidateCodePrefix covers validation of code prefix.
func TestValidateCodePrefix(t *testing.T) {
	t.Parallel()

	if err := ValidateCodePrefix("RVCFG"); err != nil {
		t.Fatalf("ValidateCodePrefix(RVCFG) error: %v", err)
	}

	if err := ValidateCodePrefix("P3D"); err != nil {
		t.Fatalf("ValidateCodePrefix(P3D) error: %v", err)
	}

	err := ValidateCodePrefix("3D")
	if !errors.Is(err, ErrInvalidCodePrefix) {
		t.Fatalf("ValidateCodePrefix(3D) error=%v, want ErrInvalidCodePrefix", err)
	}
}

// TestNewCodeCatalogRejectsInvalidPrefix covers new code catalog rejection of invalid prefix.
func TestNewCodeCatalogRejectsInvalidPrefix(t *testing.T) {
	t.Parallel()

	_, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "3D",
	}, nil)
	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("NewCodeCatalog() error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestNewCodeCatalogRejectsZeroCode covers new code catalog rejection of zero code.
func TestNewCodeCatalogRejectsZeroCode(t *testing.T) {
	t.Parallel()

	_, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
	}, []CodeSpec{
		WarningCodeSpec(0, "parse", "missing-code", "missing code"),
	})
	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("NewCodeCatalog() error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestNewCodeCatalogRejectsDuplicateCode covers new code catalog rejection of duplicate code.
func TestNewCodeCatalogRejectsDuplicateCode(t *testing.T) {
	t.Parallel()

	_, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{
		WarningCodeSpec(2001, "parse", "first", "first"),
		WarningCodeSpec(2001, "parse", "second", "second"),
	})
	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("NewCodeCatalog() error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestCodeCatalogByCodeAndCopy covers code catalog by code and copy behavior.
func TestCodeCatalogByCodeAndCopy(t *testing.T) {
	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{
		ErrorCodeSpec(2001, "parse", "unexpected-token", "unexpected token"),
	})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	spec, ok := catalog.ByCode(2001)
	if !ok {
		t.Fatal("ByCode(2001) not found")
	}

	if spec.Code != 2001 {
		t.Fatalf("ByCode().Code=%d, want 2001", spec.Code)
	}

	copySpecs := catalog.CodeSpecs()
	if len(copySpecs) != 1 {
		t.Fatalf("CodeSpecs() len=%d, want 1", len(copySpecs))
	}

	copySpecs[0].Message = "changed"
	spec, ok = catalog.ByCode(2001)

	if !ok {
		t.Fatal("ByCode(2001) not found after copy update")
	}

	if spec.Message != "unexpected token" {
		t.Fatalf("ByCode().Message=%q, want unchanged", spec.Message)
	}
}

// TestCodeCatalogPropagatesReferences covers code catalog propagation of references.
func TestCodeCatalogPropagatesReferences(t *testing.T) {
	t.Parallel()

	inputReferences := []Reference{
		{ID: "  language.basics  ", Title: "  Language basics  "},
		{URL: "  https://example.com/rule  "},
	}

	catalog, err := NewCodeCatalog(
		CodeCatalogConfig{
			Module:     "alpha",
			CodePrefix: "ALPHA",
		},
		[]CodeSpec{{
			Code:       2001,
			Name:       "rule",
			Message:    "rule",
			References: inputReferences,
		}},
	)
	if err != nil {
		t.Fatal(err)
	}

	rules := catalog.RuleSpecs()
	if len(rules) != 1 || len(rules[0].References) != 2 {
		t.Fatalf("RuleSpecs()=%+v, references were not preserved", rules)
	}

	if rules[0].References[0] != (Reference{ID: "language.basics", Title: "Language basics"}) ||
		rules[0].References[1] != (Reference{URL: "https://example.com/rule"}) {
		t.Fatalf("RuleSpecs().References=%+v, want normalized references", rules[0].References)
	}

	inputReferences[0].ID = "mutated input"
	raw, ok := catalog.ByCode(2001)

	if !ok || raw.References[0].ID != "  language.basics  " {
		t.Fatalf("ByCode() raw references=%+v, want copied declaration", raw.References)
	}

	raw.References[0].ID = "mutated ByCode output"

	declarations := catalog.CodeSpecs()
	if declarations[0].References[0].ID != "  language.basics  " {
		t.Fatalf("CodeSpecs() references=%+v, want copied declaration", declarations[0].References)
	}

	declarations[0].References[0].ID = "mutated CodeSpecs output"

	rules[0].References[0].ID = "mutated output"
	again, ok := catalog.Rule(2001)

	if !ok || again.References[0].ID != "language.basics" {
		t.Fatalf("catalog references changed through caller data: %+v", again.References)
	}

	ruleSpecs := catalog.RuleSpecs()
	ruleSpecs[0].References[0].ID = "mutated RuleSpecs output"
	again, ok = catalog.Rule(2001)

	if !ok || again.References[0].ID != "language.basics" {
		t.Fatalf("catalog references changed through RuleSpecs(): %+v", again.References)
	}
}

// TestCodeCatalogWithPrefixExportsPrefixedCodes covers code catalog with prefix export of prefixed codes.
func TestCodeCatalogWithPrefixExportsPrefixedCodes(t *testing.T) {
	t.Parallel()

	catalog, err := NewCodeCatalog(
		CodeCatalogConfig{
			Module:     "rvcfg",
			CodePrefix: "RVCFG",
			ScopeDescriptions: map[string]string{
				"parse": "Parser diagnostics.",
			},
		},
		[]CodeSpec{ErrorCodeSpec(2001, "parse", "unexpected-token", "unexpected token")},
	)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	spec, ok := catalog.Rule(2001)
	if !ok {
		t.Fatal("Rule(2001) not found")
	}

	if spec.Code != "RVCFG2001" {
		t.Fatalf("RuleSpec().Code=%q, want RVCFG2001", spec.Code)
	}

	if _, ok := catalog.ByCode(2001); !ok {
		t.Fatal("ByCode(2001) not found")
	}
}

// TestCodeCatalogModuleSpec covers code catalog module spec behavior.
func TestCodeCatalogModuleSpec(t *testing.T) {
	t.Parallel()

	catalog, err := NewCodeCatalog(
		CodeCatalogConfig{
			Module:                 "module_alpha",
			CodePrefix:             "ALPHA",
			ModuleName:             "Module Alpha",
			ModuleDescription:      "Rules for module_alpha.",
			ModuleDocumentationURL: "  https://example.com/module  ",
		},
		nil,
	)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	module := catalog.ModuleSpec()
	if module.ID != "module_alpha" {
		t.Fatalf("ModuleSpec().ID=%q, want module_alpha", module.ID)
	}

	if module.Name != "Module Alpha" {
		t.Fatalf("ModuleSpec().Name=%q, want Module Alpha", module.Name)
	}

	if module.Description != "Rules for module_alpha." {
		t.Fatalf(
			"ModuleSpec().Description=%q, want Rules for module_alpha.",
			module.Description,
		)
	}

	if module.DocumentationURL != "https://example.com/module" {
		t.Fatalf("ModuleSpec().DocumentationURL=%q, want trimmed URL", module.DocumentationURL)
	}
}

// TestCodeCatalogRuleID covers code catalog rule id behavior.
func TestCodeCatalogRuleID(t *testing.T) {
	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{
		ErrorCodeSpec(2001, "parse", "unexpected-token", "unexpected token"),
	})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	got, err := catalog.RuleID(2001)
	if err != nil {
		t.Fatalf("RuleID(2001) error: %v", err)
	}

	if got != "alpha.parse.unexpected-token" {
		t.Fatalf("RuleID(2001)=%q, want alpha.parse.unexpected-token", got)
	}

	publicCode, err := catalog.PublicCode(2001)
	if err != nil || publicCode != "ALPHA2001" {
		t.Fatalf("PublicCode(2001)=%q, %v; want ALPHA2001", publicCode, err)
	}

	_, err = catalog.RuleID(9999)
	if !errors.Is(err, ErrUnknownCodeCatalogCode) {
		t.Fatalf("RuleID(9999) error=%v, want ErrUnknownCodeCatalogCode", err)
	}
}

// TestCodeCatalogPublicCodeOverridesAndDefaultFileKinds
// covers code catalog public code overrides and default file kinds behavior.
func TestCodeCatalogPublicCodeOverridesAndDefaultFileKinds(t *testing.T) {
	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "parser",
		CodePrefix: "PARSER",
		FileKinds:  []FileKind{"source.cfg"},
	}, []CodeSpec{
		{
			Code:       1001,
			Name:       "first-rule",
			PublicCode: "A1001",
			Message:    "first",
		},
		{
			Code:       1002,
			Name:       "second-rule",
			PublicCode: "B1001",
			Message:    "second",
			FileKinds:  []FileKind{},
		},
	})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	first, _ := catalog.Rule(1001)
	second, _ := catalog.Rule(1002)

	if first.Code != "A1001" || len(first.FileKinds) != 1 || first.FileKinds[0] != "source.cfg" {
		t.Fatalf("first rule=%+v", first)
	}

	if second.Code != "B1001" || len(second.FileKinds) != 0 {
		t.Fatalf("second rule=%+v", second)
	}

	if code, err := catalog.PublicCode(9999); !errors.Is(err, ErrUnknownCodeCatalogCode) || code != "" {
		t.Fatalf("PublicCode(unknown)=%q, %v", code, err)
	}
}

// TestCodeCatalogRejectsDuplicateFinalPublicCode
// covers code catalog rejection of duplicate final public code.
func TestCodeCatalogRejectsDuplicateFinalPublicCode(t *testing.T) {
	_, err := NewCodeCatalog(
		CodeCatalogConfig{Module: "parser", CodePrefix: "PARSER"},
		[]CodeSpec{
			{Code: 1001, Name: "first-rule", PublicCode: "SHARED1001", Message: "first"},
			{Code: 1002, Name: "second-rule", PublicCode: "SHARED1001", Message: "second"},
		},
	)
	if !errors.Is(err, ErrInvalidCodeCatalogConfig) {
		t.Fatalf("NewCodeCatalog() error=%v, want ErrInvalidCodeCatalogConfig", err)
	}
}

// TestCodeCatalogRuleSpec covers code catalog rule spec behavior.
func TestCodeCatalogRuleSpec(t *testing.T) {
	spec := WarningCodeSpec(2020, "parse", "rule-2020", "rule 2020")
	spec.FileKinds = []FileKind{"alpha.cfg", "beta.cfg"}
	spec.Deprecated = true
	enabled := false
	spec.Enabled = &enabled
	spec.Options = map[string]any{"mode": "strict"}

	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{spec})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	ruleSpec, ok := catalog.Rule(spec.Code)
	if !ok {
		t.Fatal("Rule(2020) not found")
	}

	if ruleSpec.ID != "alpha.parse.rule-2020" {
		t.Fatalf("RuleSpec().ID=%q, want alpha.parse.rule-2020", ruleSpec.ID)
	}

	if ruleSpec.Scope != "parse" {
		t.Fatalf("RuleSpec().Scope=%q, want parse", ruleSpec.Scope)
	}

	if ruleSpec.DefaultEnabled == nil || *ruleSpec.DefaultEnabled {
		t.Fatal("RuleSpec().DefaultEnabled mismatch, want false")
	}

	if ruleSpec.Code != "ALPHA2020" {
		t.Fatalf("RuleSpec().Code=%q, want ALPHA2020", ruleSpec.Code)
	}

	if len(ruleSpec.FileKinds) != 2 {
		t.Fatalf("RuleSpec().FileKinds len=%d, want 2", len(ruleSpec.FileKinds))
	}

	if !ruleSpec.Deprecated {
		t.Fatal("RuleSpec().Deprecated=false, want true")
	}

	options, ok := ruleSpec.DefaultOptions.(map[string]any)
	if !ok {
		t.Fatalf("RuleSpec().DefaultOptions type=%T, want map[string]any", ruleSpec.DefaultOptions)
	}

	if options["mode"] != "strict" {
		t.Fatalf("RuleSpec().DefaultOptions[mode]=%v, want strict", options["mode"])
	}
}

// TestCodeCatalogRuleSpecOverride covers code catalog rule spec override behavior.
func TestCodeCatalogRuleSpecOverride(t *testing.T) {
	t.Parallel()

	spec := WarningCodeSpec(2021, "parse", "base-title", "base title")
	spec.Description = "override description"

	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{spec})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	ruleSpec, ok := catalog.Rule(spec.Code)
	if !ok {
		t.Fatal("Rule(2021) not found")
	}

	if ruleSpec.Description != "override description" {
		t.Fatalf(
			"RuleSpec().Description=%q, want override description",
			ruleSpec.Description,
		)
	}
}

// TestCodeCatalogRuleSpecs covers code catalog rule specs behavior.
func TestCodeCatalogRuleSpecs(t *testing.T) {
	catalog, err := NewCodeCatalog(CodeCatalogConfig{
		Module:     "alpha",
		CodePrefix: "ALPHA",
		ScopeDescriptions: map[string]string{
			"parse": "Parser diagnostics.",
		},
	}, []CodeSpec{
		ErrorCodeSpec(2001, "parse", "unexpected-token", "unexpected token"),
		WarningCodeSpec(2020, "parse", "autofix-inserted-semicolon", "autofix inserted semicolon"),
	})
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	specs := catalog.RuleSpecs()
	if len(specs) != 2 {
		t.Fatalf("RuleSpecs() len=%d, want 2", len(specs))
	}

	if specs[0].ID != "alpha.parse.unexpected-token" {
		t.Fatalf("RuleSpecs()[0].ID=%q", specs[0].ID)
	}

	if specs[1].ID != "alpha.parse.autofix-inserted-semicolon" {
		t.Fatalf("RuleSpecs()[1].ID=%q", specs[1].ID)
	}
}
