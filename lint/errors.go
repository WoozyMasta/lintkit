// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "errors"

var (
	// ErrInvalidCodePrefix indicates unsupported exported code prefix token.
	ErrInvalidCodePrefix = errors.New("invalid code prefix")

	// ErrInvalidCodeCatalogConfig indicates unsupported code catalog config.
	ErrInvalidCodeCatalogConfig = errors.New("invalid code catalog config")

	// ErrUnknownCodeCatalogCode indicates unknown code token in catalog lookup.
	ErrUnknownCodeCatalogCode = errors.New("unknown code catalog code")

	// ErrNilRuleRegistrar indicates nil rule registrar in provider registration.
	ErrNilRuleRegistrar = errors.New("rule registrar is nil")

	// ErrNilRuleProvider indicates nil rule provider argument.
	ErrNilRuleProvider = errors.New("rule provider is nil")

	// ErrInvalidDiagnosticSeverity indicates unsupported diagnostic severity.
	ErrInvalidDiagnosticSeverity = errors.New("invalid diagnostic severity")

	// ErrInvalidRuleSpec indicates malformed or unsupported rule metadata.
	ErrInvalidRuleSpec = errors.New("invalid rule spec")

	// ErrInvalidOptions indicates options contain unsupported or unsafe values.
	ErrInvalidOptions = errors.New("invalid rule options")

	// ErrInvalidDiagnosticIdentity indicates a converted finding names another rule.
	ErrInvalidDiagnosticIdentity = errors.New("invalid diagnostic identity")

	// ErrInvalidDiagnosticProvider indicates invalid diagnostic converter setup.
	ErrInvalidDiagnosticProvider = errors.New("invalid diagnostic provider")
)
