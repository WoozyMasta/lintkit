# lintkit

[lintkit][] provides downstream diagnostic contracts, an upstream lint runtime,
and deterministic registry and documentation tooling.

## Install

```bash
go get github.com/woozymasta/lintkit
```

## Packages

* [lint](lint/README.md)
  defines rules, providers, catalogs and diagnostics.
* [linting](linting/README.md)
  builds immutable engines and prepared runs.
* [registry](registry/README.md)
  exports snapshots from providers or engines.
* [linttest](linttest/README.md)
  checks downstream catalog contracts.
* [cmd/lintkit](cmd/lintkit/README.md)
  collects snapshots and renders docs/schema.

## Runtime flow

Downstream packages expose a `NewLintProvider() (lint.Provider, error)` factory.
The upstream application constructs an engine once, compiles policy once,
then prepares and runs one plan per target.

`PreparedRun` is single-use.
The application owns target discovery, concurrency, analyzer calls and output.

## Provider discovery

`lintkit snapshot` discovers build-selected Go packages that export
`NewLintProvider() (lint.Provider, error)`.
Explicit `--module` package paths use the same contract.
Collection constructs providers and exports registered metadata;
it never runs rule checks or analyzer conversion.
Providers and Go toolchain commands execute as trusted project code.


<!-- links -->

[lintkit]: https://pkg.go.dev/github.com/woozymasta/lintkit
