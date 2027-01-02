# eshu-sdk

> **New to Eshu?** Start at [eshu-hq/eshu](https://github.com/eshu-hq/eshu) ([Start Here](https://github.com/eshu-hq/eshu/blob/main/docs/public/start-here.md) · [Glossary](https://github.com/eshu-hq/eshu/blob/main/docs/public/glossary.md) · [Repository Map](https://github.com/eshu-hq/eshu/blob/main/REPOSITORIES.md)).

Status: thirteen independent Go modules — nine have published GA tags
(`collector/v0.6.3`, `factschema/v0.4.0`, `otel/v0.1.0`,
`parsercontract/v0.1.0`, `runtimecontract/v0.6.1`, `terraformschema/v0.1.0`,
`wirecontract/v0.3.1`, `workflowv1/v0.1.1`, and deprecated
`apicontract/v0.1.1`), and three (`registry`, `rulepack`, `collectorpack`) are
prepared candidates awaiting initial `v0.1.0` tagging. See the
[compatibility policy](docs/compatibility.md) for exact versions, consumer
qualification rules, and release-candidate history.

A twelfth module, `reducer`, is an alpha `v0.x` module released through the same
workflow (first tag `reducer/v0.1.0`, cut after merge); its
`reducer-sdk/v1alpha1` contract is proposed, not accepted. The thirteenth
module, `collectorpack`, is the `collector-pack/v1` declarative HTTP collector
contract
([ADR-0009](docs/decisions/ADR-0009-thirteen-independent-modules.md)).

In short: these are the shared Go libraries that let code outside Eshu
core speak Eshu's data formats without importing core itself. Eshu is a
**self-hosted context graph** that collects facts — small typed records about
software systems — from many collector programs. Collectors, `eshu-parser`,
`eshu-workflow`, and the core reducer (the part that turns facts into a
queryable graph) have to agree byte-for-byte on shared formats and pure
analysis/codec/protocol contracts.
This repo holds that agreement as **thirteen independent Go modules** (nine GA,
three unreleased `v0.1.0` candidates, and the alpha `reducer`). There's no root
module and nothing here runs as a service.

```mermaid
flowchart LR
    C["Collector programs<br/>(separate repos)"] -->|"facts, using<br/>collector + factschema + otel"| R["Eshu core reducer<br/>(parsercontract + rulepack)"]
    R --> G["Graph and API<br/>(runtimecontract + otel + apicontract)"]
    G -->|"answers, decoded with<br/>wirecontract + apicontract"| CLI["Thin command-line clients<br/>(rulepack + registry)"]
    SDK["eshu-sdk (this repo):<br/>apicontract · collector · collectorpack · factschema · otel · parsercontract · reducer (alpha) · registry · rulepack · runtimecontract · terraformschema · wirecontract · workflowv1"] -.->|"shared types & telemetry"| C
    SDK -.-> R
    SDK -.-> G
    SDK -.-> CLI
```

Collectors emit facts shaped by `collector` and `factschema`, and the
reducer reads those same shapes. API clients decode answers with
`wirecontract` and share the API envelope MIME type via `apicontract`, while
standalone API servers share query/runtime types through `runtimecontract`.
You only get types and validators here, no running services.

## When it fits, and when it doesn't

Reach for these modules when you're writing a collector, a reducer, a
standalone API server, or a client that has to produce or consume Eshu fact or
API formats from outside core. New collectors and clients should import
`github.com/eshu-hq/eshu-sdk/*`.

Don't use them to reach into core behavior. Admission, grants, graph
writes, queues, and durable state stay in core on purpose. The package
comment in [wirecontract/doc.go](wirecontract/doc.go) lists exactly
what's left out and why.

## Shortest path in

All thirteen modules require Go `1.26.12` or newer (check the `go` line in each
`go.mod`). Pin exact module versions from the
[compatibility policy](docs/compatibility.md); never use `@latest` as release
evidence.

| Module | Latest published tag | Purpose |
| --- | --- | --- |
| `github.com/eshu-hq/eshu-sdk/apicontract` **(deprecated)** | `apicontract/v0.1.1` | Deprecated: frozen API envelope MIME type constant (`EnvelopeMIMEType`); use `wirecontract/httpwire.EnvelopeMIME` for new code |
| `github.com/eshu-hq/eshu-sdk/collector` | `collector/v0.6.3` | Out-of-tree collector request/result protocol (`TraceContext`, `Telemetry` deltas), paging, streaming, scope cursors, validation, redaction, conformance, producer fixtures, component grants, opt-in SSRF HTTPS transport guard |
| `github.com/eshu-hq/eshu-sdk/collectorpack` | unreleased (`v0.1.0` candidate) | Declarative `collector-pack/v1` HTTP collector contract, strict decoder, canonical digest, validator, execution engine, and Docker-free six-cell conformance suite |
| `github.com/eshu-hq/eshu-sdk/factschema` | `factschema/v0.4.0` | Canonical typed fact payload structs, JSON Schemas, fixtures, `docfacts`, and `StableID` helpers |
| `github.com/eshu-hq/eshu-sdk/otel` | `otel/v0.1.0` | Canonical OpenTelemetry/Prometheus/logging bootstrap (`BootstrapService`, `BootstrapCollector`), W3C trace propagation, `otelhttp` helpers, and `ManualReader` to `collector.Result.Telemetry` relay |
| `github.com/eshu-hq/eshu-sdk/parsercontract` | `parsercontract/v0.1.0` | Pure-Go parser/core analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, and Terraform resource classifier |
| `github.com/eshu-hq/eshu-sdk/reducer` | `reducer/v0.1.0` after the first release (alpha `v0.x`; not yet tagged) | `reducer-sdk/v1alpha1` reducer plugin request, node/edge/finding intents, NDJSON stream, JSON Schemas, and offline conformance harness (standard library plus `runtimecontract/truth`) |
| `github.com/eshu-hq/eshu-sdk/registry` | unreleased (`v0.1.0` candidate) | Community extension registry index schema (`eshu.dev/community-extension-index/v1alpha1`), strict YAML decoder, publisher namespace check, and offline verifier |
| `github.com/eshu-hq/eshu-sdk/rulepack` | unreleased (`v0.1.0` candidate) | Declarative `correlation-pack/v1` rule-pack contract, strict decoder, canonical digest, validator, pure evaluator, host manifest decoder, candidate model, and Docker-free six-cell conformance suite |
| `github.com/eshu-hq/eshu-sdk/runtimecontract` | `runtimecontract/v0.6.1` | Zero-parser shared runtime, auth/session, truth, scope, query, telemetry, and exact dead-code contracts |
| `github.com/eshu-hq/eshu-sdk/terraformschema` | `terraformschema/v0.1.0` | Embedded multi-major Terraform provider schema bundles, strict loader, exact/union resolver, sensitive and write-only attributes, identity keys (stdlib only) |
| `github.com/eshu-hq/eshu-sdk/wirecontract` | `wirecontract/v0.3.1` | HTTP API wire envelopes, `httpwire`, `resultshape`, `codegraph` DTOs/schemas, query profiles, MCP tool-definition shape, and client env registry |
| `github.com/eshu-hq/eshu-sdk/workflowv1` | `workflowv1/v0.1.1` | Versioned `workflow.v1` HTTP/JSON protocol types, 22-route table (including `CoordinatorStatusSnapshot`), closed enums, validators, pacing, fairness, and commit-fence contract shared by Eshu core and `eshu-workflow` (stdlib only) |

```sh
go get github.com/eshu-hq/eshu-sdk/collector@v0.6.3
go get github.com/eshu-hq/eshu-sdk/factschema@v0.4.0
go get github.com/eshu-hq/eshu-sdk/otel@v0.1.0
go get github.com/eshu-hq/eshu-sdk/parsercontract@v0.1.0
go get github.com/eshu-hq/eshu-sdk/runtimecontract@v0.6.1
go get github.com/eshu-hq/eshu-sdk/terraformschema@v0.1.0
go get github.com/eshu-hq/eshu-sdk/wirecontract@v0.3.1
go get github.com/eshu-hq/eshu-sdk/workflowv1@v0.1.1
# Deprecated (existing consumers only; new code should use wirecontract/httpwire.EnvelopeMIME):
# go get github.com/eshu-hq/eshu-sdk/apicontract@v0.1.1
```

Then import what you need. [Getting started](docs/getting-started/README.md)
has the per-module imports and the version check worth doing before
you rely on a tag. [Reference](docs/reference/README.md) covers all thirteen
modules and how legacy in-core module paths relate to these.

## Documentation

| Doc | What's in it |
| --- | --- |
| [Docs index](docs/README.md) | Every docs section and detailed contract page, grouped |
| [Getting started](docs/getting-started/README.md) | Pick an exact version, `go get` it, and make a first import |
| [Guides](docs/guides/README.md) | Wire up a collector; decode facts and API answers |
| [Concepts](docs/concepts/README.md) | The thirteen SDK modules (nine GA, three candidates, and the alpha `reducer`) and where each one stops |
| [Reference](docs/reference/README.md) | Module table, imports, dependencies, and versioning as it's practiced |
| [Telemetry reference](docs/reference/telemetry.md) | `BootstrapService`, `BootstrapCollector`, W3C propagation, `collector.Telemetry` bounds, and canonical JSON logging |
| [Diagrams](docs/diagrams/README.md) | Every diagram, each with a plain-text version |
| [Compatibility policy](docs/compatibility.md) | GA tags, checked versions, and acceptance state per module |
| [Command behavior](docs/command.md) | How a collector command swaps one JSON request and result with a core host |
| [Entrypoint generation](docs/entrypoints.md) | How the SDK renders a stdio collector command from a provider handler |
| [Conformance grants](docs/conformance-grants.md) | How trusted core fact context lets conformance checks cover reserved fact kinds |
| [Apicontract README](apicontract/README.md), [Collector README](collector/README.md), [Collectorpack README](collectorpack/README.md), [factschema README](factschema/README.md), [Otel README](otel/README.md), [Parsercontract README](parsercontract/README.md), [Reducer README](reducer/README.md), [Registry README](registry/README.md), [Rulepack README](rulepack/README.md), [Runtimecontract README](runtimecontract/README.md), [Terraformschema README](terraformschema/README.md), [wirecontract README](wirecontract/README.md), [Workflowv1 README](workflowv1/README.md) | The full contract surface for each module |
| [Entrypoint generator README](collector/cmd/collector-entrypoints-gen/README.md) | The one runnable tool in the tree |

## Canonical wire-shape contracts

- **`eshu-sdk` (`wirecontract`, `apicontract`, and `runtimecontract`)**
  publishes the pinned Go contract modules: `wirecontract` is byte-pinned to
  core `sdk/go/apicontract` via golden tests
  (`scripts/ci/test-wirecontract-core-pin.sh`), `apicontract` freezes
  `EnvelopeMIMEType`, and `runtimecontract` publishes shared zero-parser
  runtime and query contracts.
- **`eshu-mcp` (`contracts/shared-shapes/v1`)** publishes the pinned MCP
  shared-shapes reference mirror.
- **`eshu-api`** is the HTTP API server implementation consuming these contract
  modules and serving OpenAPI specifications.
- **[`eshu-hq/eshu`](https://github.com/eshu-hq/eshu)** owns the core platform
  pipeline (ingestion, reducer, graph projection) and deployment-wide OpenAPI
  specifications.

## Related repos

[Eshu core](https://github.com/eshu-hq/eshu) owns the host, ingester, and
reducer pipeline that consume facts shaped by these modules.
[eshu-api](https://github.com/eshu-hq/eshu-api),
[eshu-mcp](https://github.com/eshu-hq/eshu-mcp),
[eshu-cli](https://github.com/eshu-hq/eshu-cli),
[eshu-workflow](https://github.com/eshu-hq/eshu-workflow), and out-of-tree
collector repos import these modules. See
[Start Here](https://github.com/eshu-hq/eshu/blob/main/docs/public/start-here.md),
the [Glossary](https://github.com/eshu-hq/eshu/blob/main/docs/public/glossary.md),
and the [Repository Map](https://github.com/eshu-hq/eshu/blob/main/REPOSITORIES.md)
for the full layout.

## Development

Run `make pre-push` before you push. It builds, tests, vets, lints, and
checks tidy state, generation drift, and the file cap, with `GOWORK=off`
so each module proves it stands alone. See [CONTRIBUTING.md](CONTRIBUTING.md)
for prerequisites, per-module test commands, and PR expectations.

## Maintainer & Migration History

Historical records for maintainers auditing module extraction, provenance, and
release procedures:

- [Release checklist](docs/release.md) — how a tag gets cut and proved in CI
- [Identity migration](docs/identity-migration.md) — where `StableID` came from in core and how it landed in `factschema/identity`
- [Contracttest migration](docs/contracttest-migration.md) — how the generic contract helpers moved into `factschema/contracttest`
- [Migration evidence](docs/sdk-migration-evidence.md) — recorded schema comparisons and baseline proofs for module extraction
- [Provenance](docs/provenance.md) — source commit provenance, file by file

## Contributing, security, and license

See [CONTRIBUTING.md](CONTRIBUTING.md) and
[docs/contributing/README.md](docs/contributing/README.md) for contribution
guidelines. The license is MIT, in [LICENSE](LICENSE). Report security
problems privately through [GitHub Private Vulnerability
Reporting](https://github.com/eshu-hq/eshu/security/advisories/new); see
the [organization security
policy](https://github.com/eshu-hq/.github/blob/main/SECURITY.md). Do
not open a public issue for a vulnerability.
