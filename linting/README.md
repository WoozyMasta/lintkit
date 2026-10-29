# linting package

`linting` is the upstream runtime package of `lintkit`.
It combines native analyzer findings
with executable rules under one immutable policy profile.

## Runtime flow

1. Create an engine with `NewEngine(...)` and register module providers.
1. Compile one profile with `Engine.Compile(policy)` for a built `RunPolicy`,
   or `Engine.CompileConfig(...)` for declarative config and overlays.
1. For each target, call `profile.Prepare(ctx, target, options)`.
1. Optionally call `plan.Decision(ctx, ruleID)` before expensive analysis.
1. Call `plan.Run(ctx, RunInput{Findings, Content, Values})` once.
1. Report `profile.Diagnostics()` separately
   and evaluate `profile.ShouldFail(result)`.

`PreparedRun` is single-use. Independent plans may run concurrently
against the same immutable engine/profile.
Explicit `RunOptions.RuleIDs` preserve sorted engine rule order
and filter both metadata-only findings and executable rules.
Nil selects all rules; an empty list selects none.
`plan.Decision` returns `ErrUnknownRuleID`
for a known rule that was explicitly unselected.

## Policy model

`RunPolicyConfig` is the config-friendly model:

* `exclude`: global target path exclusions;
* `rules[]`: ordered selector entries (`*`, module, scope, ID or public code);
* `soft_unknown_selectors`: report and skip unknown selectors when true;
* `fail_on`: minimum severity that fails the result (`error` by default).

Later matching entries override earlier entries per field.
An entry's `exclude` matcher controls whether that entry applies;
it does not skip the whole target. The last explicitly configured
`soft_unknown_selectors` value wins across overlays.

## Input and finding ownership

`RunInput.Content` and `Values` are borrowed read-only through
the synchronous run.
Runners receive a detached copy of their effective `RuleContext.Options`.
The target path, kind and directory flag control policy and file-kind checks;
finding paths control reporting and suppression.
The runtime does not infer a second target policy from a cross-file finding.

Metadata-only findings in `RunInput.Findings` are validated
against registered non-executable rules and processed directly.
Runner emissions must use their registered ID and code.
Findings are processed in input order,
followed by executable rules in stable ID order.
Profile diagnostics never appear in per-target `RunResult` values.

## Related docs

* [../README.md](../README.md) for project overview.
* [../lint/README.md](../lint/README.md) for downstream contracts.
* [../cmd/lintkit/README.md](../cmd/lintkit/README.md) for snapshot/docs CLI.
