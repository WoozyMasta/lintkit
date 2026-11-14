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

// RunInput contains borrowed findings and analyzer input for one target.
type RunInput struct {
	// Values is borrowed read-only during Run.
	Values map[string]any `json:"values,omitempty" yaml:"values,omitempty"`

	// Findings are metadata-only findings in caller order.
	Findings []lint.Diagnostic `json:"findings,omitempty" yaml:"findings,omitempty"`

	// Content is borrowed read-only during Run.
	Content []byte `json:"content,omitempty" yaml:"content,omitempty"`
}

// PreparedRun captures target eligibility and selected executable rules.
type PreparedRun struct {
	profile        *Profile                // Immutable owning profile.
	selected       map[string]struct{}     // Selected metadata IDs, when explicitly set.
	decisions      map[string]RuleDecision // Lazy per-target rule decisions.
	matcherResults map[int]bool            // Cached path matcher results by compiled entry.
	target         lint.Target             // Prepared target identity.
	rules          []runtimeRule           // Selected executable rules in stable order.
	options        RunOptions              // Detached execution option values.
	pathEnabled    bool                    // Global target path eligibility.
	used           bool                    // Whether the single-use plan has started Run.
}

// preparedEmitter validates runner findings and appends accepted findings to the run result.
type preparedEmitter struct {
	ctx              context.Context // Active caller context.
	plan             *PreparedRun    // Run plan used for target normalization.
	result           *RunResult      // Mutable result sink for this synchronous run.
	spec             *lint.RuleSpec  // Registered identity for the active runner.
	severityOverride *lint.Severity  // Explicit policy severity, if present.
	err              error           // First rejected emission error.
}

// Prepare creates a single-use run plan for one target.
func (profile *Profile) Prepare(ctx context.Context, target lint.Target, options RunOptions) (*PreparedRun, error) {
	if profile == nil || profile.engine == nil || profile.policy == nil {
		return nil, ErrNilProfile
	}

	if ctx == nil {
		return nil, ErrNilContext
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	target.Kind = lint.NormalizeFileKind(target.Kind)
	plan := &PreparedRun{
		profile:     profile,
		target:      target,
		options:     options,
		pathEnabled: profile.policy.PathEnabled(target.Path, target.IsDir),
	}

	if profile.policy.HasMatchers {
		plan.matcherResults = make(map[int]bool)
	}

	if options.RuleIDs == nil {
		plan.rules = profile.engine.orderedRuntimeRules

		return plan, nil
	}

	if len(options.RuleIDs) == 0 {
		plan.selected = make(map[string]struct{})

		return plan, nil
	}

	plan.selected = make(map[string]struct{}, len(options.RuleIDs))
	for _, rawID := range options.RuleIDs {
		id := strings.TrimSpace(rawID)
		if !isValidRuleID(id) {
			return nil, fmt.Errorf("%w: invalid selected rule id %q", ErrUnknownRuleID, rawID)
		}

		if _, exists := plan.selected[id]; exists {
			continue
		}

		if profile.engine.ruleByID[id] == nil {
			return nil, fmt.Errorf("%w: %q", ErrUnknownRuleID, id)
		}

		plan.selected[id] = struct{}{}
	}

	ids := make([]string, 0, len(plan.selected))
	for id := range plan.selected {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	plan.rules = make([]runtimeRule, 0, len(ids))
	for _, id := range ids {
		if item, exists := profile.engine.runtimeByID[id]; exists {
			plan.rules = append(plan.rules, item)
		}
	}

	return plan, nil
}

// Decision resolves one rule's settings before analysis.
// A known rule excluded by RunOptions.RuleIDs returns ErrUnknownRuleID.
func (plan *PreparedRun) Decision(ctx context.Context, ruleID string) (RuleDecision, error) {
	if plan == nil {
		return RuleDecision{}, ErrNilProfile
	}

	if plan.used {
		return RuleDecision{}, ErrPreparedRunUsed
	}

	if plan.decisions == nil {
		plan.decisions = make(map[string]RuleDecision)
	}

	decision, err := plan.resolveDecision(ctx, ruleID)
	if err != nil {
		return RuleDecision{}, err
	}

	return detachRuleDecision(decision)
}

// Run validates and applies findings, then checks selected executable rules.
func (plan *PreparedRun) Run(ctx context.Context, input RunInput) (RunResult, error) {
	if plan == nil {
		return RunResult{}, ErrNilProfile
	}

	if plan.used {
		return RunResult{}, ErrPreparedRunUsed
	}

	plan.used = true

	if ctx == nil {
		return RunResult{}, ErrNilContext
	}

	if err := ctx.Err(); err != nil {
		return RunResult{}, err
	}

	preparedFindings := make([]lint.Diagnostic, len(input.Findings))
	for index, finding := range input.Findings {
		if err := ctx.Err(); err != nil {
			return RunResult{}, err
		}

		normalized, err := plan.validateFinding(finding)
		if err != nil {
			return RunResult{}, fmt.Errorf("findings[%d]: %w", index, err)
		}

		preparedFindings[index] = normalized
	}

	result := RunResult{Diagnostics: preparedFindings[:0]}
	if plan.options.Suppressions != nil {
		result.Suppressed = make([]lint.SuppressionHit, 0)
	}

	if plan.pathEnabled {
		for _, finding := range preparedFindings {
			if err := ctx.Err(); err != nil {
				return RunResult{}, err
			}

			if plan.selected != nil {
				if _, ok := plan.selected[finding.RuleID]; !ok {
					continue
				}
			}

			spec := plan.profile.engine.ruleByID[finding.RuleID]

			decision, err := plan.resolveDecision(ctx, finding.RuleID)
			if err != nil {
				return RunResult{}, err
			}

			if !decision.Enabled ||
				!lint.SupportsNormalizedFileKind(spec.FileKinds, plan.target.Kind) {
				continue
			}

			finding = applyFindingSeverity(finding, *spec, decision.SeverityOverride)
			plan.appendFinding(&result, finding)
		}
	}

	var (
		ruleContext *lint.RuleContext
		emitter     *preparedEmitter
		emit        lint.DiagnosticEmit
	)

	for _, item := range plan.rules {
		if err := ctx.Err(); err != nil {
			return RunResult{}, err
		}

		if !plan.pathEnabled ||
			!lint.SupportsNormalizedFileKind(item.Spec.FileKinds, plan.target.Kind) {
			continue
		}

		decision, err := plan.resolveDecision(ctx, item.Spec.ID)
		if err != nil {
			return RunResult{}, err
		}

		if !decision.Enabled {
			continue
		}

		options, err := lint.CloneOptions(decision.Options)
		if err != nil {
			return RunResult{}, err
		}

		if ruleContext == nil {
			ruleContext = &lint.RuleContext{
				Target:  plan.target,
				Content: input.Content,
				Values:  input.Values,
			}
			emitter = &preparedEmitter{
				ctx:    ctx,
				plan:   plan,
				result: &result,
			}
			emit = emitter.emit
		}

		ruleContext.Options = options
		emitter.spec = item.Spec
		emitter.severityOverride = decision.SeverityOverride
		emitter.err = nil
		runErr := runRuleCheckSafely(ctx, item.Runner, ruleContext, emit)

		if err := ctx.Err(); err != nil {
			return RunResult{}, err
		}

		if emitter.err != nil {
			runErr = emitter.err
		}

		if runErr == nil {
			continue
		}

		result.RuleErrors = append(result.RuleErrors, RuleError{
			RuleID: item.Spec.ID,
			Cause:  runErr,
		})
		if errors.Is(runErr, context.Canceled) ||
			errors.Is(runErr, context.DeadlineExceeded) {
			return RunResult{}, runErr
		}

		if plan.options.StopOnRuleError {
			break
		}
	}

	if err := ctx.Err(); err != nil {
		return RunResult{}, err
	}

	return result, nil
}

// resolveDecision evaluates or reads one cached decision inside the run plan.
func (plan *PreparedRun) resolveDecision(ctx context.Context, ruleID string) (RuleDecision, error) {
	if ctx == nil {
		return RuleDecision{}, ErrNilContext
	}

	if err := ctx.Err(); err != nil {
		return RuleDecision{}, err
	}

	id := strings.TrimSpace(ruleID)
	if id == "" {
		return RuleDecision{}, fmt.Errorf("%w: empty rule id", ErrUnknownRuleID)
	}

	if plan.decisions != nil {
		if decision, ok := plan.decisions[id]; ok {
			return decision, nil
		}
	}

	spec := plan.profile.engine.ruleByID[id]
	if spec == nil {
		return RuleDecision{}, fmt.Errorf("%w: %q", ErrUnknownRuleID, id)
	}

	if plan.selected != nil {
		if _, ok := plan.selected[id]; !ok {
			return RuleDecision{}, fmt.Errorf("%w: %q was not selected", ErrUnknownRuleID, id)
		}
	}

	decision := plan.profile.policy.resolve(
		*spec, plan.target.Path, plan.target.IsDir, plan.matcherResults,
	)
	if !plan.pathEnabled {
		decision.Enabled = false
	}

	if !lint.SupportsNormalizedFileKind(spec.FileKinds, plan.target.Kind) {
		decision.Enabled = false
	}

	if plan.decisions != nil {
		plan.decisions[id] = decision
	}

	return decision, nil
}

// detachRuleDecision copies mutable decision values across the API boundary.
func detachRuleDecision(decision RuleDecision) (RuleDecision, error) {
	options, err := lint.CloneOptions(decision.Options)
	if err != nil {
		return RuleDecision{}, err
	}

	decision.Options = options
	decision.SeverityOverride = cloneSeverityPtr(decision.SeverityOverride)

	return decision, nil
}

// validateFinding checks metadata-only identity and normalizes primary location.
func (plan *PreparedRun) validateFinding(finding lint.Diagnostic) (lint.Diagnostic, error) {
	finding = cloneFindingSlices(finding)
	id := strings.TrimSpace(finding.RuleID)

	if id == "" {
		return lint.Diagnostic{}, fmt.Errorf("%w: rule id is empty", ErrInvalidDiagnosticIdentity)
	}

	spec := plan.profile.engine.ruleByID[id]
	if spec == nil {
		return lint.Diagnostic{}, fmt.Errorf("%w: unknown rule %q", ErrInvalidDiagnosticIdentity, id)
	}

	if _, executable := plan.profile.engine.runners[id]; executable {
		return lint.Diagnostic{}, fmt.Errorf("%w: %q is runner-backed", ErrInvalidDiagnosticIdentity, id)
	}

	if finding.Code != "" && finding.Code != spec.Code {
		return lint.Diagnostic{}, fmt.Errorf(
			"%w: rule %q has code %q, want %q",
			ErrInvalidDiagnosticIdentity,
			id,
			finding.Code,
			spec.Code,
		)
	}

	if finding.Severity != "" && !isSupportedSeverity(finding.Severity) {
		return lint.Diagnostic{}, fmt.Errorf("%w: invalid severity %q", ErrInvalidFinding, finding.Severity)
	}

	if finding.Message == "" {
		finding.Message = spec.Message
	}

	if finding.Message == "" {
		return lint.Diagnostic{}, fmt.Errorf("%w: message is empty", ErrInvalidFinding)
	}

	finding.RuleID = id
	finding.Code = spec.Code

	return normalizeFindingLocation(finding, plan.target.Path)
}

// validateDiagnosticShape validates optional metadata and source ranges.
func validateDiagnosticShape(finding lint.Diagnostic) error {
	if err := validatePosition(finding.Start); err != nil {
		return err
	}

	if err := validatePosition(finding.End); err != nil {
		return err
	}

	if rangePrecedes(finding.Start, finding.End) {
		return fmt.Errorf("%w: end precedes start", ErrInvalidFinding)
	}

	for _, tag := range finding.Tags {
		if tag != lint.DiagnosticTagDeprecated && tag != lint.DiagnosticTagUnnecessary {
			return fmt.Errorf("%w: unknown diagnostic tag %q", ErrInvalidFinding, tag)
		}
	}

	for index := range finding.RelatedLocations {
		location := finding.RelatedLocations[index]
		if err := validatePosition(location.Start); err != nil {
			return err
		}

		if err := validatePosition(location.End); err != nil {
			return err
		}

		if rangePrecedes(location.Start, location.End) {
			return fmt.Errorf("%w: related end precedes start", ErrInvalidFinding)
		}

		if location.Path != "" && location.Start.File != "" && location.Start.File != location.Path {
			return fmt.Errorf("%w: related start path mismatch", ErrInvalidFinding)
		}

		if location.Path != "" && location.End.File != "" && location.End.File != location.Path {
			return fmt.Errorf("%w: related end path mismatch", ErrInvalidFinding)
		}

		if location.Path == "" && location.Start.File != "" && location.End.File != "" &&
			location.Start.File != location.End.File {
			return fmt.Errorf("%w: conflicting related paths", ErrInvalidFinding)
		}
	}

	return nil
}

// normalizeFindingLocation validates and normalizes primary and related paths.
func normalizeFindingLocation(finding lint.Diagnostic, targetPath string) (lint.Diagnostic, error) {
	if err := validateDiagnosticShape(finding); err != nil {
		return lint.Diagnostic{}, err
	}

	path := finding.Path
	if path == "" {
		path = finding.Start.File
	}

	if path == "" {
		path = finding.End.File
	}

	if path == "" {
		path = targetPath
	}

	for _, posPath := range []string{finding.Start.File, finding.End.File} {
		if posPath != "" && posPath != path {
			return lint.Diagnostic{}, fmt.Errorf("%w: conflicting primary paths", ErrInvalidFinding)
		}
	}

	finding.Path = path
	if hasPosition(finding.Start) {
		finding.Start.File = path
	}

	if hasPosition(finding.End) {
		finding.End.File = path
	}

	if isZeroPosition(finding.End) {
		finding.End = finding.Start
	}

	normalizeRelatedLocations(finding.RelatedLocations, path)

	return finding, nil
}

// rangePrecedes reports whether comparable nonzero coordinates are reversed.
func rangePrecedes(start, end lint.Position) bool {
	if start.Offset > 0 && end.Offset > 0 && end.Offset < start.Offset {
		return true
	}

	if start.Line > 0 && end.Line > 0 {
		if end.Line != start.Line {
			return end.Line < start.Line
		}

		if start.Column > 0 && end.Column > 0 {
			return end.Column < start.Column
		}
	}

	return false
}

// validatePosition checks source coordinate bounds.
func validatePosition(position lint.Position) error {
	if position.Line < 0 || position.Column < 0 || position.Offset < 0 {
		return fmt.Errorf("%w: negative source coordinate", ErrInvalidFinding)
	}

	return nil
}

// hasPosition reports whether a position includes source coordinates.
func hasPosition(position lint.Position) bool {
	return position.Line != 0 || position.Column != 0 || position.Offset != 0 || position.File != ""
}

// isZeroPosition reports whether a source range endpoint is unspecified.
func isZeroPosition(position lint.Position) bool {
	return position.File == "" && position.Line == 0 && position.Column == 0 && position.Offset == 0
}

// cloneFindingSlices detaches optional slice metadata from borrowed input.
func cloneFindingSlices(finding lint.Diagnostic) lint.Diagnostic {
	finding.Tags = append([]lint.DiagnosticTag(nil), finding.Tags...)
	finding.RelatedLocations = append([]lint.RelatedLocation(nil), finding.RelatedLocations...)

	return finding
}

// normalizeRelatedLocations fills absent secondary paths from the target.
func normalizeRelatedLocations(locations []lint.RelatedLocation, targetPath string) {
	for index := range locations {
		location := &locations[index]
		if location.Path == "" {
			location.Path = location.Start.File
		}

		if location.Path == "" {
			location.Path = location.End.File
		}

		if location.Path == "" {
			location.Path = targetPath
		}

		if hasPosition(location.Start) && location.Start.File == "" {
			location.Start.File = location.Path
		}

		if hasPosition(location.End) && location.End.File == "" {
			location.End.File = location.Path
		}

		if isZeroPosition(location.End) {
			location.End = location.Start
		}
	}
}

// applyFindingSeverity chooses policy, native, registered, then warning severity.
func applyFindingSeverity(finding lint.Diagnostic, spec lint.RuleSpec, override *lint.Severity) lint.Diagnostic {
	if override != nil {
		finding.Severity = *override

		return finding
	}

	if finding.Severity != "" {
		return finding
	}

	if spec.DefaultSeverity != "" {
		finding.Severity = spec.DefaultSeverity
	} else {
		finding.Severity = lint.SeverityWarning
	}

	return finding
}

// appendFinding applies suppression and stores one normalized finding.
func (plan *PreparedRun) appendFinding(result *RunResult, finding lint.Diagnostic) {
	decision := suppressionDecision(plan.options.Suppressions, finding)
	if decision.Suppressed {
		result.Suppressed = append(result.Suppressed, newSuppressionHit(finding, decision))

		return
	}

	result.Diagnostics = append(result.Diagnostics, finding)
}

// emit validates and normalizes a finding emitted by the active runner.
func (emitter *preparedEmitter) emit(finding lint.Diagnostic) {
	if emitter.err != nil {
		return
	}

	if err := emitter.ctx.Err(); err != nil {
		emitter.err = err

		return
	}

	if finding.RuleID != "" && finding.RuleID != emitter.spec.ID {
		emitter.err = fmt.Errorf(
			"%w: runner %q emitted rule %q",
			ErrInvalidDiagnosticIdentity, emitter.spec.ID, finding.RuleID,
		)

		return
	}

	if finding.Code != "" && finding.Code != emitter.spec.Code {
		emitter.err = fmt.Errorf(
			"%w: runner %q emitted code %q",
			ErrInvalidDiagnosticIdentity, emitter.spec.ID, finding.Code,
		)

		return
	}

	finding.RuleID = emitter.spec.ID
	finding.Code = emitter.spec.Code

	if finding.Message == "" {
		finding.Message = emitter.spec.Message
	}

	finding, err := emitter.plan.validateRunnerFinding(finding)
	if err != nil {
		emitter.err = err

		return
	}

	finding = applyFindingSeverity(finding, *emitter.spec, emitter.severityOverride)
	emitter.plan.appendFinding(emitter.result, finding)
}

// validateRunnerFinding normalizes a runner finding without metadata-only rules restriction.
func (plan *PreparedRun) validateRunnerFinding(finding lint.Diagnostic) (lint.Diagnostic, error) {
	finding = cloneFindingSlices(finding)
	if finding.Severity != "" && !isSupportedSeverity(finding.Severity) {
		return lint.Diagnostic{}, fmt.Errorf(
			"%w: invalid severity %q",
			ErrInvalidFinding, finding.Severity,
		)
	}

	if finding.Message == "" {
		return lint.Diagnostic{}, fmt.Errorf(
			"%w: message is empty",
			ErrInvalidFinding,
		)
	}

	return normalizeFindingLocation(finding, plan.target.Path)
}
