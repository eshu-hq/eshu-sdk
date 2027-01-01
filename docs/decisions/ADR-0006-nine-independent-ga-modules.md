# ADR-0006: Nine independent GA Go modules, adding otel

## Status

Superseded by
[ADR-0007](ADR-0007-eleven-independent-modules.md). Previously superseded
[ADR-0005](ADR-0005-eight-independent-ga-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md), [compatibility policy](../compatibility.md), and
[telemetry reference](../reference/telemetry.md).

## Context

[ADR-0005](ADR-0005-eight-independent-ga-modules.md) shipped eight independent
Go modules while keeping `runtimecontract` strictly OpenTelemetry API-only
(`scripts/ci/check-runtimecontract-deps.sh`) and `collector` free of
OpenTelemetry SDK or Prometheus dependencies.

Because `eshu-sdk` shipped only telemetry constant names and an API-only
`slog.Handler`, every service and short-lived `--sdk-stdio` collector across
the Eshu ecosystem either duplicated OpenTelemetry SDK plumbing, ran against
global no-op providers, lacked a global W3C `TraceContext` + `Baggage`
propagator, or bypassed canonical JSON logging.

Adding OpenTelemetry SDK, OTLP gRPC/HTTP exporters, `otelhttp`, and
`prometheus/client_golang` directly into `runtimecontract` or `collector` would
violate their lean contract boundaries and force heavyweight runtime
dependencies onto contract-only consumers.

## Decision

Ship the SDK as nine independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/otel`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `apicontract` | Frozen HTTP API envelope media type (deprecated in favor of `wirecontract/httpwire.EnvelopeMIME`) | standard library only |
| `collector` | Out-of-tree collector request/result protocol (`TraceContext`, `Telemetry` deltas), paging, streaming, scope cursors, validation, transport, redaction, conformance | `gopkg.in/yaml.v3` |
| `factschema` | Typed fact payload structs, JSON Schemas, fixtures, `StableID` helpers, `packageidentity`, contract assertions | `github.com/invopop/jsonschema` |
| `otel` | Canonical OpenTelemetry/Prometheus/logging bootstrap (`BootstrapService`, `BootstrapCollector`), W3C trace propagation, `otelhttp` helpers, and `ManualReader` to `collector.Result.Telemetry` conversion | `collector`, `runtimecontract`, OpenTelemetry SDK/exporters/`otelhttp`, `prometheus/client_golang` |
| `parsercontract` | Pure-Go parser/core shared analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, and static Terraform resource classifier | standard library + `github.com/pelletier/go-toml/v2` |
| `runtimecontract` | Zero-parser shared runtime, auth/session, truth, scope, status, telemetry-name, query, and exact dead-code contracts | OpenTelemetry API only (test-only: `stretchr/testify`) |
| `terraformschema` | Embedded multi-major Terraform provider schema bundles, strict loader, exact/union/not-found resolver, sensitive and write-only metadata, identity-key inference, and `slimschema` CLI | standard library only, `CGO_ENABLED=0` |
| `wirecontract` | HTTP API wire envelopes, `httpwire`, `resultshape`, `codegraph` DTOs/schemas, query profiles, freshness causes, MCP tool-definition shape, client env registry | standard library only |
| `workflowv1` | Versioned `workflow.v1` HTTP/JSON protocol types, 21-route table across claim/control/report/read planes, closed/open enums, validators, coded error envelopes, commit bounds, pure pacing hysteresis, and deterministic family fairness scheduler | standard library only, `CGO_ENABLED=0` |

`otel` is the first SDK module allowed to depend on published sibling SDK
contract modules (`collector` and `runtimecontract`). All eight leaf contract
modules remain mutually independent and never import `otel`.

## Consequences

- `runtimecontract` and `collector` stay lean and continue passing their strict
  zero-SDK dependency guards (`scripts/ci/check-runtimecontract-deps.sh`).
- Long-running Eshu services (`eshu`, `eshu-api`, `eshu-mcp`, `eshu-workflow`,
  etc.) share one canonical `otel.BootstrapService` with a private Prometheus
  registry, optional OTLP gRPC/HTTP export, global W3C propagation, and
  `otelhttp` helpers.
- Short-lived `--sdk-stdio` collectors share `otel.BootstrapCollector`,
  extracting W3C trace context from `collector.Request.TraceContext` (or
  `TRACEPARENT`/`TRACESTATE`), relaying bounded `ManualReader` deltas in
  `collector.Result.Telemetry`, and bounding OTLP trace flush non-fatally.
- Release ordering: when `otel` requires new symbols in `collector` or
  `runtimecontract`, those leaf modules must be tagged and proxy-proved first,
  then `otel/go.mod` must pin the published tags directly with zero `replace`
  directives (enforced by `scripts/ci/release-verify.sh`) before merging and
  tagging `otel/vX.Y.Z`.
- A dedicated dependency guard (`otel/depguard_test.go`, `otel/boundary_test.go`,
  `scripts/ci/check-otel-deps.sh`, and `scripts/ci/test-otel-depguard.sh`)
  forbids Eshu core, companion services, database/graph drivers, parsers, and
  unrelated sibling SDK modules, while sibling depguards forbid `otel`.
- A ninth module joins the CI matrix, coverage floor (`90.0`), Dependabot, and
  release verification workflow.
