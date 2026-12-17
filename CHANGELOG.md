<!-- markdownlint-disable MD024 -->
# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog][],
and this project adheres to [Semantic Versioning][].

<!--
## Unreleased

### Added
### Changed
### Removed
-->

## [0.3.1][] - 2026-12-17

### Changed

* `lintkit snapshot` requests only the package metadata needed
  for provider discovery from `go list`.
  Changing `--scope` no longer changes the generated collector source.
* Windows builds accept slash-prefixed options
  and adapt help output to the detected shell.
* Importing `linting`, `registry` or `linttest` no longer pulls YAML package.
  `RunOptions` retains its YAML serialization behavior.

[0.3.1]: https://github.com/WoozyMasta/lintkit/compare/v0.3.0...v0.3.1

## [0.3.0][] - 2026-12-09

### Added

* Generic diagnostic providers and direct processing
  of native analyzer findings alongside executable rules.
* Immutable policy profiles and single-use prepared runs
  with pre-analysis rule decisions,
  explicit rule selection and cancellation support.
* Ordered rule references, module documentation URLs,
  related diagnostic locations and diagnostic tags.

### Changed

* **Breaking:** `PathMatcher.Match` returns errors,
  and `PathRulesCompiler` propagates path validation errors.
* **Breaking:** engine construction now accepts providers;
  registration, catalog declarations
  and runner contexts use the new provider contracts.
  Runtime policy uses ordered selector entries and compiled profiles.
* Stable rule names or explicit IDs replace implicit message-derived IDs.
  Scoped rules no longer require a scope description.
* Severity overrides take precedence over native diagnostic severity;
  suppression and diagnostic validation are applied centrally.
* Configuration diagnostics are reported
  by the compiled profile separately from per-target results.
  Explicit empty rule selection selects no rules.
* Snapshot collection uses `NewLintProvider()` factories,
  rejects conflicting identities and reports discovery errors
  with package context.
* Documentation exports include module URLs and rule references.
  Updated CLI help, API examples, regression tests and performance benchmarks.
* Reduced allocations for native diagnostic processing.
  Updated YAML dependency.

### Fixed

* Rule identity validation, metadata ownership, option validation, cancellation,
  source range normalization and selection consistency.

### Removed

* Legacy catalog handles, bindings, catalog-backed runner adapters,
  mutable engine registration and map-based runtime policy.
* Stage-based registration and the `--stage` and `--soft-providers` flags.
* Rule-level documentation URL fields, superseded by references.

[0.3.0]: https://github.com/WoozyMasta/lintkit/compare/v0.2.4...v0.3.0

## [0.2.4][] - 2026-10-20

### Changed

* Added command-specific examples to CLI help and documentation.
* Updated dependencies.

[0.2.4]: https://github.com/WoozyMasta/lintkit/compare/v0.2.3...v0.2.4

## [0.2.3][] - 2026-05-02

### Changed

* Replaced `github.com/jessevdk/go-flags` with `github.com/woozymasta/flags`.

[0.2.3]: https://github.com/WoozyMasta/lintkit/compare/v0.2.2...v0.2.3

## [0.2.2][] - 2026-03-29

### Added

* `lintkit doc` now prints `stderr` warnings for duplicated anchor fragments
  in generated documentation.

### Changed

* Built-in `doc` templates (`list`, `table`, `html`)
  now render per-module scope groups with direct links.
* Rule code lists in scope sections now link to rule entries.

[0.2.2]: https://github.com/WoozyMasta/lintkit/compare/v0.2.1...v0.2.2

## [0.2.1][] - 2026-03-28

### Added

* `lintkit snapshot --temp-dir`
  flagto set directory for generated collector source.
* `lintkit snapshot --keep-collector`
  flag to keep generated collector source after run for diagnostics.
* `lintkit snapshot --include-lintkit-rules`
  flag to include built-in lintkit rules in snapshot output.

### Changed

* `lintkit snapshot` now excludes built-in `lintkit` service rules by default.
* Generated collector source now uses system temporary directory
  by default instead of provider workdir.

[0.2.1]: https://github.com/WoozyMasta/lintkit/compare/v0.2.0...v0.2.1

## [0.2.0][] - 2026-03-28

### Added

* Lazy and reusable catalog helpers
  `lint.CodeCatalogHandle` and `lint.CodeCatalogBinding`.
* Scope/stage-based provider registration and snapshot collection filters,
  API helpers and `lintkit snapshot` flags `--scope` and `--stage`.
* Test helpers in `linttest` for deterministic diagnostics comparison
  and code-catalog contract checks.
* `lint.ErrorFromDiagnostics(...)` helper for threshold-based fail mode
  in utility and CI flows.

### Changed

* `CodeCatalogHandle.RuleSpec(...)` now returns `(RuleSpec, error)` to expose
  catalog init failures explicitly.

[0.2.0]: https://github.com/WoozyMasta/lintkit/compare/v0.1.0...v0.2.0

## [0.1.0][] - 2026-03-28

### Added

* First public release

[0.1.0]: https://github.com/WoozyMasta/lintkit/tree/v0.1.0

<!--links-->
[Keep a Changelog]: https://keepachangelog.com/en/1.1.0/
[Semantic Versioning]: https://semver.org/spec/v2.0.0.html
