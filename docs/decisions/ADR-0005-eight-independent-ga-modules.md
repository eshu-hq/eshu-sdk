# ADR-0005: Eight independent GA Go modules, promoting workflowv1

## Status

Superseded by [ADR-0006](ADR-0006-nine-independent-ga-modules.md).
Previously superseded
[ADR-0004](ADR-0004-seven-independent-ga-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md), [provenance](../provenance.md), and the
[compatibility policy](../compatibility.md).

## Context

[ADR-0004](ADR-0004-seven-independent-ga-modules.md) shipped seven independent
Go modules while the `workflow.v1` HTTP/JSON protocol contract lived as a
subpackage inside the `github.com/eshu-hq/eshu-workflow` service repository
(`eshu-workflow/workflowv1`).

Having Eshu core import `github.com/eshu-hq/eshu-workflow/workflowv1` creates a
reverse dependency from core onto a companion service repository whose root
`go.mod` carries service dependencies (`pgx/v5`, `prometheus/client_golang`,
OpenTelemetry SDK). Both Eshu core and `eshu-workflow` (`claim-plane` and
`workflow-coordinator`) need the exact same wire contract without either
repository depending on the other's service module.

No existing `eshu-sdk` module fits cleanly:

- `runtimecontract` carries OpenTelemetry API dependencies and serves API/MCP
  query and status surfaces; `workflowv1` is strictly stdlib-only so core,
  coordinators, claim-plane servers, and extension hosts inherit zero external
  dependencies.
- `wirecontract` is byte-pinned to client-facing API/MCP query envelopes and
  client env registries, whereas `workflow.v1` is an internal control, claim,
  report, and status-read protocol between core and `eshu-workflow` with its
  own major-version negotiation (`Workflow-Protocol-Version`).

## Decision

Ship the SDK as eight independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/workflowv1`, promoted verbatim from
`eshu-workflow/workflowv1`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `apicontract` | Frozen HTTP API envelope media type (deprecated in favor of `wirecontract/httpwire.EnvelopeMIME`) | standard library only |
| `collector` | Out-of-tree collector request/result protocol, paging, streaming, scope cursors, validation, transport, redaction, conformance | `gopkg.in/yaml.v3` |
| `factschema` | Typed fact payload structs, JSON Schemas, fixtures, `StableID` helpers, `packageidentity`, contract assertions | `github.com/invopop/jsonschema` |
| `parsercontract` | Pure-Go parser/core shared analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, and static Terraform resource classifier | standard library + `github.com/pelletier/go-toml/v2` |
| `runtimecontract` | Zero-parser shared runtime, auth/session, truth, scope, status, telemetry-name, query, and exact dead-code contracts | OpenTelemetry API only (test-only: `stretchr/testify`) |
| `terraformschema` | Embedded multi-major Terraform provider schema bundles, strict loader, exact/union/not-found resolver, sensitive and write-only metadata, identity-key inference, and `slimschema` CLI | standard library only, `CGO_ENABLED=0` |
| `wirecontract` | HTTP API wire envelopes, `httpwire`, `resultshape`, `codegraph` DTOs/schemas, query profiles, freshness causes, MCP tool-definition shape, client env registry | standard library only |
| `workflowv1` | Versioned `workflow.v1` HTTP/JSON protocol types, 21-route table across claim/control/report/read planes, closed/open enums, validators, coded error envelopes, commit bounds, pure pacing hysteresis, and deterministic family fairness scheduler | standard library only, `CGO_ENABLED=0` |

The isolation invariants from ADR-0001 through ADR-0004 hold across all eight
modules: each owns its `go.mod` (minimum Go `1.26.12`), `CHANGELOG.md`, and
`<module>/vX.Y.Z` tags, with no root module, workspace, `replace` directive,
or build-time import of Eshu core, companion service repositories, or sibling
`eshu-sdk` modules.

## Consequences

- Both Eshu core and `eshu-workflow` import
  `github.com/eshu-hq/eshu-sdk/workflowv1` directly; `eshu-workflow/workflowv1`
  can remain a thin type-alias and re-export wrapper over the SDK module with
  zero wire-tag, route-path, or enum drift.
- A dedicated dependency guard
  ([`workflowv1/depguard_test.go`](../../workflowv1/depguard_test.go),
  [`workflowv1/boundary_test.go`](../../workflowv1/boundary_test.go),
  [`scripts/ci/check-workflowv1-deps.sh`](../../scripts/ci/check-workflowv1-deps.sh),
  and seeded RED/GREEN
  [`scripts/ci/test-workflowv1-depguard.sh`](../../scripts/ci/test-workflowv1-depguard.sh))
  enforces that the module closure stays stdlib-only, `CGO_ENABLED=0`, and free
  of Eshu core, `eshu-workflow`, sibling `eshu-sdk`, and third-party imports.
- An eighth tag line joins the CI, coverage floor (95.0), Dependabot, and
  release verification matrix.
