// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package lint

import (
	"fmt"
	"reflect"
)

// Registrar accepts module metadata, analyzer diagnostics metadata and runners.
type Registrar interface {
	RegisterModule(spec ModuleSpec) error
	RegisterDiagnostics(specs ...RuleSpec) error
	RegisterRunners(runners ...RuleRunner) error
}

// Provider contributes validated metadata or executable rules to an engine.
type Provider interface {
	Register(registrar Registrar) error
}

// ProviderFunc adapts a function to the [Provider] contract.
type ProviderFunc func(registrar Registrar) error

// Register forwards registration to the wrapped function.
func (provider ProviderFunc) Register(registrar Registrar) error {
	if provider == nil {
		return ErrNilRuleProvider
	}

	if registrar == nil {
		return ErrNilRuleRegistrar
	}

	return provider(registrar)
}

// ComposeProviders registers providers in declaration order through one registrar.
func ComposeProviders(providers ...Provider) Provider {
	return ProviderFunc(func(registrar Registrar) error {
		if registrar == nil {
			return ErrNilRuleRegistrar
		}

		for index, provider := range providers {
			if isNilProvider(provider) {
				return fmt.Errorf("provider[%d]: %w", index, ErrNilRuleProvider)
			}

			if err := provider.Register(registrar); err != nil {
				return fmt.Errorf("provider[%d]: %w", index, err)
			}
		}

		return nil
	})
}

// isNilProvider detects nil values stored inside an interface.
func isNilProvider(provider Provider) bool {
	if provider == nil {
		return true
	}

	value := reflect.ValueOf(provider)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()

	default:
		return false
	}
}
