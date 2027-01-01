# Reducer SDK Module

`github.com/eshu-hq/eshu-sdk/reducer` defines the `reducer-sdk/v1alpha1`
contract: what an out-of-tree Eshu reducer plugin receives from a core-owned
extension host and which graph intents it may return.

This module is an alpha `v0.x` module. Its first tag, `reducer/v0.1.0`, is cut
through the release workflow after merge, and `reducer-sdk/v1alpha1` is a
proposed contract, not an accepted one. See
[docs/compatibility.md](../docs/compatibility.md).

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/reducer`
- Wire protocol: `reducer-sdk/v1alpha1`
- Dependencies: the Go standard library and
  `github.com/eshu-hq/eshu-sdk/runtimecontract` (only `runtimecontract/truth`),
  pinned to `v0.6.1`. The module does not import `collector`.
- Each module is tested and versioned independently. There is no root Go
  module and no `replace` directive.

## Where this fits

```text
core host --Request--> reducer plugin --intent frames--> core host
 (claim, facts,        (pure reduce)     (node / edge /     (Guard, then
  quotas, contract)                       finding + status)  graph writes)
```

The plugin never sees Postgres or the graph and cannot send raw SQL or Cypher.
The host validates every intent with the same `Guard` the plugin ran locally,
then performs the writes itself.

## Exported surface

- `Request`, `Claim`, `Scope`, `Generation`, `Quotas`, `Contract`, `Fact`:
  the input envelope. `Request.Validate` checks protocol, grant, claim, quotas,
  contract, fact count, and duplicate `(kind, stable_key)` pairs.
- `NodeIntent`, `EdgeIntent`, `FindingIntent` (sealed `Intent` interface) and
  the shared `Assertion` fields: `op` (`upsert` or `retract`), required
  `idempotency_key` and `retraction_key`, `truth_layer`, `confidence` in
  `[0,1]`, provenance, evidence, and citations.
- `Guard` (`NewGuard`, `Admit`, `Count`): the single admission rule. It
  enforces the intent-count and per-intent byte quotas, the declared labels,
  edge types and finding kinds, idempotency-key uniqueness, and
  `Intent.Validate`.
- `CanonicalKey`, `CanonicalOrder`, `SortIntents`, `WireBytes`: deterministic
  ordering and sizing helpers.
- `Status`, `Telemetry`: status frames and the terminal telemetry payload.
  `Telemetry` deliberately mirrors `collector.Telemetry`.
- `ValidateShareSafe`: rejects secret-looking keys and credential-looking
  values in caller-supplied metadata.

## Safety rules

- Unknown fields, unknown protocol versions, and malformed identifiers fail
  closed.
- Intent text is scanned for raw SQL and Cypher, secret-looking keys, and
  credential-looking values. Request facts and terminal metadata are scanned
  for secrets only.
- Error text never echoes the rejected value.

## Subpackages

- [stream](stream/README.md): NDJSON framing, `Run`, `Emitter`, `Read`.
- [schema](schema/README.md): embedded JSON Schemas.
- [conformance](conformance/README.md): offline conformance harness.

## Verification

```bash
cd reducer
GOWORK=off go test ./... -race -cover
```

Reducer coverage has a floor of 90% (`COVERAGE_FLOOR_REDUCER` in the root
`Makefile`).
