// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"go.yaml.in/yaml/v3"
)

var _ yaml.Marshaler = RunOptions{}

// TestRunOptionsRuleIDsJSONYAMLNilAndEmpty checks that both formats preserve nil and empty rule selections.
func TestRunOptionsRuleIDsJSONYAMLNilAndEmpty(t *testing.T) {
	for _, format := range []string{"json", "yaml"} {
		for _, input := range []RunOptions{
			{}, {RuleIDs: []string{}},
		} {
			var (
				encoded []byte
				err     error
			)

			if format == "json" {
				encoded, err = json.Marshal(input)
			} else {
				encoded, err = yaml.Marshal(input)
			}

			if err != nil {
				t.Fatal(err)
			}

			var output RunOptions

			if format == "json" {
				err = json.Unmarshal(encoded, &output)
			} else {
				err = yaml.Unmarshal(encoded, &output)
			}

			if err != nil {
				t.Fatal(err)
			}

			if (input.RuleIDs == nil) != (output.RuleIDs == nil) {
				t.Errorf(
					"%s roundtrip %q: nil=%t, want nil=%t",
					format, encoded, output.RuleIDs == nil, input.RuleIDs == nil,
				)
			}
		}
	}
}

// TestPreparedRunAppliesMetadataFindingsDirectly
// covers prepared run applies metadata findings directly behavior.
func TestPreparedRunAppliesMetadataFindingsDirectly(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{
		ID:              "module_alpha.native",
		Module:          "module_alpha",
		Message:         "native finding",
		Code:            "ALPHA1001",
		DefaultSeverity: lint.SeverityWarning,
	}

	if err := engine.registerDiagnostics(spec); err != nil {
		t.Fatal(err)
	}

	profile, err := engine.Compile(RunPolicy{
		Entries: []PolicyRuleEntry{{
			Selector: spec.ID,
			Settings: RuleSettings{Severity: lint.SeverityError},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg", Kind: "cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	input := RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:   spec.ID,
			Severity: lint.SeverityInfo,
			Message:  "found",
			Start:    lint.Position{Line: 2, Column: 3},
		}},
	}

	result, err := plan.Run(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 1 {
		t.Fatalf("diagnostics=%d, want 1", len(result.Diagnostics))
	}

	finding := result.Diagnostics[0]
	if finding.Code != spec.Code ||
		finding.Path != "src/file.cfg" ||
		finding.Start.File != finding.Path ||
		finding.Severity != lint.SeverityError {
		t.Fatalf("normalized finding=%+v", finding)
	}
}

// TestPreparedRunRejectsInvalidFindingsAtomically
// covers prepared run rejection of invalid findings atomically.
func TestPreparedRunRejectsInvalidFindingsAtomically(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{
		ID:      "module_alpha.native",
		Module:  "module_alpha",
		Message: "native",
		Code:    "ALPHA1001",
	}

	if err := engine.registerDiagnostics(spec); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)

	plan, err := profile.Prepare(context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(context.Background(), RunInput{Findings: []lint.Diagnostic{
		{RuleID: spec.ID, Message: "valid"},
		{RuleID: spec.ID, Code: "WRONG", Message: "forged"},
	}})
	if !errors.Is(err, ErrInvalidDiagnosticIdentity) {
		t.Fatalf("Run() error=%v", err)
	}

	if len(result.Diagnostics) != 0 {
		t.Fatalf("partial diagnostics=%v", result.Diagnostics)
	}
}

// TestPreparedRunRejectsRunnerBackedFindingsAndBadRanges
// covers prepared run rejection of runner backed findings and bad ranges.
func TestPreparedRunRejectsRunnerBackedFindingsAndBadRanges(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{ID: "module_alpha.runner", Module: "module_alpha", Message: "runner"}

	if err := engine.registerRunners(testRunner{spec: spec}); err != nil {
		t.Fatal(err)
	}

	if err := engine.registerDiagnostics(lint.RuleSpec{
		ID:      "module_alpha.native",
		Module:  "module_alpha",
		Message: "native",
	}); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:  spec.ID,
			Message: "forged",
		}},
	})
	if !errors.Is(err, ErrInvalidDiagnosticIdentity) {
		t.Fatalf("Run(runner-backed finding) error=%v", err)
	}

	plan, err = profile.Prepare(context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:  "module_alpha.native",
			Message: "bad",
			Path:    "a.cfg",
			Start:   lint.Position{File: "b.cfg"},
		}},
	})
	if !errors.Is(err, ErrInvalidFinding) {
		t.Fatalf("Run(conflicting path) error=%v", err)
	}
}

// TestPreparedRunInfersRelatedPathAndRejectsReversedRelatedRange
// covers prepared run inference of related path and rejects reversed related range.
func TestPreparedRunInfersRelatedPathAndRejectsReversedRelatedRange(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{ID: "module_alpha.native", Module: "module_alpha", Message: "native"}

	if err := engine.registerDiagnostics(spec); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "primary.cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(context.Background(), RunInput{Findings: []lint.Diagnostic{{
		RuleID: spec.ID, Message: "found",
		RelatedLocations: []lint.RelatedLocation{{
			Start: lint.Position{File: "secondary.cfg", Line: 3},
			End:   lint.Position{File: "secondary.cfg", Line: 4},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}

	if got := result.Diagnostics[0].RelatedLocations[0].Path; got != "secondary.cfg" {
		t.Fatalf("related path=%q, want secondary.cfg", got)
	}

	plan, err = profile.Prepare(context.Background(), lint.Target{Path: "primary.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = plan.Run(context.Background(), RunInput{Findings: []lint.Diagnostic{{
		RuleID: spec.ID, Message: "bad",
		RelatedLocations: []lint.RelatedLocation{{
			Path:  "secondary.cfg",
			Start: lint.Position{Line: 5, Column: 2},
			End:   lint.Position{Line: 5, Column: 1},
		}},
	}}})
	if !errors.Is(err, ErrInvalidFinding) {
		t.Fatalf("Run(reversed related range) error=%v, want ErrInvalidFinding", err)
	}

	plan, err = profile.Prepare(context.Background(), lint.Target{Path: "primary.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = plan.Run(context.Background(), RunInput{Findings: []lint.Diagnostic{{
		RuleID: spec.ID, Message: "bad offsets",
		Start: lint.Position{Line: 2, Offset: 20},
		End:   lint.Position{Line: 3, Offset: 10},
	}}})
	if !errors.Is(err, ErrInvalidFinding) {
		t.Fatalf("Run(reversed offsets) error=%v, want ErrInvalidFinding", err)
	}
}

// TestPreparedRunOptionsAreDetachedAndValuesAreBorrowedReadOnly
// covers prepared run options are detached and values are borrowed read only behavior.
func TestPreparedRunOptionsAreDetachedAndValuesAreBorrowedReadOnly(t *testing.T) {
	engine := newEngineForTest()
	inputValues := map[string]any{"caller": "untouched"}
	spec := lint.RuleSpec{
		ID:      "module_alpha.runner",
		Module:  "module_alpha",
		Message: "runner",
	}

	if err := engine.registerRunners(testRunner{
		spec: spec,
		run: func(_ context.Context, run *lint.RuleContext, emit lint.DiagnosticEmit) error {
			if run.Values["caller"] != "untouched" {
				emit(lint.Diagnostic{Message: "values changed"})

				return nil
			}

			options := run.Options.(map[string]any)
			if options["limit"] != 7 {
				emit(lint.Diagnostic{Message: "options changed"})

				return nil
			}

			options["limit"] = 99

			emit(lint.Diagnostic{Message: "ok"})

			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	policyOptions := map[string]any{"limit": 7}

	profile, err := engine.Compile(RunPolicy{
		Entries: []PolicyRuleEntry{{
			Selector: spec.ID,
			Settings: RuleSettings{Options: policyOptions},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	policyOptions["limit"] = 100

	for range 2 {
		plan, err := profile.Prepare(
			context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
		)
		if err != nil {
			t.Fatal(err)
		}

		result, err := plan.Run(context.Background(), RunInput{Values: inputValues})
		if err != nil {
			t.Fatal(err)
		}

		if len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != "ok" {
			t.Fatalf("diagnostics=%v", result.Diagnostics)
		}
	}

	if !reflect.DeepEqual(inputValues, map[string]any{"caller": "untouched"}) {
		t.Fatalf("input Values mutated: %v", inputValues)
	}
}

// TestPreparedRunSelectionNilEmptyAndValidation
// covers prepared run selection nil empty and validation behavior.
func TestPreparedRunSelectionNilEmptyAndValidation(t *testing.T) {
	engine := newEngineForTest()
	calls := []string{}

	for _, id := range []string{"module_alpha.a", "module_alpha.b"} {
		if err := engine.registerRunners(testRunner{
			spec: lint.RuleSpec{ID: id, Module: "module_alpha", Message: id},
			run: func(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
				calls = append(calls, id)

				return nil
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	if err := engine.registerDiagnostics(lint.RuleSpec{
		ID: "module_alpha.native", Module: "module_alpha", Message: "native",
	}); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)
	target := lint.Target{Path: "src/file.cfg"}

	plan, err := profile.Prepare(
		context.Background(), target, RunOptions{RuleIDs: []string{"module_alpha.b", "module_alpha.a"}},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:  "module_alpha.native",
			Message: "native",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 0 {
		t.Fatalf("subset selection retained unselected metadata finding: %+v", result.Diagnostics)
	}

	if !reflect.DeepEqual(calls, []string{"module_alpha.a", "module_alpha.b"}) {
		t.Fatalf("calls=%v", calls)
	}

	if _, err := plan.Decision(context.Background(), "module_alpha.c"); !errors.Is(err, ErrPreparedRunUsed) {
		t.Fatalf("Decision after Run() error=%v, want ErrPreparedRunUsed", err)
	}

	plan, err = profile.Prepare(
		context.Background(), target, RunOptions{RuleIDs: []string{"module_alpha.a"}},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := plan.Decision(context.Background(), "module_alpha.b"); !errors.Is(err, ErrUnknownRuleID) {
		t.Fatalf("Decision for unselected rule error=%v, want ErrUnknownRuleID", err)
	}

	calls = nil

	plan, err = profile.Prepare(context.Background(), target, RunOptions{RuleIDs: []string{}})
	if err != nil {
		t.Fatal(err)
	}

	result, err = plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:  "module_alpha.native",
			Message: "native",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 0 {
		t.Fatalf("empty selection retained metadata finding: %+v", result.Diagnostics)
	}

	if len(calls) != 0 {
		t.Fatalf("empty selection invoked runners: %v", calls)
	}

	plan, err = profile.Prepare(context.Background(), target, RunOptions{RuleIDs: []string{"module_alpha.native"}})
	if err != nil {
		t.Fatal(err)
	}

	result, err = plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:  "module_alpha.native",
			Message: "native",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 1 || result.Diagnostics[0].RuleID != "module_alpha.native" {
		t.Fatalf("selected metadata finding result=%+v", result.Diagnostics)
	}

	if _, err := profile.Prepare(
		context.Background(),
		target,
		RunOptions{RuleIDs: []string{""}},
	); !errors.Is(err, ErrUnknownRuleID) {
		t.Fatalf("blank ID error=%v", err)
	}

	for _, id := range []string{"module_alpha.bad id", "module_alpha..bad", "module_alpha.bad."} {
		if _, err := profile.Prepare(
			context.Background(), target, RunOptions{RuleIDs: []string{id}},
		); !errors.Is(err, ErrUnknownRuleID) {
			t.Errorf("Prepare(RuleIDs=%q) error=%v, want ErrUnknownRuleID", id, err)
		}
	}
}

// TestPreparedRunSingleUseAndCancellation covers prepared run single use of and cancellation.
func TestPreparedRunSingleUseAndCancellation(t *testing.T) {
	engine := newEngineForTest()
	profile := mustCompileTestProfile(t, engine)
	target := lint.Target{Path: "src/file.cfg"}
	//nolint:staticcheck // nil is the value this test verifies is rejected.
	if _, err := profile.Prepare(nil, target, RunOptions{}); !errors.Is(err, ErrNilContext) {
		t.Fatalf("Prepare(nil) error=%v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := profile.Prepare(ctx, target, RunOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Prepare(canceled) error=%v", err)
	}

	plan, err := profile.Prepare(context.Background(), target, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := plan.Run(context.Background(), RunInput{}); err != nil {
		t.Fatal(err)
	}

	if _, err := plan.Run(context.Background(), RunInput{}); !errors.Is(err, ErrPreparedRunUsed) {
		t.Fatalf("second Run() error=%v", err)
	}
}

// TestPreparedRunRuleErrorsUnwrapAndContinue covers prepared run rule errors unwrap and continue behavior.
func TestPreparedRunRuleErrorsUnwrapAndContinue(t *testing.T) {
	engine := newEngineForTest()
	wantErr := errors.New("runner failure")

	if err := engine.registerRunners(testRunner{
		spec: lint.RuleSpec{
			ID:      "module_alpha.runner",
			Module:  "module_alpha",
			Message: "runner",
		},
		run: func(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
			return wantErr
		},
	}); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(context.Background(), RunInput{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.RuleErrors) != 1 ||
		!errors.Is(result.RuleErrors[0], wantErr) ||
		!errors.Is(result.JoinErrors(), wantErr) {
		t.Fatalf("RuleErrors=%v", result.RuleErrors)
	}
}

// TestPreparedRunCancellationAndInvalidRunnerEmission
// covers prepared run cancellation and invalid runner emission behavior.
func TestPreparedRunCancellationAndInvalidRunnerEmission(t *testing.T) {
	engine := newEngineForTest()
	ctx, cancel := context.WithCancel(context.Background())

	if err := engine.registerRunners(
		testRunner{
			spec: lint.RuleSpec{
				ID:      "module_alpha.cancel",
				Module:  "module_alpha",
				Message: "cancel",
			},
			run: func(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
				cancel()

				return errors.New("after cancel")
			},
		},
		testRunner{
			spec: lint.RuleSpec{
				ID:      "module_alpha.forge",
				Module:  "module_alpha",
				Message: "forge",
			},
			run: func(_ context.Context, _ *lint.RuleContext, emit lint.DiagnosticEmit) error {
				emit(lint.Diagnostic{RuleID: "module_alpha.other", Message: "forged"})

				return nil
			},
		},
	); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)

	plan, err := profile.Prepare(
		ctx,
		lint.Target{Path: "src/file.cfg"},
		RunOptions{RuleIDs: []string{"module_alpha.cancel"}},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(ctx, RunInput{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run(canceled in Check) error=%v", err)
	}

	if len(result.Diagnostics) != 0 || len(result.RuleErrors) != 0 {
		t.Fatalf("canceled result=%+v", result)
	}

	plan, err = profile.Prepare(
		context.Background(),
		lint.Target{Path: "src/file.cfg"},
		RunOptions{RuleIDs: []string{"module_alpha.forge"}},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err = plan.Run(context.Background(), RunInput{})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 0 ||
		len(result.RuleErrors) != 1 ||
		!errors.Is(result.RuleErrors[0].Cause, ErrInvalidDiagnosticIdentity) {
		t.Fatalf("invalid emission result=%+v", result)
	}
}

// TestPreparedRunSuppressesFindingsAndKeepsInputSlicesDetached
// covers prepared run suppression of findings and keeps input slices detached.
func TestPreparedRunSuppressesFindingsAndKeepsInputSlicesDetached(t *testing.T) {
	engine := newEngineForTest()
	spec := lint.RuleSpec{
		ID:      "module_alpha.native",
		Module:  "module_alpha",
		Message: "native",
		Code:    "ALPHA1001",
	}

	if err := engine.registerDiagnostics(spec); err != nil {
		t.Fatal(err)
	}

	profile := mustCompileTestProfile(t, engine)
	inputTags := []lint.DiagnosticTag{lint.DiagnosticTagDeprecated}
	inputRelated := []lint.RelatedLocation{{Path: "other.cfg", Message: "related"}}

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{
			Suppressions: lint.SuppressionSetFunc(
				func(string, string, lint.Position, lint.Position) bool {
					return true
				},
			),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	result, err := plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:           spec.ID,
			Message:          "found",
			Tags:             inputTags,
			RelatedLocations: inputRelated,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Diagnostics) != 0 || len(result.Suppressed) != 1 {
		t.Fatalf("result=%+v", result)
	}

	if result.Suppressed[0].Path != "src/file.cfg" {
		t.Fatalf("suppression hit=%+v", result.Suppressed[0])
	}

	plan, err = profile.Prepare(context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	result, err = plan.Run(context.Background(), RunInput{
		Findings: []lint.Diagnostic{{
			RuleID:           spec.ID,
			Message:          "found",
			Tags:             inputTags,
			RelatedLocations: inputRelated,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	inputTags[0] = lint.DiagnosticTagUnnecessary
	inputRelated[0].Message = "mutated"

	if len(result.Diagnostics) != 1 ||
		result.Diagnostics[0].Tags[0] != lint.DiagnosticTagDeprecated ||
		result.Diagnostics[0].RelatedLocations[0].Message != "related" {
		t.Fatalf("diagnostic slices alias borrowed input: %+v", result.Diagnostics)
	}
}

// TestPreparedRunsAreConcurrentAndProfileDiagnosticsStaySeparate
// covers prepared runs are concurrent and profile diagnostics stay separate behavior.
func TestPreparedRunsAreConcurrentAndProfileDiagnosticsStaySeparate(t *testing.T) {
	engine := newEngineForTest()

	var calls atomic.Int64

	if err := engine.registerRunners(testRunner{
		spec: lint.RuleSpec{
			ID:      "module_alpha.runner",
			Module:  "module_alpha",
			Message: "runner",
		},
		run: func(_ context.Context, run *lint.RuleContext, emit lint.DiagnosticEmit) error {
			calls.Add(1)

			if run.Values["key"] != "value" {
				emit(lint.Diagnostic{Message: "input mutated"})

				return nil
			}

			emit(lint.Diagnostic{Message: "runner finding"})

			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	profile, err := engine.Compile(RunPolicy{
		SoftUnknownSelectors: true,
		Entries:              []PolicyRuleEntry{{Selector: "module_alpha.missing"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(profile.Diagnostics()) != 1 {
		t.Fatalf("profile diagnostics=%v", profile.Diagnostics())
	}

	values := map[string]any{"key": "value"}

	var wg sync.WaitGroup

	errCh := make(chan error, 12)

	for i := 0; i < cap(errCh); i++ {
		wg.Go(func() {
			plan, err := profile.Prepare(
				context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
			)
			if err != nil {
				errCh <- err

				return
			}

			result, err := plan.Run(context.Background(), RunInput{Values: values})
			if err != nil {
				errCh <- err

				return
			}

			if len(result.Diagnostics) != 1 || result.Diagnostics[0].RuleID != "module_alpha.runner" {
				errCh <- errors.New("unexpected per-target diagnostics")
			}
		})
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}

	if got := calls.Load(); got != 12 {
		t.Fatalf("runner calls=%d, want 12", got)
	}

	if values["key"] != "value" {
		t.Fatalf("caller Values changed: %v", values)
	}
}

// TestPreparedRunStopOnRuleErrorAndRetainPriorEmissions
// covers prepared run stop on rule error and retain prior emissions behavior.
func TestPreparedRunStopOnRuleErrorAndRetainPriorEmissions(t *testing.T) {
	for _, stop := range []bool{false, true} {
		engine := newEngineForTest()
		calls := 0
		firstErr := errors.New("first rule failed")

		if err := engine.registerRunners(
			testRunner{
				spec: lint.RuleSpec{
					ID:      "module_alpha.a",
					Module:  "module_alpha",
					Message: "first",
				},
				run: func(_ context.Context, _ *lint.RuleContext, emit lint.DiagnosticEmit) error {
					emit(lint.Diagnostic{Message: "kept"})

					return firstErr
				},
			},
			testRunner{
				spec: lint.RuleSpec{
					ID:      "module_alpha.b",
					Module:  "module_alpha",
					Message: "second",
				},
				run: func(context.Context, *lint.RuleContext, lint.DiagnosticEmit) error {
					calls++

					return nil
				},
			},
		); err != nil {
			t.Fatal(err)
		}

		profile := mustCompileTestProfile(t, engine)

		plan, err := profile.Prepare(
			context.Background(),
			lint.Target{Path: "src/file.cfg"},
			RunOptions{StopOnRuleError: stop},
		)
		if err != nil {
			t.Fatal(err)
		}

		result, err := plan.Run(context.Background(), RunInput{})
		if err != nil {
			t.Fatal(err)
		}

		if len(result.Diagnostics) != 1 ||
			result.Diagnostics[0].Message != "kept" ||
			len(result.RuleErrors) != 1 {
			t.Fatalf("result=%+v", result)
		}

		wantCalls := 1
		if stop {
			wantCalls = 0
		}

		if calls != wantCalls {
			t.Fatalf("stop=%v, later calls=%d want=%d", stop, calls, wantCalls)
		}
	}
}

// TestPreparedRunCachesApplicablePathMatcherResults
// covers prepared run caching of applicable path matcher results.
func TestPreparedRunCachesApplicablePathMatcherResults(t *testing.T) {
	engine := newEngineForTest()
	for _, id := range []string{"module_alpha.one", "module_alpha.two"} {
		if err := engine.registerRunners(testRunner{
			spec: lint.RuleSpec{ID: id, Module: "module_alpha", Message: id},
		}); err != nil {
			t.Fatal(err)
		}
	}

	matcherCalls := 0

	profile, err := engine.Compile(RunPolicy{Entries: []PolicyRuleEntry{{
		Selector: "module_alpha.*",
		Matcher: PathMatcherFunc(func(string, bool) (bool, error) {
			matcherCalls++

			return true, nil
		}),
		Settings: RuleSettings{Severity: lint.SeverityInfo},
	}}})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := profile.Prepare(
		context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"module_alpha.one", "module_alpha.two"} {
		if _, err := plan.Decision(context.Background(), id); err != nil {
			t.Fatal(err)
		}
	}

	if matcherCalls != 1 {
		t.Fatalf("matcher calls=%d before Run, want 1", matcherCalls)
	}

	if _, err := plan.Run(context.Background(), RunInput{}); err != nil {
		t.Fatal(err)
	}

	if matcherCalls != 1 {
		t.Fatalf("matcher calls=%d after Run, want cached 1", matcherCalls)
	}
}

// TestPreparedRunPropagatesEntryMatcherErrors covers policy decision matcher failures.
func TestPreparedRunPropagatesEntryMatcherErrors(t *testing.T) {
	t.Parallel()

	matcherErr := errors.New("matcher failed")

	engine := newEngineForTest()
	if err := engine.registerRunners(testRunner{
		spec: lint.RuleSpec{ID: "module_alpha.one", Module: "module_alpha", Message: "one"},
	}); err != nil {
		t.Fatal(err)
	}

	profile, err := engine.Compile(RunPolicy{Entries: []PolicyRuleEntry{{
		Selector: "*",
		Matcher: PathMatcherFunc(func(string, bool) (bool, error) {
			return false, matcherErr
		}),
	}}})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := profile.Prepare(context.Background(), lint.Target{Path: "src/file.cfg"}, RunOptions{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = plan.Decision(context.Background(), "module_alpha.one")
	if !errors.Is(err, matcherErr) {
		t.Fatalf("Decision() error=%v, want matcher error", err)
	}
}
