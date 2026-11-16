// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/woozymasta/lintkit/lint"
)

// Unwrap returns the underlying runner error.
func (item RuleError) Unwrap() error {
	return item.Cause
}

// Error returns compact rule runtime error text.
func (item RuleError) Error() string {
	if item.RuleID == "" {
		if item.Cause == nil {
			return ""
		}

		return item.Cause.Error()
	}

	if item.Cause == nil {
		return item.RuleID
	}

	return item.RuleID + ": " + item.Cause.Error()
}

// Rule returns one registered rule metadata by ID.
func (engine *Engine) Rule(id string) (lint.RuleSpec, bool) {
	if engine == nil {
		return lint.RuleSpec{}, false
	}

	key := strings.TrimSpace(id)
	if key == "" {
		return lint.RuleSpec{}, false
	}

	return engine.registry.Rule(key)
}

// Rules returns deterministic sorted list of all registered rule specs.
func (engine *Engine) Rules() []lint.RuleSpec {
	if engine == nil {
		return nil
	}

	return engine.registry.Rules()
}

// Snapshot returns deterministic export snapshot.
func (engine *Engine) Snapshot() lint.RegistrySnapshot {
	if engine == nil {
		return lint.RegistrySnapshot{}
	}

	return engine.registry.Snapshot()
}

// ExportJSON returns engine registry snapshot encoded as JSON.
func (engine *Engine) ExportJSON(pretty bool) ([]byte, error) {
	if engine == nil {
		return nil, ErrNilEngine
	}

	return engine.registry.ExportJSON(pretty)
}

// JoinErrors joins rule runtime errors into one aggregated error.
func (result RunResult) JoinErrors() error {
	if len(result.RuleErrors) == 0 {
		return nil
	}

	errs := make([]error, 0, len(result.RuleErrors))
	for index := range result.RuleErrors {
		errs = append(errs, result.RuleErrors[index])
	}

	return errors.Join(errs...)
}

// DiagnosticCount returns diagnostic count by severity.
func (result RunResult) DiagnosticCount(severity lint.Severity) int {
	count := 0

	for index := range result.Diagnostics {
		if result.Diagnostics[index].Severity == severity {
			count++
		}
	}

	return count
}

// SortDiagnostics applies deterministic diagnostics order.
func (result *RunResult) SortDiagnostics() {
	if result == nil || len(result.Diagnostics) == 0 {
		return
	}

	slices.SortStableFunc(result.Diagnostics, func(left lint.Diagnostic, right lint.Diagnostic) int {
		if left.Path != right.Path {
			if left.Path < right.Path {
				return -1
			}

			return 1
		}

		if left.Start.Line != right.Start.Line {
			if left.Start.Line < right.Start.Line {
				return -1
			}

			return 1
		}

		if left.Start.Column != right.Start.Column {
			if left.Start.Column < right.Start.Column {
				return -1
			}

			return 1
		}

		if left.Start.Offset != right.Start.Offset {
			if left.Start.Offset < right.Start.Offset {
				return -1
			}

			return 1
		}

		if left.RuleID != right.RuleID {
			if left.RuleID < right.RuleID {
				return -1
			}

			return 1
		}

		if left.Code != right.Code {
			return strings.Compare(left.Code, right.Code)
		}

		return strings.Compare(left.Message, right.Message)
	})
}

// newUnpublishedEngine allocates mutable state used only during construction.
func newUnpublishedEngine() *Engine {
	return &Engine{
		runners:  make(map[string]lint.RuleRunner),
		registry: NewRegistry(),
	}
}

// registerRunners validates and registers executable rules during construction.
func (engine *Engine) registerRunners(runners ...lint.RuleRunner) error {
	if engine == nil {
		return ErrNilEngine
	}

	if len(runners) == 0 {
		return nil
	}

	// runnerPair keeps normalized metadata paired with its runner until registration succeeds.
	type runnerPair struct {
		Runner lint.RuleRunner // Runner is the original implementation accepted by the engine.
		Spec   lint.RuleSpec   // Spec is its normalized metadata used for registration and lookup.
	}

	normalized := make([]runnerPair, 0, len(runners))
	seen := make(map[string]struct{}, len(runners))

	for index := range runners {
		if isNilRuleRunner(runners[index]) {
			return fmt.Errorf("%w at index %d", ErrNilRuleRunner, index)
		}

		spec := runners[index].RuleSpec()

		normalizedSpec, err := normalizeRuleSpec(&spec)
		if err != nil {
			return fmt.Errorf("runner[%d]: %w", index, err)
		}

		if _, exists := seen[normalizedSpec.ID]; exists {
			return fmt.Errorf("%w: %q", ErrDuplicateRuleID, normalizedSpec.ID)
		}

		seen[normalizedSpec.ID] = struct{}{}
		normalized = append(normalized, runnerPair{
			Runner: runners[index],
			Spec:   normalizedSpec,
		})
	}

	for index := range normalized {
		if _, exists := engine.runners[normalized[index].Spec.ID]; exists {
			return fmt.Errorf("%w: %q", ErrDuplicateRuleID, normalized[index].Spec.ID)
		}
	}

	specs := make([]lint.RuleSpec, 0, len(normalized))
	for index := range normalized {
		specs = append(specs, normalized[index].Spec)
	}

	if err := engine.registry.RegisterMany(specs...); err != nil {
		return err
	}

	for index := range normalized {
		engine.runners[normalized[index].Spec.ID] = normalized[index].Runner
	}

	engine.runtimeFinalized = false

	return nil
}

// registerDiagnostics validates metadata-only rules during construction.
func (engine *Engine) registerDiagnostics(specs ...lint.RuleSpec) error {
	if engine == nil {
		return ErrNilEngine
	}

	if len(specs) == 0 {
		return nil
	}

	normalized := make([]lint.RuleSpec, len(specs))
	for index := range specs {
		item, err := normalizeRuleSpec(&specs[index])
		if err != nil {
			return fmt.Errorf("diagnostic[%d]: %w", index, err)
		}

		normalized[index] = item
	}

	if err := engine.registry.RegisterMany(normalized...); err != nil {
		return err
	}

	engine.runtimeFinalized = false

	return nil
}

// registerModule validates module metadata during construction.
func (engine *Engine) registerModule(spec lint.ModuleSpec) error {
	if engine == nil {
		return ErrNilEngine
	}

	return engine.registry.RegisterModule(spec)
}

// runRuleCheckSafely executes runner check and converts panic to runtime error.
func runRuleCheckSafely(
	ctx context.Context,
	runner lint.RuleRunner,
	runContext *lint.RuleContext,
	emit lint.DiagnosticEmit,
) (runErr error) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}

		recoveredErr, ok := recovered.(error)
		if ok {
			runErr = fmt.Errorf("%w: %w", ErrRuleRunnerPanic, recoveredErr)

			return
		}

		runErr = fmt.Errorf("%w: %v", ErrRuleRunnerPanic, recovered)
	}()

	return runner.Check(ctx, runContext, emit)
}

// finalizeRuntimeRunners builds immutable lookup indexes after registration.
func (engine *Engine) finalizeRuntimeRunners() {
	if engine == nil || engine.runtimeFinalized {
		return
	}

	rules := engine.registry.Rules()
	orderedRuntime := make([]runtimeRule, 0, len(engine.runners))
	runtimeByID := make(map[string]runtimeRule, len(engine.runners))

	for index := range rules {
		ruleID := rules[index].ID
		runner, exists := engine.runners[ruleID]

		if !exists {
			continue
		}

		spec := engine.registry.rulePointer(ruleID)
		if spec == nil {
			continue
		}

		item := runtimeRule{
			Runner: runner,
			Spec:   spec,
		}
		orderedRuntime = append(orderedRuntime, item)
		runtimeByID[ruleID] = item
	}

	engine.orderedRuntimeRules = orderedRuntime
	engine.runtimeByID = runtimeByID
	ruleByID := make(map[string]*lint.RuleSpec, len(rules))

	for index := range rules {
		if spec := engine.registry.rulePointer(rules[index].ID); spec != nil {
			ruleByID[rules[index].ID] = spec
		}
	}

	engine.ruleByID = ruleByID
	engine.runtimeFinalized = true
}

// suppressionDecision returns suppression decision for one diagnostic.
func suppressionDecision(
	suppressions lint.SuppressionSet,
	diagnostic *lint.Diagnostic,
) lint.SuppressionDecision {
	if suppressions == nil {
		return lint.SuppressionDecision{}
	}

	decision := suppressions.DecideSuppression(
		diagnostic.RuleID,
		diagnostic.Path,
		diagnostic.Start,
		diagnostic.End,
	)
	if !decision.Suppressed {
		return decision
	}

	decision.Scope = lint.NormalizeSuppressionScope(decision.Scope)

	return decision
}

// newSuppressionHit builds one suppression audit entry from diagnostic.
func newSuppressionHit(
	diagnostic *lint.Diagnostic,
	decision lint.SuppressionDecision,
) lint.SuppressionHit {
	return lint.SuppressionHit{
		RuleID:    diagnostic.RuleID,
		Path:      diagnostic.Path,
		Start:     diagnostic.Start,
		End:       diagnostic.End,
		Scope:     lint.NormalizeSuppressionScope(decision.Scope),
		Reason:    strings.TrimSpace(decision.Reason),
		Source:    strings.TrimSpace(decision.Source),
		ExpiresAt: strings.TrimSpace(decision.ExpiresAt),
	}
}
