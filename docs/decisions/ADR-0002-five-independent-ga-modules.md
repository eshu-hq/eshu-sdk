# ADR-0002: Five independent GA Go modules, no core import

## Status

Superseded by [ADR-0003](ADR-0003-six-independent-ga-modules.md) (which adds
`parsercontract` as the sixth independent Go module). Historical record of
the five-module GA milestone; previously superseded
[ADR-0001](ADR-0001-three-independent-modules.md).

## Context

[ADR-0001](ADR-0001-three-independent-modules.md) extracted three
independent Go modules from Eshu core — `collector`, `factschema`, and
`wirecontract` — so collectors, the core reducer, and thin clients could
share fact and API shapes without importing core.

As standalone API and MCP servers (`eshu-api`, `eshu-mcp`) split out of
Eshu core, two further contract boundaries appeared that did not fit
inside the original three modules:

- Clients and servers needed a minimal, standard-library-only home for
  the frozen HTTP API envelope media type constant (`EnvelopeMIMEType`)
  without pulling in larger wire or runtime packages.
- Standalone API and query servers needed shared runtime contracts
  (truth, scope, status, governance audit, auth/session, telemetry
  names, query contracts, and the read-side graph leaf) without
  importing parsers, ingestion collectors, the reducer, storage drivers,
  or OpenTelemetry SDK exporters.

Meanwhile, all modules reached general availability (GA) on Go `1.26.12`
and established `github.com/eshu-hq/eshu-sdk/*` as the canonical SDK
import root.

## Decision

Ship the SDK as five independent Go modules in this repository:

| Module | Scope | GA release tag (at `2ed3d06`, 2026-12-24) |
| --- | --- | --- |
| `apicontract` | Frozen HTTP API envelope media type (`EnvelopeMIMEType`), standard library only | `apicontract/v0.1.0` |
| `collector` | Out-of-tree collector request/result protocol, paging, validation, transport, redaction, conformance | `collector/v0.2.0` |
| `factschema` | Typed fact payload structs, JSON Schemas, fixtures, `StableID` helpers, contract assertions | `factschema/v0.1.0` |
| `runtimecontract` | Zero-parser shared runtime, auth/session, truth, scope, status, telemetry-name, and query contracts | `runtimecontract/v0.1.0` |
| `wirecontract` | HTTP API wire envelopes, query profiles, freshness causes, MCP tool-definition shape, client env registry | `wirecontract/v0.1.0` |

Keep the original isolation invariants from ADR-0001 across all five
modules:

- Each module owns its own `go.mod` (minimum Go `1.26.12`),
  `CHANGELOG.md`, and `<module>/vX.Y.Z` Git tags.
- No root `go.mod`, no Go workspace, no `replace` directives, and zero
  build-time imports of Eshu core internals.
- Eshu core keeps authority over admission, grants, graph writes,
  queues, leases, and durable state.
- `github.com/eshu-hq/eshu-sdk/*` is the canonical GA SDK for all new
  collectors, clients, and standalone services. Legacy
  `github.com/eshu-hq/eshu/sdk/go/*` paths remain only as legacy
  compatibility and gate inputs in core and define distinct Go types
  (not drop-in replacements).

## Consequences

- Consumers import only the narrow contract module they need and pin
  exact tags per the [compatibility policy](../compatibility.md); never
  rely on `@latest`, workspaces, or `replace` directives as release
  evidence.
- Every module must continue to build, test, vet, and lint on its own
  with `GOWORK=off` (verified in `make pre-push` and CI).
- `runtimecontract` carries a dedicated zero-parser dependency guard
  ([`runtimecontract/depguard_test.go`](../../runtimecontract/depguard_test.go)
  and [`scripts/ci/check-runtimecontract-deps.sh`](../../scripts/ci/check-runtimecontract-deps.sh))
  so its production closure stays restricted to the standard library and
  the OpenTelemetry API, with `github.com/stretchr/testify` kept
  test-only.
- Maintaining five independent tag lines expands the release and CI
  verification matrix, and GA tag availability alone still does not
  qualify a deployed consumer/core pair without per-consumer CI and
  deployment gates.
- Because legacy `github.com/eshu-hq/eshu/sdk/go/*` paths remain
  distinct Go types while core compatibility gates still reference them,
  docs must keep stating canonical import paths explicitly. See
  [Reference](../reference/README.md).
