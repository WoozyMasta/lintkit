// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// RuleSelector validates and returns exact rule selector.
func RuleSelector(ruleID string) (string, error) {
	selector, err := parseRuleSelector(ruleID)
	if err != nil {
		return "", err
	}

	if selector.kind != selectorKindRule {
		return "", fmt.Errorf("%w: invalid rule selector %q", ErrInvalidRunPolicy, strings.TrimSpace(ruleID))
	}

	return selector.ruleID, nil
}

// ModuleSelector validates and returns module wildcard selector.
func ModuleSelector(module string) (string, error) {
	selector, err := parseRuleSelector(strings.TrimSpace(module) + ".*")
	if err != nil {
		return "", err
	}

	if selector.kind != selectorKindModule {
		return "", fmt.Errorf("%w: invalid module selector %q", ErrInvalidRunPolicy, strings.TrimSpace(module))
	}

	return selector.module + ".*", nil
}

// ScopeSelector validates and returns scope wildcard selector.
func ScopeSelector(module string, scope string) (string, error) {
	selector, err := parseRuleSelector(
		strings.TrimSpace(module) + "." + strings.TrimSpace(scope) + ".*",
	)
	if err != nil {
		return "", err
	}

	if selector.kind != selectorKindScope {
		return "", fmt.Errorf(
			"%w: invalid scope selector %q",
			ErrInvalidRunPolicy,
			strings.TrimSpace(module)+"."+strings.TrimSpace(scope),
		)
	}

	return selector.module + "." + selector.scope + ".*", nil
}

// CodeSelector validates and returns a public code selector.
// It accepts numeric-only codes.
func CodeSelector(code string) (string, error) {
	normalizedCode := strings.TrimSpace(code)

	selector, err := parseRuleSelector(normalizedCode)
	if err != nil {
		return "", err
	}

	if selector.kind != selectorKindCode {
		return "", fmt.Errorf(
			"%w: invalid code selector %q",
			ErrInvalidRunPolicy,
			strings.TrimSpace(code),
		)
	}

	return selector.raw, nil
}

// Match reports function matcher result.
func (fn PathMatcherFunc) Match(path string, isDir bool) (bool, error) {
	if fn == nil {
		return false, nil
	}

	return fn(path, isDir)
}

// BoolPtr allocates one bool pointer for optional settings fields.
func BoolPtr(value bool) *bool {
	return &value
}

// selectorMatchesRule reports whether parsed selector matches one rule.
func selectorMatchesRule(selector parsedRuleSelector, rule *lint.RuleSpec) bool {
	switch selector.kind {
	case selectorKindAll:
		return true

	case selectorKindModule:
		return rule.Module == selector.module

	case selectorKindScope:
		return rule.Module == selector.module && rule.Scope == selector.scope

	case selectorKindRule:
		return rule.ID == selector.ruleID

	case selectorKindCode:
		return rule.Code == selector.raw

	default:
		return false
	}
}
