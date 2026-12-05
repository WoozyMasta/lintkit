// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"errors"
	"strings"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// TestRunPolicyConfigBuildWithoutPatterns
// covers run policy config construction of without patterns.
func TestRunPolicyConfigBuildWithoutPatterns(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Rules: []RunPolicyRuleConfig{
			{
				Rule:     "module_alpha.R015",
				Enabled:  BoolPtr(false),
				Severity: lint.SeverityError,
			},
		},
	}

	policy, err := config.Build(nil)
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if len(policy.Entries) != 1 {
		t.Fatalf("len(Build().Entries)=%d, want 1", len(policy.Entries))
	}
}

// TestRunPolicyConfigBuildNormalizesRules
// covers run policy config construction of normalizes rules.
func TestRunPolicyConfigBuildNormalizesRules(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Rules: []RunPolicyRuleConfig{
			{Rule: " * ", Severity: lint.SeverityInfo},
			{Rule: " module_alpha.* ", Severity: lint.SeverityError},
			{Rule: " module_alpha.R015 ", Enabled: BoolPtr(false)},
		},
	}

	policy, err := config.Build(nil)
	if err != nil {
		t.Fatalf("Build(normalize rules) error: %v", err)
	}

	spec := lint.RuleSpec{
		ID:              "module_alpha.R015",
		Module:          "module_alpha",
		Message:         "rule",
		DefaultSeverity: lint.SeverityWarning,
	}

	compiled, err := compileRunPolicy(&policy, []lint.RuleSpec{spec})
	if err != nil {
		t.Fatalf("compileRunPolicy() error: %v", err)
	}

	decision, err := compiled.resolve(&spec, "workspace/a/source.cfg", false, nil)
	if err != nil {
		t.Fatal(err)
	}

	if decision.Enabled {
		t.Fatal("Resolve(normalized rules).Enabled=true, want false")
	}

	if decision.SeverityOverride == nil || *decision.SeverityOverride != lint.SeverityError {
		t.Fatalf(
			"Resolve(normalized rules).SeverityOverride=%v, want %q",
			decision.SeverityOverride,
			lint.SeverityError,
		)
	}
}

// TestRunPolicyConfigBuildNeedsCompilerForPatterns
// covers run policy config construction of needs compiler for patterns.
func TestRunPolicyConfigBuildNeedsCompilerForPatterns(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Exclude: []string{"workspace/**"},
	}

	_, err := config.Build(nil)
	if !errors.Is(err, ErrNilPatternMatcherCompiler) {
		t.Fatalf("Build() error=%v, want ErrNilPatternMatcherCompiler", err)
	}
}

// TestRunPolicyConfigBuildRejectsInvalidRule
// covers run policy config construction of rejects invalid rule.
func TestRunPolicyConfigBuildRejectsInvalidRule(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Rules: []RunPolicyRuleConfig{
			{Rule: "   "},
		},
	}

	_, err := config.Build(nil)
	if !errors.Is(err, ErrInvalidRunPolicy) {
		t.Fatalf("Build(invalid rule) error=%v, want ErrInvalidRunPolicy", err)
	}
}

// TestRunPolicyConfigBuildCompilesMatchers
// covers run policy config construction of compiles matchers.
func TestRunPolicyConfigBuildCompilesMatchers(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Exclude: []string{"vendor/"},
		Rules: []RunPolicyRuleConfig{
			{
				Rule:    "module_alpha.R015",
				Exclude: []string{"generated/"},
				Enabled: BoolPtr(false),
			},
		},
	}

	compiler := func(patterns []string) (PathMatcher, error) {
		copied := append([]string(nil), patterns...)

		return PathMatcherFunc(func(path string, _ bool) (bool, error) {
			for index := range copied {
				if strings.Contains(path, copied[index]) {
					return true, nil
				}
			}

			return false, nil
		}), nil
	}

	policy, err := config.Build(compiler)
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if policy.Exclude == nil {
		t.Fatal("Build().Exclude=nil, want matcher")
	}

	if len(policy.Entries) != 1 {
		t.Fatalf("len(Build().Entries)=%d, want 1", len(policy.Entries))
	}

	if policy.Entries[0].Matcher == nil {
		t.Fatal("Build().Entries[0].Matcher=nil, want matcher")
	}

	if matched, err := policy.Exclude.Match("workspace/vendor/source.cfg", false); err != nil || !matched {
		t.Fatal("Build().Exclude matcher mismatch")
	}

	if matched, err := policy.Entries[0].Matcher.Match("workspace/generated/source.cfg", false); err != nil || matched {
		t.Fatal("Build().Entries[0].Matcher(generated)=true, want false")
	}
}

// TestRunPolicyConfigBuildSoftUnknownSelectors
// covers run policy config construction of soft unknown selectors.
func TestRunPolicyConfigBuildSoftUnknownSelectors(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		SoftUnknownSelectors: BoolPtr(true),
	}

	policy, err := config.Build(nil)
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if !policy.SoftUnknownSelectors {
		t.Fatal("Build().Strict=true, want false")
	}
}

// TestRunPolicyConfigBuildRejectsInvalidFailOn
// covers run policy config construction of rejects invalid fail on.
func TestRunPolicyConfigBuildRejectsInvalidFailOn(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		FailOn: lint.Severity("fatal"),
	}

	_, err := config.Build(nil)
	if !errors.Is(err, ErrInvalidRunPolicy) {
		t.Fatalf("Build(invalid fail_on) error=%v, want ErrInvalidRunPolicy", err)
	}
}

// TestRunPolicyConfigShouldFail covers run policy config should fail behavior.
func TestRunPolicyConfigShouldFail(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		FailOn: lint.SeverityWarning,
	}

	result := RunResult{
		Diagnostics: []lint.Diagnostic{
			{Severity: lint.SeverityInfo},
			{Severity: lint.SeverityWarning},
		},
	}

	fail, err := config.ShouldFail(result)
	if err != nil {
		t.Fatalf("ShouldFail() error: %v", err)
	}

	if !fail {
		t.Fatal("ShouldFail()=false, want true")
	}
}

// TestRunPolicyConfigShouldFailAlwaysIncludesRuleErrors
// covers run policy config should fail always inclusion of rule errors.
func TestRunPolicyConfigShouldFailAlwaysIncludesRuleErrors(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{}
	result := RunResult{
		RuleErrors: []RuleError{{Cause: errors.New("boom")}},
	}

	fail, err := config.ShouldFail(result)
	if err != nil {
		t.Fatalf("ShouldFail(rule error) error: %v", err)
	}

	if !fail {
		t.Fatal("ShouldFail(rule error)=false, want true")
	}
}
