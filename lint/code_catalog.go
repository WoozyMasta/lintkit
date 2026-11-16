// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import "fmt"

// CodeCatalogConfig stores code catalog behavior settings.
type CodeCatalogConfig struct {
	// ScopeDescriptions stores optional documentation by scope token.
	ScopeDescriptions map[string]string

	// Module is required stable module namespace for rule IDs.
	Module string

	// CodePrefix is required stable exported code prefix.
	// Example: "RVCFG" => exported codes "RVCFG2001", "RVCFG3017".
	CodePrefix string

	// ModuleName is optional human-readable module display name.
	ModuleName string

	// ModuleDescription is optional module-level documentation text.
	ModuleDescription string

	// ModuleDocumentationURL links to general module documentation.
	ModuleDocumentationURL string

	// FileKinds defines defaults inherited by rows with nil FileKinds.
	FileKinds []FileKind
}

// CodeCatalog stores module-local stable code metadata helpers.
type CodeCatalog struct {
	// byCode stores final validated rule metadata by module-local code.
	byCode map[Code]RuleSpec

	// specByCode stores detached catalog rows by module-local code.
	specByCode map[Code]CodeSpec

	// codePrefix stores optional exported code prefix.
	codePrefix string

	// moduleDescription stores optional module-level documentation text.
	moduleDescription string

	// moduleDocumentationURL stores an optional general documentation address.
	moduleDocumentationURL string

	// moduleName stores optional module display name.
	moduleName string

	// module stores stable module namespace for rule IDs.
	module string

	// scopeDescriptions stores normalized scope descriptions by scope token.
	scopeDescriptions map[string]string

	// specs stores stable catalog rows in source order.
	specs []CodeSpec

	// rules stores final metadata in source order.
	rules []RuleSpec
}

// NewCodeCatalog builds reusable catalog helper from config and code metadata.
func NewCodeCatalog(
	config CodeCatalogConfig,
	specs []CodeSpec,
) (CodeCatalog, error) {
	normalizedConfig, err := normalizeCodeCatalogConfig(config)
	if err != nil {
		return CodeCatalog{}, err
	}

	copiedSpecs, err := cloneCodeSpecs(specs)
	if err != nil {
		return CodeCatalog{}, err
	}

	if err := validateCodeCatalogSpecs(normalizedConfig, copiedSpecs); err != nil {
		return CodeCatalog{}, err
	}

	byCode := make(map[Code]RuleSpec, len(copiedSpecs))
	specByCode := make(map[Code]CodeSpec, len(copiedSpecs))
	rules := make([]RuleSpec, 0, len(copiedSpecs))
	seenIDs := make(map[string]struct{}, len(copiedSpecs))
	seenCodes := make(map[string]struct{}, len(copiedSpecs))

	for index := range copiedSpecs {
		rule, err := codeSpecToRule(normalizedConfig, &copiedSpecs[index])
		if err != nil {
			return CodeCatalog{}, fmt.Errorf("spec[%d]: %w", index, err)
		}

		if _, exists := seenIDs[rule.ID]; exists {
			return CodeCatalog{}, fmt.Errorf(
				"%w: duplicate rule id %q",
				ErrInvalidCodeCatalogConfig,
				rule.ID,
			)
		}

		seenIDs[rule.ID] = struct{}{}

		if rule.Code != "" {
			if _, exists := seenCodes[rule.Code]; exists {
				return CodeCatalog{}, fmt.Errorf(
					"%w: duplicate public code %q",
					ErrInvalidCodeCatalogConfig,
					rule.Code,
				)
			}

			seenCodes[rule.Code] = struct{}{}
		}

		byCode[copiedSpecs[index].Code] = rule
		specByCode[copiedSpecs[index].Code] = copiedSpecs[index]

		rules = append(rules, rule)
	}

	return CodeCatalog{
		byCode:                 byCode,
		specByCode:             specByCode,
		codePrefix:             normalizedConfig.CodePrefix,
		module:                 normalizedConfig.Module,
		moduleName:             normalizedConfig.ModuleName,
		moduleDescription:      normalizedConfig.ModuleDescription,
		moduleDocumentationURL: normalizedConfig.ModuleDocumentationURL,
		scopeDescriptions:      normalizedConfig.ScopeDescriptions,
		specs:                  copiedSpecs,
		rules:                  rules,
	}, nil
}

// CodeSpecs returns stable code metadata rows copy.
func (catalog CodeCatalog) CodeSpecs() []CodeSpec {
	out, err := cloneCodeSpecs(catalog.specs)
	if err != nil {
		return nil
	}

	return out
}

// ByCode returns code metadata by normalized stable code token.
func (catalog CodeCatalog) ByCode(code Code) (CodeSpec, bool) {
	if code == 0 {
		return CodeSpec{}, false
	}

	spec, ok := catalog.specByCode[code]
	if !ok {
		return CodeSpec{}, false
	}

	spec, err := cloneOneCodeSpec(&spec)

	return spec, err == nil
}

// RuleID returns stable global rule ID mapped from module-local code.
func (catalog CodeCatalog) RuleID(code Code) (string, error) {
	if code == 0 {
		return "", fmt.Errorf("%w: %d", ErrUnknownCodeCatalogCode, code)
	}

	spec, ok := catalog.byCode[code]
	if !ok {
		return "", fmt.Errorf("%w: %d", ErrUnknownCodeCatalogCode, code)
	}

	return spec.ID, nil
}

// Rule returns final validated metadata for a module-local code.
func (catalog CodeCatalog) Rule(code Code) (RuleSpec, bool) {
	spec, ok := catalog.byCode[code]
	if !ok {
		return RuleSpec{}, false
	}

	copySpec, err := CloneRuleSpec(spec)

	return copySpec, err == nil
}

// ModuleSpec returns catalog module metadata descriptor.
func (catalog CodeCatalog) ModuleSpec() ModuleSpec {
	return ModuleSpec{
		ID:               catalog.module,
		Name:             catalog.moduleName,
		Description:      catalog.moduleDescription,
		DocumentationURL: catalog.moduleDocumentationURL,
	}
}

// PublicCode returns the canonical public code for a registered local code.
func (catalog CodeCatalog) PublicCode(code Code) (string, error) {
	spec, ok := catalog.byCode[code]
	if !ok {
		return "", fmt.Errorf("%w: %d", ErrUnknownCodeCatalogCode, code)
	}

	return spec.Code, nil
}

// RuleSpecs returns deterministic lint rule specs from all catalog rows.
func (catalog CodeCatalog) RuleSpecs() []RuleSpec {
	specs := make([]RuleSpec, len(catalog.rules))
	for index := range catalog.rules {
		copySpec, err := CloneRuleSpec(catalog.rules[index])
		if err != nil {
			return nil
		}

		specs[index] = copySpec
	}

	return specs
}

// cloneBool returns detached bool pointer copy.
func cloneBool(value *bool) *bool {
	if value == nil {
		return nil
	}

	out := *value

	return &out
}
