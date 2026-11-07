// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"context"
	"fmt"
)

// DiagnosticProvider maps native analyzer results to canonical diagnostics.
type DiagnosticProvider[Native any] struct {
	// convert maps one native result to its code and diagnostic.
	convert func(Native) (Code, Diagnostic)
	// catalog resolves codes and supplies canonical rule metadata.
	catalog CodeCatalog
}

// NewDiagnosticProvider validates metadata and stores one native result converter.
func NewDiagnosticProvider[Native any](
	config CodeCatalogConfig,
	specs []CodeSpec,
	convert func(Native) (Code, Diagnostic),
) (*DiagnosticProvider[Native], error) {
	if convert == nil {
		return nil, fmt.Errorf("%w: nil diagnostic converter", ErrInvalidDiagnosticProvider)
	}

	catalog, err := NewCodeCatalog(config, specs)
	if err != nil {
		return nil, fmt.Errorf("create diagnostic catalog: %w", err)
	}

	return &DiagnosticProvider[Native]{
		catalog: catalog,
		convert: convert,
	}, nil
}

// Register adds the catalog's module and metadata-only rules to the registrar.
func (provider *DiagnosticProvider[Native]) Register(registrar Registrar) error {
	if provider == nil || registrar == nil {
		return ErrNilRuleRegistrar
	}

	if err := registrar.RegisterModule(provider.catalog.ModuleSpec()); err != nil {
		return err
	}

	return registrar.RegisterDiagnostics(provider.catalog.RuleSpecs()...)
}

// Catalog returns the validated catalog associated with this converter.
func (provider *DiagnosticProvider[Native]) Catalog() CodeCatalog {
	if provider == nil {
		return CodeCatalog{}
	}

	return provider.catalog
}

// Convert maps native items in order and rejects unregistered or forged identities.
func (provider *DiagnosticProvider[Native]) Convert(
	ctx context.Context,
	items []Native,
) ([]Diagnostic, error) {
	if provider == nil || provider.convert == nil {
		return nil, fmt.Errorf("%w: provider is not initialized", ErrInvalidDiagnosticProvider)
	}

	if ctx == nil {
		return nil, fmt.Errorf("%w: nil context", ErrInvalidDiagnosticProvider)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, nil
	}

	out := make([]Diagnostic, len(items))
	for index := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		code, diagnostic := provider.convert(items[index])
		rule, ok := provider.catalog.byCode[code]

		if !ok {
			return nil, fmt.Errorf(
				"%w: module %q code %d",
				ErrUnknownCodeCatalogCode,
				provider.catalog.module,
				code,
			)
		}

		if diagnostic.RuleID != "" && diagnostic.RuleID != rule.ID {
			return nil, fmt.Errorf(
				"%w: code %d maps to rule %q, got %q",
				ErrInvalidDiagnosticIdentity,
				code,
				rule.ID,
				diagnostic.RuleID,
			)
		}

		if diagnostic.Code != "" && diagnostic.Code != rule.Code {
			return nil, fmt.Errorf(
				"%w: rule %q has code %q, got %q",
				ErrInvalidDiagnosticIdentity,
				rule.ID,
				rule.Code,
				diagnostic.Code,
			)
		}

		diagnostic.RuleID = rule.ID
		diagnostic.Code = rule.Code

		if diagnostic.Message == "" {
			diagnostic.Message = rule.Message
		}

		out[index] = diagnostic
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return out, nil
}
