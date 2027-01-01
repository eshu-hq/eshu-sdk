# Collector Conformance Harness

This package is the public, out-of-tree-runnable conformance harness for Eshu
collector component packages. It lets a collector repository prove its package
shape and SDK output without the `eshu` binary, the Eshu monorepo, or any
`github.com/eshu-hq/eshu/go/internal` package.

- Go import path: `github.com/eshu-hq/eshu-sdk/collector/conformance`
- Module: `github.com/eshu-hq/eshu-sdk/collector` (no third-party dependencies)
- Report schema: `eshu.extension.conformance.v1`

## What it checks

`Run` evaluates one already-decoded manifest and the package's decoded
collector-sdk result fixtures (v1alpha1 by default; v1alpha2, the paged
v1alpha3, or the streaming v1alpha4 when the manifest declares that runtime
protocol). A v1alpha4 fixture is the fully materialized stream: the facts and
statuses its frames carry, validated with `collector.Validator` against the
v1alpha4 contract (framing rules stay in `collector/stream`):

- **Config / manifest proof metadata** — identity, compatible-core range
  (comparator syntax is validated, not just presence), digest-pinned artifact,
  SDK protocol, and host adapter.
- **Fact schema** — optional emitted kinds are namespaced and every kind
  declares at least one semantic schema version; fixtures only emit declared
  kinds/versions. When `Request.ReservedFactKinds` is supplied, a manifest
  claiming a host-owned kind fails closed unless a trusted `CoreFacts` snapshot
  covers its declared versions and the fixture's exact collector/version tuple.
- **Payload shape** — when `Request.PayloadSchemas` maps a fact kind to its JSON
  Schema, every fixture fact of that kind is validated against it and fails
  closed (`payload_schema_invalid`) on a missing required field, a wrong-typed
  field, a string/null value outside its declared enum, or a schema construct the
  validator cannot interpret (it never passes a payload it could not actually
  validate). Errors name the offending field, never the rejected value, so a
  credential forwarded into a closed field never reaches host logs or findings.
  A manifest fact that declares
  `payloadSchemaRef` must have a `PayloadSchemas` entry keyed by that emitted
  kind, so callers cannot claim payload-shape proof without supplying the schema
  bytes. A kind with no supplied schema and no declared `payloadSchemaRef` is not
  payload-validated, so provenance-only kinds are unaffected. The caller supplies
  the schema bytes — the in-tree host reads `factschema/schema/*.json`, an
  out-of-tree collector reads them from the pinned
  `factschema/fixturepack` — so this package stays dependency-free and
  performs no I/O. `CompileSchema` lets a caller pre-check that a schema is
  within the supported subset, and `ValidatePayloadSchemas` runs only this
  payload-shape check for runtime hosts that have already applied the SDK result
  contract.
  For host-driven conformance, a manifest can declare `payloadSchemaRef` on an
  `emittedFacts[]` entry so the in-tree host maps the namespaced component kind
  to that fixture-pack schema shape before calling this harness.
- **Redaction** — fixtures are rejected for credential-bearing payload keys or
  source URIs (delegated to the SDK validator).
- **Claim lifecycle** — fixtures carry a complete claim, generation, and source
  reference that agree with each other.
- **Status reporting and retry behavior** — status classes, partial/retryable
  states, and `retry_after_seconds` are validated per the SDK contract.
- **Reducer consumer contract** — optional component facts may only declare the
  `source_evidence_only:no_graph_truth` reducer phase today. Reserved core facts
  require every trusted phase and allow no extra phase other than source-only.

See [trusted core fact context](../../docs/conformance-grants.md) for the
context API, host responsibilities, and current proof limits.

It fails closed (`status: failed`) on unversioned fact kinds, missing proof
metadata, undeclared or unsafe fixtures, an unsupported mode, or when no fixture
is supplied.

## Usage

```go
raw, _ := os.ReadFile("manifest.yaml")
var manifest conformance.Manifest
_ = yaml.Unmarshal(raw, &manifest) // your package already depends on a YAML codec

result, _ := mycollector.Collect(claim, report, opts) // a collector.Result

report := conformance.Run(conformance.Request{
    Manifest: manifest,
    Fixtures: []collector.Result{result},
    Mode:     conformance.ModeFixture,
})
if !report.OK() {
    // report.Findings explains every blocker; report marshals to stable JSON.
}
```

The harness leaves manifest YAML decoding to the caller so this module stays
dependency-free; `Manifest` carries both `yaml` and `json` struct tags. A
working out-of-tree example lives in
the upstream Eshu `examples/collector-extensions/scorecard/conformance_harness_test.go`.

## Producer-fixture recording and verification

Out-of-tree collectors can also record and verify deterministic, share-safe
producer fixtures in pure memory (zero file or network I/O) using
`RecordProducerFixture` and `VerifyProducerFixture`:

- **Validation** — fails closed on empty results (unless `AllowEmptyFacts` is
  set), optional `Contract` or `Manifest` conformance checks, and caller-supplied
  `PayloadSchemas` (requiring every emitted fact kind to have a schema entry
  unless listed in `AllowUnschematizedKinds`).
- **Canonicalization** — outputs deterministic two-space indented JSON with
  sorted object keys, HTML escaping off, preserved numeric literals, envelope
  `observed_at` normalized to `CanonicalObservedAt`, envelope generation IDs
  derived deterministically from `scope_id`, sorted `facts`, `tombstones`, and
  `statuses`, and a single trailing newline while keeping fact `payload`
  subtrees verbatim (aside from key order and optional `HostRewrites`).
- **Share-safety** — rejects sensitive keys (`collector.ValidateShareSafeKeys`,
  preserving verified `azure_tag_observation` HMAC markers), loopback or
  unspecified URLs (`127.0.0.0/8`, `localhost`, `::1`, `0.0.0.0`),
  credential-bearing URLs, raw secret indicators (PEM private keys, AWS access
  keys, GitHub/GitLab tokens, non-redacted Bearer tokens), and optionally any
  HTTP(S) URL host outside reserved placeholder domains and `AllowedURLHosts`.
- **Determinism and pins** — `VerifyProducerFixture` invokes `Collect` twice to
  catch wall-clock, ephemeral-port, or map-order leaks, compares against optional
  `CommittedJSON` (reporting the first differing line) and `CommittedSHA256`,
  and `ProducerFixtureArtifact.Pin` emits a `ProducerFixturePin` metadata record.

## Scope

Fixture conformance proves package shape and SDK result validity. It does not
prove hosted activation, graph truth, API/MCP readback, or production safety —
those require the Compose and reducer/query proofs described in the
[Collector Extraction Policy](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/public/reference/collector-extraction-policy.md).
