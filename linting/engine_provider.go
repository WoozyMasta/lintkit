// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/woozymasta/lintkit/lint"
)

// engineBuildRegistrar blocks all provider writes once engine construction ends.
type engineBuildRegistrar struct {
	engine *Engine    // engine stores registrations accepted during construction.
	mu     sync.Mutex // mu serializes provider writes with Close.
	closed bool       // closed rejects writes after engine construction finishes.
}

// NewEngine builds an immutable engine through one construction-only registrar.
func NewEngine(providers ...lint.Provider) (*Engine, error) {
	engine := newUnpublishedEngine()
	registrar := &engineBuildRegistrar{engine: engine}

	for index, provider := range providers {
		if isNilProvider(provider) {
			registrar.Close()

			return nil, fmt.Errorf("provider[%d]: %w", index, lint.ErrNilRuleProvider)
		}

		if err := provider.Register(registrar); err != nil {
			registrar.Close()

			return nil, fmt.Errorf("provider[%d]: %w", index, err)
		}
	}

	registrar.Close()
	engine.finalizeRuntimeRunners()

	return engine, nil
}

// RegisterModule adds module metadata while the engine is being built.
func (registrar *engineBuildRegistrar) RegisterModule(spec lint.ModuleSpec) error {
	registrar.mu.Lock()
	defer registrar.mu.Unlock()

	if registrar.closed {
		return ErrRegistrarClosed
	}

	return registrar.engine.registerModule(spec)
}

// RegisterDiagnostics adds metadata-only rules while the engine is being built.
func (registrar *engineBuildRegistrar) RegisterDiagnostics(specs ...lint.RuleSpec) error {
	registrar.mu.Lock()
	defer registrar.mu.Unlock()

	if registrar.closed {
		return ErrRegistrarClosed
	}

	return registrar.engine.registerDiagnostics(specs...)
}

// RegisterRunners adds executable rules while the engine is being built.
func (registrar *engineBuildRegistrar) RegisterRunners(runners ...lint.RuleRunner) error {
	registrar.mu.Lock()
	defer registrar.mu.Unlock()

	if registrar.closed {
		return ErrRegistrarClosed
	}

	return registrar.engine.registerRunners(runners...)
}

// Close makes a retained registrar reject later writes.
func (registrar *engineBuildRegistrar) Close() {
	registrar.mu.Lock()

	registrar.closed = true
	registrar.mu.Unlock()
}

// isNilProvider detects nil interfaces and nil values hidden in interfaces.
func isNilProvider(provider lint.Provider) bool {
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

// isNilRuleRunner detects nil values stored inside a runner interface.
func isNilRuleRunner(runner lint.RuleRunner) bool {
	if runner == nil {
		return true
	}

	value := reflect.ValueOf(runner)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()

	default:
		return false
	}
}
