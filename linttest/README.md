# linttest package

`linttest` provides small contract-check helpers for downstream modules.

A module can use `linttest.AssertCatalogContract(...)`
to compare its validated `lint.CodeCatalog` metadata and stable ID/code mappings
without maintaining a second registry implementation.

The goal is to catch catalog drift early in module tests,
before integration with an upstream runtime.

For diagnostic assertions, use:

* `SortDiagnostics(items)` for in-place deterministic order.
* `SortedDiagnostics(items)` for sorted copy.
* `AssertDiagnosticsEqual(t, got, want)` for order-insensitive assertions.

## Related docs

See [../README.md](../README.md) for the full architecture and
[../lint/README.md](../lint/README.md) for downstream contract details.
