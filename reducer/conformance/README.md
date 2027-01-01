# Reducer Conformance Harness

`github.com/eshu-hq/eshu-sdk/reducer/conformance` lets a reducer plugin
repository prove its manifest and output offline, without the `eshu` binary or
any Eshu internal package.

- Go import path: `github.com/eshu-hq/eshu-sdk/reducer/conformance`
- Report schema: `eshu.extension.conformance.v1`
- Dependencies: the Go standard library and
  `github.com/eshu-hq/eshu-sdk/reducer`.
- The harness does no network, filesystem, database, or subprocess I/O.

## Usage

```go
report := conformance.Run(conformance.Request{
    Manifest: manifest,
    Fixtures: []conformance.Fixture{{Name: "basic", Request: req}},
    Reduce:   myPlugin.Reduce, // func(ctx, reducer.Request) ([]reducer.Intent, error)
})
if report.Status != conformance.StatusPassed {
    t.Fatalf("conformance failed: %+v", report.Findings)
}
```

## What it checks

- **Manifest**: identity, runtime contract protocol, artifact, declared input
  facts, graph surface (`labels`, `edgeTypes`, `findingKinds`), and quotas.
- **Fixture request**: valid `reducer.Request` whose contract matches the
  manifest.
- **Every returned intent**, through `reducer.Guard`: duplicate
  `idempotency_key`, missing `retraction_key`, bad truth layer, bad confidence,
  raw SQL or Cypher, secret-looking keys, undeclared labels, edge types, or
  finding kinds, and quota breaches.
- **Determinism**: the fixture is replayed with its facts in reverse, rotated,
  odd-first, and pair-swapped orders. The canonical intent sets must match.
- **Idempotent re-emission**: running the same input twice must produce the same
  intents.

A fixture with fewer than two facts cannot prove order independence. It yields
the non-blocking `determinism_unverified` advisory.

Findings carry a stable code (`FindingCode`) and never echo the rejected value.
A panic in the plugin is recovered and reported as `handler_failed`.
