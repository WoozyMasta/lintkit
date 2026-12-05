// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// referenceRandom is a deterministic test generator independent of policy code.
type referenceRandom struct{ state uint64 }

// TestProfileDecisionMatchesSequentialReference
// covers profile decision matching of sequential reference.
func TestProfileDecisionMatchesSequentialReference(t *testing.T) {
	const seed int64 = 0x51A7E

	random := referenceRandom{state: uint64(seed)}
	specs := []lint.RuleSpec{
		{
			ID:               "alpha.parse.one",
			Module:           "alpha",
			Scope:            "parse",
			ScopeDescription: "parse rules",
			Code:             "ALPHA1001",
			Message:          "one",
			DefaultEnabled:   boolPointer(false),
			DefaultSeverity:  lint.SeverityWarning,
			DefaultOptions:   map[string]any{"mode": "base"},
		},
		{
			ID:               "alpha.validate.two",
			Module:           "alpha",
			Scope:            "validate",
			ScopeDescription: "validate rules",
			Code:             "ALPHA1002",
			Message:          "two",
			DefaultSeverity:  lint.SeverityInfo,
		},
		{
			ID:               "beta.parse.three",
			Module:           "beta",
			Scope:            "parse",
			ScopeDescription: "parse rules",
			Code:             "BETA1001",
			Message:          "three",
			DefaultSeverity:  lint.SeverityError,
		},
	}
	selectors := []string{"*", "alpha.*", "alpha.parse.*", "alpha.parse.one", "ALPHA1001", "beta.parse.*"}
	severities := []lint.Severity{"", lint.SeverityError, lint.SeverityWarning, lint.SeverityNotice}
	target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

	for caseIndex := range 80 {
		policy := RunPolicy{}
		entryCount := 1 + random.intN(12)

		for entryIndex := range entryCount {
			entry := PolicyRuleEntry{Selector: selectors[random.intN(len(selectors))]}
			if random.intN(3) == 0 {
				entry.Matcher = PathMatcherFunc(
					func(path string, _ bool) (bool, error) {
						return strings.HasPrefix(path, "src/"), nil
					},
				)
			}

			if random.intN(2) == 0 {
				enabled := random.intN(2) == 0
				entry.Settings.Enabled = &enabled
			}

			entry.Settings.Severity = severities[random.intN(len(severities))]
			if random.intN(3) == 0 {
				entry.Settings.Options = map[string]any{"case": caseIndex, "entry": entryIndex}
			}

			policy.Entries = append(policy.Entries, entry)
		}

		if random.intN(8) == 0 {
			disabled := false
			policy.Enabled = &disabled
		}

		engine := newEngineForTest()
		if err := engine.registerDiagnostics(specs...); err != nil {
			t.Fatal(err)
		}

		profile, err := engine.Compile(policy)
		if err != nil {
			t.Fatalf("seed=%d case=%d Compile(): %v", seed, caseIndex, err)
		}

		plan, err := profile.Prepare(context.Background(), target, RunOptions{})
		if err != nil {
			t.Fatal(err)
		}

		for _, spec := range specs {
			got, err := plan.Decision(context.Background(), spec.ID)
			if err != nil {
				t.Fatal(err)
			}

			want, err := sequentialReferenceDecision(policy, spec, target)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Fatalf(
					"seed=%d case=%d rule=%s: got=%+v want=%+v policy=%+v",
					seed, caseIndex, spec.ID, got, want, policy.Entries,
				)
			}
		}

		plan, err = profile.Prepare(context.Background(), target, RunOptions{
			RuleIDs: []string{specs[0].ID},
		})
		if err != nil {
			t.Fatal(err)
		}

		result, err := plan.Run(context.Background(), RunInput{
			Findings: []lint.Diagnostic{{
				RuleID:  specs[0].ID,
				Message: "native",
			}},
		})
		if err != nil {
			t.Fatal(err)
		}

		wantDecision, err := sequentialReferenceDecision(policy, specs[0], target)
		if err != nil {
			t.Fatal(err)
		}

		wantEnabled := wantDecision.Enabled
		if wantEnabled && (len(result.Diagnostics) != 1 ||
			result.Diagnostics[0].RuleID != specs[0].ID) {
			t.Fatalf(
				"seed=%d case=%d Run() diagnostics=%+v, want selected finding",
				seed, caseIndex, result.Diagnostics,
			)
		}

		if !wantEnabled && len(result.Diagnostics) != 0 {
			t.Fatalf(
				"seed=%d case=%d Run() emitted disabled finding: %+v",
				seed, caseIndex, result.Diagnostics,
			)
		}
	}
}

// sequentialReferenceDecision applies policy entries in source order without compiled selectors.
func sequentialReferenceDecision(
	policy RunPolicy,
	spec lint.RuleSpec,
	target lint.Target,
) (RuleDecision, error) {
	want := RuleDecision{
		Enabled:         spec.DefaultEnabled == nil || *spec.DefaultEnabled,
		DefaultSeverity: spec.DefaultSeverity,
		Options:         spec.DefaultOptions,
	}
	if want.DefaultSeverity == "" {
		want.DefaultSeverity = lint.SeverityWarning
	}

	pathEnabled := policy.Enabled == nil || *policy.Enabled
	if pathEnabled && policy.Include != nil {
		matched, err := policy.Include.Match(target.Path, target.IsDir)
		if err != nil {
			return RuleDecision{}, err
		}

		pathEnabled = matched
	}

	if pathEnabled && policy.Exclude != nil {
		matched, err := policy.Exclude.Match(target.Path, target.IsDir)
		if err != nil {
			return RuleDecision{}, err
		}

		pathEnabled = !matched
	}

	if !pathEnabled {
		want.Enabled = false

		return want, nil
	}

	for _, entry := range policy.Entries {
		if entry.Matcher != nil {
			matched, err := entry.Matcher.Match(target.Path, target.IsDir)
			if err != nil {
				return RuleDecision{}, err
			}

			if !matched {
				continue
			}
		}

		selector := strings.TrimSpace(entry.Selector)
		matches := selector == "*" ||
			selector == spec.ID ||
			selector == spec.Module+".*" ||
			selector == spec.Module+"."+spec.Scope+".*" ||
			selector == spec.Code

		if !matches {
			continue
		}

		if entry.Settings.Enabled != nil {
			want.Enabled = *entry.Settings.Enabled
		}

		if entry.Settings.Severity != "" {
			severity := entry.Settings.Severity
			want.SeverityOverride = &severity
		}

		if entry.Settings.Options != nil {
			want.Options = entry.Settings.Options
		}
	}

	cloned, err := lint.CloneOptions(want.Options)
	if err != nil {
		panic(fmt.Sprintf("reference fixture options invalid: %v", err))
	}

	want.Options = cloned

	return want, nil
}

// boolPointer returns an addressable boolean for policy fixtures.
func boolPointer(value bool) *bool { return &value }

// intN returns a reproducible pseudo-random integer in [0, limit).
func (random *referenceRandom) intN(limit int) int {
	random.state = random.state*6364136223846793005 + 1442695040888963407

	return int(random.state % uint64(limit)) //nolint:gosec // limit is a positive test bound.
}
