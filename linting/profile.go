// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"fmt"

	"github.com/woozymasta/lintkit/lint"
)

// Profile is an immutable policy compiled for one engine.
type Profile struct {
	engine *Engine            // Immutable engine that owns this profile.
	policy *compiledRunPolicy // Validated selector and path policy.
	failOn lint.Severity      // Validated result failure threshold.
}

// Compile validates and binds one runtime policy to this engine.
func (engine *Engine) Compile(policy RunPolicy) (*Profile, error) {
	if engine == nil {
		return nil, ErrNilEngine
	}

	engine.finalizeRuntimeRunners()

	compiled, err := compileRunPolicy(&policy, engine.Rules())
	if err != nil {
		return nil, err
	}

	return &Profile{
		engine: engine,
		policy: compiled,
		failOn: lint.SeverityError,
	}, nil
}

// CompileConfig merges config overlays, builds matchers, and compiles a profile.
func (engine *Engine) CompileConfig(
	base RunPolicyConfig,
	overlays []RunPolicyConfig,
	compiler PatternMatcherCompiler,
) (*Profile, error) {
	merged := base

	var err error

	for i, overlay := range overlays {
		merged, err = MergeRunPolicyConfig(merged, overlay)
		if err != nil {
			return nil, fmt.Errorf("merge overlay[%d]: %w", i, err)
		}
	}

	if err := validateRunPolicyConfigFailOn(merged.FailOn); err != nil {
		return nil, err
	}

	policy, err := merged.Build(compiler)
	if err != nil {
		return nil, err
	}

	profile, err := engine.Compile(policy)
	if err != nil {
		return nil, err
	}

	if merged.FailOn != "" {
		profile.failOn = merged.FailOn
	}

	return profile, nil
}

// Diagnostics returns detached compile-time configuration diagnostics.
func (profile *Profile) Diagnostics() []lint.Diagnostic {
	if profile == nil || profile.policy == nil || len(profile.policy.Diagnostics) == 0 {
		return nil
	}

	diagnostics := make([]lint.Diagnostic, len(profile.policy.Diagnostics))
	for index := range profile.policy.Diagnostics {
		diagnostics[index] = profile.policy.Diagnostics[index]
		cloneFindingSlices(&diagnostics[index])
	}

	return diagnostics
}

// ShouldFail evaluates the validated fail threshold for one run result.
func (profile *Profile) ShouldFail(result RunResult) (bool, error) {
	if profile == nil {
		return false, ErrNilProfile
	}

	return result.ShouldFail(profile.failOn, true)
}

// cloneSeverityPtr returns a detached optional severity.
func cloneSeverityPtr(value *lint.Severity) *lint.Severity {
	if value == nil {
		return nil
	}

	copied := *value

	return &copied
}
