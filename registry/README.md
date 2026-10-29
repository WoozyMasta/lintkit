# registry package

`registry` builds deterministic `lint.RegistrySnapshot` values
from already constructed providers or an immutable engine.

```go
provider, err := modulelint.NewLintProvider()
if err != nil {
    return err
}

snapshot, err := registry.SnapshotFromProviders(provider)
if err != nil {
    return err
}
```

`SnapshotFromProviders` uses the same `linting.NewEngine`
validation as runtime construction.
Duplicate IDs, codes and conflicting module metadata return an error.
Snapshot collection registers metadata only and does not execute rules.

For source-root discovery and documentation rendering, use `cmd/lintkit`.
