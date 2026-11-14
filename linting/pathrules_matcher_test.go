// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import "testing"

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

	if !matcher.Match("workspace/main/source.cfg", false) {
		t.Fatal("matcher.Match(workspace)=false, want true")
	}

	if !matcher.Match("examples/demo/init.txt", false) {
		t.Fatal("matcher.Match(examples)=false, want true")
	}

	if matcher.Match("tools/scripts/gen.go", false) {
		t.Fatal("matcher.Match(tools)=true, want false")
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

	if policy.Exclude == nil || !policy.Exclude.Match("workspace/vendor/source.cfg", false) {
		t.Fatal("global exclude matcher does not match vendor path")
	}

	if len(policy.Entries) != 1 {
		t.Fatalf("len(Entries)=%d, want 1", len(policy.Entries))
	}

	if policy.Entries[0].Matcher == nil {
		t.Fatal("Entries[0].Matcher=nil, want matcher")
	}

	if policy.Entries[0].Matcher.Match("workspace/a/generated/source.cfg", false) {
		t.Fatal("override exclude matcher mismatch")
	}
}
