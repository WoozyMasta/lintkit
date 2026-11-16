// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"fmt"
	"slices"
	"strings"
)

// validateCodeCatalogSpecs validates per-row code metadata against config.
func validateCodeCatalogSpecs(
	config CodeCatalogConfig,
	specs []CodeSpec,
) error {
	seenCodes := make(map[Code]int, len(specs))

	for index := range specs {
		name := strings.TrimSpace(specs[index].Name)

		if name != "" && !isValidScopeToken(name) {
			return fmt.Errorf(
				"%w: spec[%d] has invalid name token %q",
				ErrInvalidCodeCatalogConfig,
				index,
				name,
			)
		}

		if specs[index].Code == 0 {
			return fmt.Errorf(
				"%w: spec[%d] code is required",
				ErrInvalidCodeCatalogConfig,
				index,
			)
		}

		if previousIndex, exists := seenCodes[specs[index].Code]; exists {
			return fmt.Errorf(
				"%w: duplicate code %d in spec[%d] and spec[%d]",
				ErrInvalidCodeCatalogConfig,
				specs[index].Code,
				previousIndex,
				index,
			)
		}

		seenCodes[specs[index].Code] = index

		if strings.TrimSpace(specs[index].Message) == "" {
			return fmt.Errorf(
				"%w: spec[%d] message is required",
				ErrInvalidCodeCatalogConfig,
				index,
			)
		}

		scope := strings.TrimSpace(specs[index].Scope)
		if specs[index].ID == "" && specs[index].Name == "" {
			return fmt.Errorf(
				"%w: spec[%d] requires a stable name or full id",
				ErrInvalidCodeCatalogConfig,
				index,
			)
		}

		if specs[index].ID != "" && specs[index].Name != "" {
			wantID := buildCatalogRuleID(config.Module, scope, specs[index].Name)
			if strings.TrimSpace(specs[index].ID) != wantID {
				return fmt.Errorf(
					"%w: spec[%d] id %q conflicts with name-derived id %q",
					ErrInvalidCodeCatalogConfig,
					index,
					specs[index].ID,
					wantID,
				)
			}
		}

		if scope == "" {
			continue
		}

		if !isValidScopeToken(scope) {
			return fmt.Errorf(
				"%w: spec[%d] has invalid scope %q",
				ErrInvalidCodeCatalogConfig,
				index,
				scope,
			)
		}
	}

	for scope := range config.ScopeDescriptions {
		normalized := strings.TrimSpace(scope)
		if normalized == "" {
			return fmt.Errorf(
				"%w: empty scope description key",
				ErrInvalidCodeCatalogConfig,
			)
		}

		if !isValidScopeToken(normalized) {
			return fmt.Errorf(
				"%w: invalid scope description key %q",
				ErrInvalidCodeCatalogConfig,
				normalized,
			)
		}
	}

	return nil
}

// normalizeCodeCatalogConfig validates and normalizes catalog config.
func normalizeCodeCatalogConfig(config CodeCatalogConfig) (CodeCatalogConfig, error) {
	out := config
	out.Module = strings.TrimSpace(out.Module)
	out.CodePrefix = normalizeCodePrefix(out.CodePrefix)
	out.ModuleName = strings.TrimSpace(out.ModuleName)
	out.ModuleDescription = strings.TrimSpace(out.ModuleDescription)
	out.ModuleDocumentationURL = strings.TrimSpace(out.ModuleDocumentationURL)

	if hasControlCharacters(out.ModuleDocumentationURL) {
		return CodeCatalogConfig{}, fmt.Errorf(
			"%w: module documentation url has control characters",
			ErrInvalidCodeCatalogConfig,
		)
	}

	scopeDescriptions, err := normalizeScopeDescriptions(out.ScopeDescriptions)
	if err != nil {
		return CodeCatalogConfig{}, err
	}

	out.ScopeDescriptions = scopeDescriptions
	if out.FileKinds != nil {
		out.FileKinds = NormalizeFileKinds(out.FileKinds)
		if out.FileKinds == nil {
			out.FileKinds = []FileKind{}
		}
	}

	if out.Module == "" {
		return CodeCatalogConfig{}, fmt.Errorf(
			"%w: module is required",
			ErrInvalidCodeCatalogConfig,
		)
	}

	if !isValidModuleID(out.Module) {
		return CodeCatalogConfig{}, fmt.Errorf(
			"%w: invalid module %q",
			ErrInvalidCodeCatalogConfig,
			out.Module,
		)
	}

	if out.CodePrefix == "" {
		return CodeCatalogConfig{}, fmt.Errorf(
			"%w: code prefix is required",
			ErrInvalidCodeCatalogConfig,
		)
	}

	if err := ValidateCodePrefix(out.CodePrefix); err != nil {
		return CodeCatalogConfig{}, fmt.Errorf(
			"%w: %w",
			ErrInvalidCodeCatalogConfig,
			err,
		)
	}

	return out, nil
}

// normalizeScopeDescriptions validates and normalizes scope descriptions map.
func normalizeScopeDescriptions(
	value map[string]string,
) (map[string]string, error) {
	if len(value) == 0 {
		return nil, nil
	}

	out := make(map[string]string, len(value))
	for key, description := range value {
		normalizedKey := strings.TrimSpace(key)
		if normalizedKey == "" {
			return nil, fmt.Errorf("%w: empty scope description key", ErrInvalidCodeCatalogConfig)
		}

		if _, exists := out[normalizedKey]; exists {
			return nil, fmt.Errorf("%w: duplicate normalized scope key %q", ErrInvalidCodeCatalogConfig, normalizedKey)
		}

		out[normalizedKey] = strings.TrimSpace(description)
	}

	return out, nil
}

// cloneCodeSpecs returns detached catalog rows.
func cloneCodeSpecs(specs []CodeSpec) ([]CodeSpec, error) {
	if specs == nil {
		return nil, nil
	}

	out := make([]CodeSpec, len(specs))
	for index := range specs {
		cloned, err := cloneOneCodeSpec(&specs[index])
		if err != nil {
			return nil, fmt.Errorf("spec[%d]: %w", index, err)
		}

		out[index] = cloned
	}

	return out, nil
}

// cloneOneCodeSpec detaches mutable row data from its caller.
func cloneOneCodeSpec(spec *CodeSpec) (CodeSpec, error) {
	out := *spec
	out.Enabled = cloneBool(spec.Enabled)

	if len(spec.References) > 0 {
		out.References = slices.Clone(spec.References)
	}

	if spec.FileKinds != nil {
		out.FileKinds = append([]FileKind{}, spec.FileKinds...)
	}

	if spec.Options != nil {
		options, err := CloneOptions(spec.Options)
		if err != nil {
			return CodeSpec{}, err
		}

		out.Options = options
	}

	return out, nil
}

// codeSpecToRule builds and validates the final rule metadata for one row.
func codeSpecToRule(config CodeCatalogConfig, spec *CodeSpec) (RuleSpec, error) {
	scope := strings.TrimSpace(spec.Scope)

	name := strings.TrimSpace(spec.Name)
	id := strings.TrimSpace(spec.ID)

	if id == "" {
		id = buildCatalogRuleID(config.Module, scope, name)
	}

	scopeDescription := strings.TrimSpace(spec.ScopeDescription)
	if scopeDescription == "" {
		scopeDescription = strings.TrimSpace(config.ScopeDescriptions[scope])
	}

	publicCode := strings.TrimSpace(spec.PublicCode)
	if publicCode == "" {
		publicCode = applyCodePrefix(config.CodePrefix, spec.Code)
	}

	fileKinds := config.FileKinds
	if spec.FileKinds != nil {
		fileKinds = spec.FileKinds
	}

	rule := RuleSpec{
		ID:               id,
		Module:           config.Module,
		Scope:            scope,
		ScopeDescription: scopeDescription,
		Code:             publicCode,
		Message:          strings.TrimSpace(spec.Message),
		Description:      strings.TrimSpace(spec.Description),
		References:       spec.References,
		DefaultSeverity:  spec.Severity,
		DefaultEnabled:   spec.Enabled,
		DefaultOptions:   spec.Options,
		FileKinds:        fileKinds,
		Deprecated:       spec.Deprecated,
	}

	return CloneRuleSpec(rule)
}

// buildCatalogRuleID combines validated module, scope and stable name tokens.
func buildCatalogRuleID(module string, scope string, name string) string {
	parts := []string{strings.TrimSpace(module)}
	if scope = strings.TrimSpace(scope); scope != "" {
		parts = append(parts, scope)
	}

	if name = strings.TrimSpace(name); name != "" {
		parts = append(parts, name)
	}

	return strings.Join(parts, ".")
}
