// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linttest

import "errors"

var (
	// ErrEmptyCatalogModule indicates empty lint module token in contract checks.
	ErrEmptyCatalogModule = errors.New("catalog contract: empty module")

	// ErrNilRuleIDMapper indicates nil rule id mapper callback.
	ErrNilRuleIDMapper = errors.New("catalog contract: nil rule id mapper")
)
