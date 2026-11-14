// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 WoozyMasta
// Source: https://github.com/woozymasta/lintkit

package linting

import (
	"context"
	"fmt"
	"testing"

	"github.com/woozymasta/lintkit/lint"
)

// benchmarkRunner implements one configurable rule for benchmark workloads.
type benchmarkRunner struct {
	// spec is metadata registered with the benchmark engine.
	spec lint.RuleSpec
	// emit controls whether Check adds a diagnostic.
	emit bool
}

// RuleSpec returns metadata used to build a benchmark engine.
func (runner benchmarkRunner) RuleSpec() lint.RuleSpec {
	return runner.spec
}

// Check emits a sample finding when the benchmark enables emission.
func (runner benchmarkRunner) Check(_ context.Context, _ *lint.RuleContext, emit lint.DiagnosticEmit) error {
	if runner.emit {
		emit(lint.Diagnostic{Message: runner.spec.Message})
	}

	return nil
}

// benchmarkEngineWithRules builds an engine with metadata and executable rules.
func benchmarkEngineWithRules(b *testing.B, ruleCount, executableCount int, emit bool) *Engine {
	b.Helper()

	engine := newUnpublishedEngine()
	specs := make([]lint.RuleSpec, ruleCount)

	for i := range specs {
		specs[i] = lint.RuleSpec{
			ID:              fmt.Sprintf("module_bench.rule-%05d", i),
			Module:          "module_bench",
			Message:         "benchmark finding",
			DefaultSeverity: lint.SeverityWarning,
		}
	}

	if executableCount > ruleCount {
		b.Fatalf("executables %d exceed rules %d", executableCount, ruleCount)
	}

	if err := engine.registerDiagnostics(specs[executableCount:]...); err != nil {
		b.Fatal(err)
	}

	runners := make([]lint.RuleRunner, executableCount)
	for i := range runners {
		runners[i] = benchmarkRunner{spec: specs[i], emit: emit && i == 0}
	}

	if err := engine.registerRunners(runners...); err != nil {
		b.Fatal(err)
	}

	return engine
}

// benchmarkPolicyForRules builds exact-rule overrides for benchmark entries.
func benchmarkPolicyForRules(ruleCount, entryCount int) RunPolicy {
	entries := make([]PolicyRuleEntry, 0, entryCount)
	for i := range entryCount {
		entries = append(entries, PolicyRuleEntry{
			Selector: fmt.Sprintf("module_bench.rule-%05d", i%ruleCount),
			Settings: RuleSettings{Severity: lint.SeverityInfo},
		})
	}

	return RunPolicy{Entries: entries}
}

// benchmarkMixedPolicyForRules builds mixed selector shapes for benchmarks.
func benchmarkMixedPolicyForRules(ruleCount, entryCount int) RunPolicy {
	entries := make([]PolicyRuleEntry, 0, entryCount)
	for i := range entryCount {
		selector := fmt.Sprintf("module_bench.rule-%05d", i%ruleCount)

		switch i % 3 {
		case 0:
			selector = "*"

		case 1:
			selector = "module_bench.*"
		}

		entries = append(entries, PolicyRuleEntry{
			Selector: selector,
			Settings: RuleSettings{Severity: lint.SeverityInfo},
		})
	}

	return RunPolicy{Entries: entries}
}

// BenchmarkProfileCompile measures profile compile performance.
func BenchmarkProfileCompile(b *testing.B) {
	for _, count := range []int{32, 512, 4096} {
		b.Run(fmt.Sprintf("rules_%d", count), func(b *testing.B) {
			engine := benchmarkEngineWithRules(b, count, 0, false)
			for _, workload := range []struct {
				name  string
				count int
				mixed bool
			}{
				{name: fmt.Sprintf("entries_%d_exact", min(count, 64)), count: min(count, 64)},
				{name: fmt.Sprintf("entries_%d_mixed", min(count, 512)), count: min(count, 512), mixed: true},
			} {
				b.Run(workload.name, func(b *testing.B) {
					policy := benchmarkPolicyForRules(count, workload.count)
					if workload.mixed {
						policy = benchmarkMixedPolicyForRules(count, workload.count)
					}

					b.ReportAllocs()
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						if _, err := engine.Compile(policy); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

// BenchmarkPreparedDiagnostics measures prepared diagnostics performance.
func BenchmarkPreparedDiagnostics(b *testing.B) {
	for _, ruleCount := range []int{32, 512, 4096} {
		for _, findingCount := range []int{0, 1, 3, 32, 512} {
			if findingCount > ruleCount {
				continue
			}

			b.Run(fmt.Sprintf("rules_%d/findings_%d", ruleCount, findingCount), func(b *testing.B) {
				engine := benchmarkEngineWithRules(b, ruleCount, 0, false)

				profile, err := engine.Compile(RunPolicy{})
				if err != nil {
					b.Fatal(err)
				}

				findings := make([]lint.Diagnostic, findingCount)
				for i := range findings {
					findings[i] = lint.Diagnostic{
						RuleID:  fmt.Sprintf("module_bench.rule-%05d", i),
						Message: "native finding",
					}
				}

				target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

				b.ReportAllocs()
				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					plan, err := profile.Prepare(context.Background(), target, RunOptions{})
					if err != nil {
						b.Fatal(err)
					}

					result, err := plan.Run(context.Background(), RunInput{Findings: findings})
					if err != nil {
						b.Fatal(err)
					}

					if len(result.Diagnostics) != findingCount {
						b.Fatalf("got %d findings, want %d", len(result.Diagnostics), findingCount)
					}
				}
			})
		}
	}
}

// BenchmarkProfileManyTargets measures profile many targets performance.
func BenchmarkProfileManyTargets(b *testing.B) {
	engine := benchmarkEngineWithRules(b, 4096, 16, false)

	profile, err := engine.Compile(benchmarkPolicyForRules(4096, 512))
	if err != nil {
		b.Fatal(err)
	}

	target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		target.Path = fmt.Sprintf("src/%d/input.cfg", i)

		plan, err := profile.Prepare(context.Background(), target, RunOptions{})
		if err != nil {
			b.Fatal(err)
		}

		if _, err := plan.Decision(context.Background(), "module_bench.rule-00015"); err != nil {
			b.Fatal(err)
		}

		if _, err := plan.Run(context.Background(), RunInput{}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkExecutableRules measures executable rules performance.
func BenchmarkExecutableRules(b *testing.B) {
	for _, count := range []int{16, 128} {
		b.Run(fmt.Sprintf("rules_%d", count), func(b *testing.B) {
			engine := benchmarkEngineWithRules(b, count, count, true)

			profile, err := engine.Compile(RunPolicy{})
			if err != nil {
				b.Fatal(err)
			}

			target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				plan, err := profile.Prepare(context.Background(), target, RunOptions{})
				if err != nil {
					b.Fatal(err)
				}

				result, err := plan.Run(context.Background(), RunInput{})
				if err != nil {
					b.Fatal(err)
				}

				want := 1
				if len(result.Diagnostics) != want {
					b.Fatalf("diagnostics=%d want=%d", len(result.Diagnostics), want)
				}
			}
		})
	}
}

// BenchmarkPreparedDiagnosticsEndToEnd measures prepared diagnostics end to end performance.
func BenchmarkPreparedDiagnosticsEndToEnd(b *testing.B) {
	engine := benchmarkEngineWithRules(b, 32, 16, false)

	provider, err := lint.NewDiagnosticProvider(
		lint.CodeCatalogConfig{Module: "native_bench", CodePrefix: "NB"},
		[]lint.CodeSpec{{Code: 1, Name: "finding", Message: "native finding"}},
		func(message string) (lint.Code, lint.Diagnostic) {
			return 1, lint.Diagnostic{Message: message}
		},
	)
	if err != nil {
		b.Fatal(err)
	}

	if err := engine.registerModule(provider.Catalog().ModuleSpec()); err != nil {
		b.Fatal(err)
	}

	if err := engine.registerDiagnostics(provider.Catalog().RuleSpecs()...); err != nil {
		b.Fatal(err)
	}

	profile, err := engine.Compile(RunPolicy{})
	if err != nil {
		b.Fatal(err)
	}

	target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		findings, err := provider.Convert(context.Background(), []string{"native finding"})
		if err != nil {
			b.Fatal(err)
		}

		plan, err := profile.Prepare(context.Background(), target, RunOptions{})
		if err != nil {
			b.Fatal(err)
		}

		result, err := plan.Run(context.Background(), RunInput{Findings: findings})
		if err != nil {
			b.Fatal(err)
		}

		if len(result.Diagnostics) != 1 {
			b.Fatal("unexpected end-to-end diagnostic count")
		}
	}
}

// BenchmarkRuleDecision measures rule decision performance.
func BenchmarkRuleDecision(b *testing.B) {
	for _, entryCount := range []int{1, 64, 512} {
		b.Run(fmt.Sprintf("entries_%d", entryCount), func(b *testing.B) {
			engine := benchmarkEngineWithRules(b, 4096, 0, false)

			profile, err := engine.Compile(benchmarkMixedPolicyForRules(4096, entryCount))
			if err != nil {
				b.Fatal(err)
			}

			target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				target.Path = fmt.Sprintf("src/%d/input.cfg", i)

				plan, err := profile.Prepare(context.Background(), target, RunOptions{})
				if err != nil {
					b.Fatal(err)
				}

				if _, err := plan.Decision(context.Background(), "module_bench.rule-00000"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkSuppression measures suppression performance.
func BenchmarkSuppression(b *testing.B) {
	engine := benchmarkEngineWithRules(b, 32, 0, false)

	profile, err := engine.Compile(RunPolicy{})
	if err != nil {
		b.Fatal(err)
	}

	finding := lint.Diagnostic{RuleID: "module_bench.rule-00000", Message: "native finding"}
	target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

	for _, enabled := range []bool{false, true} {
		name := "off"
		options := RunOptions{}

		if enabled {
			name = "on"
			options.Suppressions = lint.SuppressionSetFunc(
				func(string, string, lint.Position, lint.Position) bool {
					return true
				},
			)
		}

		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				plan, err := profile.Prepare(context.Background(), target, options)
				if err != nil {
					b.Fatal(err)
				}

				result, err := plan.Run(context.Background(), RunInput{Findings: []lint.Diagnostic{finding}})
				if err != nil {
					b.Fatal(err)
				}

				if len(result.Diagnostics)+len(result.Suppressed) != 1 {
					b.Fatal("unexpected suppression benchmark result")
				}
			}
		})
	}
}

// BenchmarkConcurrentRuns measures concurrent runs performance.
func BenchmarkConcurrentRuns(b *testing.B) {
	engine := benchmarkEngineWithRules(b, 512, 16, false)

	profile, err := engine.Compile(RunPolicy{})
	if err != nil {
		b.Fatal(err)
	}

	target := lint.Target{Path: "src/input.cfg", Kind: "cfg"}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			plan, err := profile.Prepare(context.Background(), target, RunOptions{})
			if err != nil {
				b.Error(err)

				continue
			}

			if _, err := plan.Run(context.Background(), RunInput{}); err != nil {
				b.Error(err)
			}
		}
	})
}

// BenchmarkRegistryExport measures registry export performance.
func BenchmarkRegistryExport(b *testing.B) {
	engine := benchmarkEngineWithRules(b, 4096, 0, false)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := engine.ExportJSON(false); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkProviderComposition measures provider composition performance.
func BenchmarkProviderComposition(b *testing.B) {
	for _, providerCount := range []int{1, 3} {
		b.Run(fmt.Sprintf("providers_%d", providerCount), func(b *testing.B) {
			providers := make([]lint.Provider, 0, providerCount)
			for index := range providerCount {
				provider, err := lint.NewDiagnosticProvider(
					lint.CodeCatalogConfig{
						Module:     fmt.Sprintf("provider_%d", index),
						CodePrefix: fmt.Sprintf("P%d", index),
					},
					[]lint.CodeSpec{{Code: 1, Name: "finding", Message: "overlapping local code"}},
					func(string) (lint.Code, lint.Diagnostic) {
						return 1, lint.Diagnostic{Message: "finding"}
					},
				)
				if err != nil {
					b.Fatal(err)
				}

				providers = append(providers, provider)
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if _, err := NewEngine(providers...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
