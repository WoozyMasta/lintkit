// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// CloneRuleSpec validates, normalizes and detaches rule metadata.
func CloneRuleSpec(spec RuleSpec) (RuleSpec, error) {
	out := spec
	out.ID = strings.TrimSpace(out.ID)
	out.Module = strings.TrimSpace(out.Module)
	out.Scope = strings.TrimSpace(out.Scope)
	out.ScopeDescription = strings.TrimSpace(out.ScopeDescription)
	out.Code = strings.TrimSpace(out.Code)
	out.Message = strings.TrimSpace(out.Message)
	out.Description = strings.TrimSpace(out.Description)

	var err error

	out.References, err = normalizeReferences(out.References, out.ID)
	if err != nil {
		return RuleSpec{}, err
	}

	if out.ID == "" || !validRuleIdentifier(out.ID) {
		return RuleSpec{}, fmt.Errorf(
			"%w: invalid id %q",
			ErrInvalidRuleSpec, out.ID,
		)
	}

	if out.Module == "" || !IsValidModuleToken(out.Module) {
		return RuleSpec{}, fmt.Errorf(
			"%w: invalid module %q",
			ErrInvalidRuleSpec, out.Module,
		)
	}

	if !strings.HasPrefix(out.ID, out.Module+".") {
		return RuleSpec{}, fmt.Errorf(
			"%w: id %q must start with module %q",
			ErrInvalidRuleSpec, out.ID, out.Module,
		)
	}

	if out.Message == "" {
		return RuleSpec{}, fmt.Errorf(
			"%w: empty message for %q",
			ErrInvalidRuleSpec, out.ID,
		)
	}

	if out.DefaultSeverity == "" {
		out.DefaultSeverity = SeverityWarning
	}

	if !IsSupportedSeverity(out.DefaultSeverity) {
		return RuleSpec{}, fmt.Errorf(
			"%w: invalid severity %q for %q",
			ErrInvalidRuleSpec, out.DefaultSeverity, out.ID,
		)
	}

	if out.Code != "" {
		code, ok := ParsePublicCode(out.Code)
		if !ok || code == 0 {
			return RuleSpec{}, fmt.Errorf(
				"%w: invalid public code %q",
				ErrInvalidRuleSpec, out.Code,
			)
		}
	}

	if out.Scope != "" && !IsValidScopeToken(out.Scope) {
		return RuleSpec{}, fmt.Errorf(
			"%w: invalid scope %q",
			ErrInvalidRuleSpec, out.Scope,
		)
	}

	if out.DefaultOptions != nil {
		options, err := CloneOptions(out.DefaultOptions)
		if err != nil {
			return RuleSpec{}, fmt.Errorf(
				"%w: defaults for %q: %w",
				ErrInvalidRuleSpec, out.ID, err,
			)
		}

		out.DefaultOptions = options
	}

	out.DefaultEnabled = cloneBool(out.DefaultEnabled)
	if out.FileKinds != nil {
		out.FileKinds = NormalizeFileKinds(out.FileKinds)
		if out.FileKinds == nil {
			out.FileKinds = []FileKind{}
		}
	}

	return out, nil
}

// normalizeReferences trims and validates detached rule reference metadata.
func normalizeReferences(references []Reference, ruleID string) ([]Reference, error) {
	if len(references) == 0 {
		return references, nil
	}

	out := slices.Clone(references)
	for index := range out {
		out[index].ID = strings.TrimSpace(out[index].ID)
		out[index].URL = strings.TrimSpace(out[index].URL)
		out[index].Title = strings.TrimSpace(out[index].Title)

		if hasControlCharacters(out[index].ID) {
			return nil, fmt.Errorf(
				"%w: reference[%d] for %q has control characters in id",
				ErrInvalidRuleSpec, index, ruleID,
			)
		}

		if hasControlCharacters(out[index].URL) {
			return nil, fmt.Errorf(
				"%w: reference[%d] for %q has control characters in url",
				ErrInvalidRuleSpec, index, ruleID,
			)
		}

		if out[index].ID == "" && out[index].URL == "" {
			return nil, fmt.Errorf(
				"%w: reference[%d] for %q requires id or url",
				ErrInvalidRuleSpec, index, ruleID,
			)
		}
	}

	return out, nil
}

// hasControlCharacters reports whether value contains a Unicode control rune.
func hasControlCharacters(value string) bool {
	for _, char := range value {
		if unicode.IsControl(char) {
			return true
		}
	}

	return false
}

// IsValidRuleID reports whether value is a canonical dot-separated rule ID.
func IsValidRuleID(value string) bool {
	if value == "" || strings.HasPrefix(value, ".") || strings.HasSuffix(value, ".") {
		return false
	}

	segments := strings.Split(value, ".")
	if len(segments) < 2 {
		return false
	}

	for _, segment := range segments {
		if strings.TrimSpace(segment) != segment || !isValidScopeToken(segment) {
			return false
		}
	}

	return true
}

// validRuleIdentifier checks dot-separated identity tokens without case folding.
func validRuleIdentifier(value string) bool {
	return IsValidRuleID(value)
}
