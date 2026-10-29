# lint package

`lint` defines provider, rule, target, runner and diagnostic contracts.
It does not execute lint checks; runtime execution is in `lintkit/linting`.

## Module integration

* Register stable `RuleSpec` metadata with `lint.Registrar` from a provider.
* Implement `RuleRunner` for executable rules or `DiagnosticProvider`
  for native analyzers that emit normalized findings directly.
* Use `CodeSpec` and `CodeCatalog` when local numeric codes
  are the source of rule identity.
  Each catalog entry needs an explicit stable name or full ID.

`RuleContext` supplies a `Target`, borrowed read-only `Content` and `Values`,
and detached rule-specific `Options`.
Runners are synchronous and must not retain the context
or emitter after `Check` returns.
Independent runs may call the same runner concurrently,
so implementations must be concurrency-safe.

## Findings and metadata

`Diagnostic` supports severity, a primary range,
related locations and the stable `deprecated` and `unnecessary` tags.
`RuleSpec.References` carries ordered rule references
with an optional ID, URL and title.
`ModuleSpec.DocumentationURL` identifies module documentation.
Runtime validates finding identity and fills registered codes,
default messages and target path data before suppression and reporting.

Options are serialization-compatible trees: nil, booleans, strings,
finite numbers, `json.Number`, `[]any` and `map[string]any`.
Catalog and policy boundaries validate and detach option values.

## Failure helpers

Use `ErrorFromDiagnostics(...)` for threshold-based CLI/CI failure
without a runtime profile.
Runtime `RuleErrors` remain critical failures in `Profile.ShouldFail`.

## Related docs

* [../README.md](../README.md) for project overview.
* [../linting/README.md](../linting/README.md) for runtime behavior.
* [../cmd/lintkit/README.md](../cmd/lintkit/README.md) for snapshot/docs CLI.
