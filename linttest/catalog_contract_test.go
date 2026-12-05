// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linttest

import (
	"errors"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestValidateCatalogContract covers validation of catalog contract.
func TestValidateCatalogContract(t *testing.T) {
	t.Parallel()

	catalog := []lint.CodeSpec{
		lint.ErrorCodeSpec(1001, "parse", "unexpected-token", "unexpected token"),
		lint.WarningCodeSpec(1002, "parse", "autofix-inserted-semicolon", "autofix inserted semicolon"),
	}
	ruleSpecs := []lint.RuleSpec{
		{
			ID:              "alpha.parse.unexpected-token",
			Module:          "alpha",
			Message:         "unexpected token",
			Description:     "alpha parse diagnostic: unexpected token",
			DefaultSeverity: lint.SeverityError,
			FileKinds:       []lint.FileKind{"source.cfg"},
		},
		{
			ID:              "alpha.parse.autofix-inserted-semicolon",
			Module:          "alpha",
			Message:         "autofix inserted semicolon",
			Description:     "alpha parse diagnostic: autofix inserted semicolon",
			DefaultSeverity: lint.SeverityWarning,
			FileKinds:       []lint.FileKind{"source.cfg"},
		},
	}
	ruleID := func(code lint.Code) string {
		switch code {
		case 1001:
			return "alpha.parse.unexpected-token"

		case 1002:
			return "alpha.parse.autofix-inserted-semicolon"

		default:
			return "alpha.unknown"
		}
	}

	if err := ValidateCatalogContract("alpha", catalog, ruleSpecs, ruleID); err != nil {
		t.Fatalf("ValidateCatalogContract() error: %v", err)
	}
}

// TestValidateCatalogContractDefaultsSeverityToWarning
// covers validation of catalog contract defaults severity to warning.
func TestValidateCatalogContractDefaultsSeverityToWarning(t *testing.T) {
	catalog := []lint.CodeSpec{{Code: 1001, Name: "rule", Message: "rule"}}
	rules := []lint.RuleSpec{{
		ID:              "alpha.rule",
		Module:          "alpha",
		Message:         "rule",
		DefaultSeverity: lint.SeverityWarning,
	}}

	if err := ValidateCatalogContract(
		"alpha", catalog, rules, func(lint.Code) string {
			return "alpha.rule"
		},
	); err != nil {
		t.Fatalf("ValidateCatalogContract() error=%v", err)
	}
}

// TestValidateCatalogContractDuplicateCode covers validation of catalog contract duplicate code.
func TestValidateCatalogContractDuplicateCode(t *testing.T) {
	t.Parallel()

	catalog := []lint.CodeSpec{
		lint.ErrorCodeSpec(1001, "parse", "unexpected-token", "unexpected token"),
		lint.WarningCodeSpec(1001, "parse", "duplicate-code", "duplicate code"),
	}
	ruleSpecs := []lint.RuleSpec{
		{
			ID:              "alpha.parse.unexpected-token",
			Module:          "alpha",
			Message:         "unexpected token",
			DefaultSeverity: lint.SeverityError,
		},
		{
			ID:              "alpha.parse.duplicate-code",
			Module:          "alpha",
			Message:         "duplicate code",
			DefaultSeverity: lint.SeverityWarning,
		},
	}
	ruleID := func(code lint.Code) string {
		if code == 1001 {
			return "alpha.parse.unexpected-token"
		}

		return "alpha.unknown"
	}

	err := ValidateCatalogContract("alpha", catalog, ruleSpecs, ruleID)
	if err == nil || !strings.Contains(err.Error(), "duplicate code") {
		t.Fatalf("ValidateCatalogContract(duplicate code) error=%v", err)
	}
}

// TestValidateCatalogContractUnknownRuleID covers validation of catalog contract unknown rule id.
func TestValidateCatalogContractUnknownRuleID(t *testing.T) {
	t.Parallel()

	catalog := []lint.CodeSpec{
		lint.ErrorCodeSpec(1001, "parse", "unexpected-token", "unexpected token"),
	}
	ruleSpecs := []lint.RuleSpec{
		{
			ID:              "alpha.parse.unexpected-token",
			Module:          "alpha",
			Message:         "unexpected token",
			DefaultSeverity: lint.SeverityError,
		},
	}
	ruleID := func(lint.Code) string {
		return "alpha.unknown"
	}

	err := ValidateCatalogContract("alpha", catalog, ruleSpecs, ruleID)
	if err == nil || !strings.Contains(err.Error(), "unknown rule id") {
		t.Fatalf("ValidateCatalogContract(unknown) error=%v", err)
	}
}

// TestValidateCatalogContractNonNormalizedFileKinds
// covers validation of catalog contract non normalized file kinds.
func TestValidateCatalogContractNonNormalizedFileKinds(t *testing.T) {
	t.Parallel()

	catalog := []lint.CodeSpec{
		lint.ErrorCodeSpec(1001, "parse", "unexpected-token", "unexpected token"),
	}
	ruleSpecs := []lint.RuleSpec{
		{
			ID:              "alpha.parse.unexpected-token",
			Module:          "alpha",
			Message:         "unexpected token",
			DefaultSeverity: lint.SeverityError,
			FileKinds:       []lint.FileKind{" Source.CFG "},
		},
	}
	ruleID := func(lint.Code) string {
		return "alpha.parse.unexpected-token"
	}

	err := ValidateCatalogContract("alpha", catalog, ruleSpecs, ruleID)
	if err == nil || !strings.Contains(err.Error(), "non-normalized file_kinds") {
		t.Fatalf("ValidateCatalogContract(non-normalized file kinds) error=%v", err)
	}
}

// TestValidateCodeCatalogContract covers validation of code catalog contract.
func TestValidateCodeCatalogContract(t *testing.T) {
	t.Parallel()

	catalog, err := lint.NewCodeCatalog(
		lint.CodeCatalogConfig{
			Module:     "alpha",
			CodePrefix: "ALPHA",
		},
		[]lint.CodeSpec{{
			Code:    1001,
			Name:    "unexpected-token",
			Scope:   "parse",
			Message: "unexpected token",
		}},
	)
	if err != nil {
		t.Fatalf("NewCodeCatalog() error: %v", err)
	}

	if err := ValidateCodeCatalogContract(catalog); err != nil {
		t.Fatalf("ValidateCodeCatalogContract() error: %v", err)
	}
}

// TestValidateCodeCatalogContractEmptyModule
// covers validation of code catalog contract empty module.
func TestValidateCodeCatalogContractEmptyModule(t *testing.T) {
	t.Parallel()

	_, err := lint.NewCodeCatalog(
		lint.CodeCatalogConfig{
			Module:     " ",
			CodePrefix: "ALPHA",
		},
		nil,
	)
	if err == nil {
		t.Fatalf("NewCodeCatalog(empty module) error=nil, want failure")
	}

	// Build zero-value catalog directly to verify helper behavior.
	err = ValidateCodeCatalogContract(lint.CodeCatalog{})
	if !errors.Is(err, ErrEmptyCatalogModule) {
		t.Fatalf(
			"ValidateCodeCatalogContract(zero) error=%v, want ErrEmptyCatalogModule",
			err,
		)
	}
}
