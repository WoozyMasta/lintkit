// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"errors"
	"testing"

	"github.com/woozymasta/lintkit/lint"
	"github.com/woozymasta/pathrules"
)

// TestCompilePathRulesMatcher covers compile path rules matcher behavior.
func TestCompilePathRulesMatcher(t *testing.T) {
	t.Parallel()

	matcher, err := CompilePathRulesMatcher(
		[]string{
			"workspace/**",
			"examples/**",
		},
		PathRulesCompilerOptions{},
	)
	if err != nil {
		t.Fatalf("CompilePathRulesMatcher() error: %v", err)
	}

	if matched, err := matcher.Match("workspace/main/source.cfg", false); err != nil || !matched {
		t.Fatal("matcher.Match(workspace)=false, want true")
	}

	if matched, err := matcher.Match("examples/demo/init.txt", false); err != nil || !matched {
		t.Fatal("matcher.Match(examples)=false, want true")
	}

	if matched, err := matcher.Match("tools/scripts/gen.go", false); err != nil || matched {
		t.Fatal("matcher.Match(tools)=true, want false")
	}
}

// TestCompilePathRulesMatcherUsesCurrentPatternAndPathContracts covers escaping and path validation.
func TestCompilePathRulesMatcherUsesCurrentPatternAndPathContracts(t *testing.T) {
	t.Parallel()

	matcher, err := CompilePathRulesMatcher(
		[]string{`literal\*.cfg`},
		PathRulesCompilerOptions{},
	)
	if err != nil {
		t.Fatalf("CompilePathRulesMatcher() error: %v", err)
	}

	cases := []struct {
		path    string
		want    bool
		wantErr bool
	}{
		{path: "literal*.cfg", want: true},
		{path: "literalx.cfg", want: false},
		{path: "../literal*.cfg", wantErr: true},
		{path: "/literal*.cfg", wantErr: true},
	}

	for _, tc := range cases {
		got, err := matcher.Match(tc.path, false)
		if tc.wantErr {
			if !errors.Is(err, pathrules.ErrInvalidPath) {
				t.Errorf("Match(%q) error=%v, want ErrInvalidPath", tc.path, err)
			}

			continue
		}

		if err != nil || got != tc.want {
			t.Errorf("Match(%q)=%v, want %v", tc.path, got, tc.want)
		}
	}
}

// TestPathRulesPolicyPropagatesInvalidTargetPath covers matcher path errors at profile preparation.
func TestPathRulesPolicyPropagatesInvalidTargetPath(t *testing.T) {
	t.Parallel()

	engine := newEngineForTest()

	matcher, err := CompilePathRulesMatcher([]string{"src/**"}, PathRulesCompilerOptions{})
	if err != nil {
		t.Fatalf("CompilePathRulesMatcher() error: %v", err)
	}

	profile, err := engine.Compile(RunPolicy{Include: matcher})
	if err != nil {
		t.Fatalf("Compile() error: %v", err)
	}

	_, err = profile.Prepare(context.Background(), lint.Target{Path: "../source.cfg"}, RunOptions{})
	if !errors.Is(err, pathrules.ErrInvalidPath) {
		t.Fatalf("Prepare() error=%v, want ErrInvalidPath", err)
	}
}

// TestRunPolicyConfigBuildWithPathRulesCompiler
// covers run policy config construction of with path rules compiler.
func TestRunPolicyConfigBuildWithPathRulesCompiler(t *testing.T) {
	t.Parallel()

	config := RunPolicyConfig{
		Exclude: []string{"workspace/vendor/**"},
		Rules: []RunPolicyRuleConfig{
			{
				Rule:    "module_alpha.R015",
				Exclude: []string{"workspace/**/generated/**"},
				Enabled: BoolPtr(false),
			},
		},
	}

	policy, err := config.Build(PathRulesCompiler(PathRulesCompilerOptions{}))
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	if policy.Exclude == nil {
		t.Fatal("global exclude matcher is nil")
	}

	matched, err := policy.Exclude.Match("workspace/vendor/source.cfg", false)
	if err != nil || !matched {
		t.Fatal("global exclude matcher does not match vendor path")
	}

	if len(policy.Entries) != 1 {
		t.Fatalf("len(Entries)=%d, want 1", len(policy.Entries))
	}

	if policy.Entries[0].Matcher == nil {
		t.Fatal("Entries[0].Matcher=nil, want matcher")
	}

	matched, err = policy.Entries[0].Matcher.Match("workspace/a/generated/source.cfg", false)
	if err != nil || matched {
		t.Fatal("override exclude matcher mismatch")
	}
}
