// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/woozymasta/lintkit/lint"
)

// normalizeRuleSpec validates and normalizes one rule metadata descriptor.
func normalizeRuleSpec(spec *lint.RuleSpec) (lint.RuleSpec, error) {
	out, err := lint.CloneRuleSpec(*spec)
	if err != nil {
		return lint.RuleSpec{}, fmt.Errorf("%w: %w", ErrInvalidRuleSpec, err)
	}

	if out.Module == serviceRulesModuleID || isReservedServiceRule(&out) {
		return lint.RuleSpec{}, fmt.Errorf("%w: rule %q", ErrReservedServiceIdentity, out.ID)
	}

	return out, nil
}

// normalizeModuleSpec validates and normalizes one module metadata descriptor.
func normalizeModuleSpec(spec lint.ModuleSpec) (lint.ModuleSpec, error) {
	out := spec
	out.ID = trimASCIIOrSpace(out.ID)
	out.Name = trimASCIIOrSpace(out.Name)
	out.Description = trimASCIIOrSpace(out.Description)
	out.DocumentationURL = strings.TrimSpace(out.DocumentationURL)

	if hasControlCharacters(out.DocumentationURL) {
		return lint.ModuleSpec{}, fmt.Errorf(
			"%w: documentation url has control characters",
			ErrInvalidModuleSpec,
		)
	}

	if out.ID == "" {
		return lint.ModuleSpec{}, fmt.Errorf("%w: empty id", ErrInvalidModuleSpec)
	}

	if !isValidModule(out.ID) {
		return lint.ModuleSpec{}, fmt.Errorf("%w: invalid id %q", ErrInvalidModuleSpec, out.ID)
	}

	if out.ID == serviceRulesModuleID {
		return lint.ModuleSpec{}, fmt.Errorf("%w: module %q", ErrReservedServiceIdentity, out.ID)
	}

	return out, nil
}

// isReservedServiceRule reports identities reserved for built-in policy diagnostics.
func isReservedServiceRule(spec *lint.RuleSpec) bool {
	if spec.Module == serviceRulesModuleID || strings.HasPrefix(spec.ID, serviceRulesModuleID+".") {
		return true
	}

	switch spec.Code {
	case codePolicyDeprecatedSelector, codePolicyUnknownSelector,
		codePolicyAmbiguousSelector, codePolicyShadowedEntry:
		return true

	default:
		return false
	}
}

// mergeModuleSpecs merges two metadata descriptors for the same module ID.
func mergeModuleSpecs(
	base lint.ModuleSpec,
	update lint.ModuleSpec,
) (lint.ModuleSpec, error) {
	if trimASCIIOrSpace(base.ID) != trimASCIIOrSpace(update.ID) {
		return lint.ModuleSpec{}, fmt.Errorf(
			"%w: module id mismatch %q vs %q",
			ErrInvalidModuleSpec, base.ID, update.ID,
		)
	}

	merged := base
	if update.Name != "" {
		if merged.Name != "" && merged.Name != update.Name {
			return lint.ModuleSpec{}, fmt.Errorf(
				"%w: id %q name %q vs %q",
				ErrConflictingModuleSpec, base.ID, merged.Name, update.Name,
			)
		}

		merged.Name = update.Name
	}

	if update.Description != "" {
		if merged.Description != "" && merged.Description != update.Description {
			return lint.ModuleSpec{}, fmt.Errorf(
				"%w: id %q description conflict",
				ErrConflictingModuleSpec, base.ID,
			)
		}

		merged.Description = update.Description
	}

	if update.DocumentationURL != "" {
		if merged.DocumentationURL != "" && merged.DocumentationURL != update.DocumentationURL {
			return lint.ModuleSpec{}, fmt.Errorf(
				"%w: id %q documentation url conflict",
				ErrConflictingModuleSpec, base.ID,
			)
		}

		merged.DocumentationURL = update.DocumentationURL
	}

	return merged, nil
}

// hasControlCharacters reports whether a metadata URL contains a control rune.
func hasControlCharacters(value string) bool {
	for _, char := range value {
		if unicode.IsControl(char) {
			return true
		}
	}

	return false
}

// trimASCIIOrSpace trims string only when boundary spaces are present.
func trimASCIIOrSpace(value string) string {
	if value == "" {
		return ""
	}

	if !isBoundarySpace(value[0]) && !isBoundarySpace(value[len(value)-1]) {
		return value
	}

	return strings.TrimSpace(value)
}

// isBoundarySpace reports whether byte can be treated as ASCII boundary space.
func isBoundarySpace(value byte) bool {
	switch value {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true

	default:
		return false
	}
}
