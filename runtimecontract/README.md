# Runtime Contract Module

This module publishes the zero-parser shared runtime and query contracts a
standalone Eshu API server needs: truth and scope lifecycles, the graph
edge-type registry and read-side graph leaf, operator status report
shapes, governance audit events, auth/session context and admission
contracts, query wire/port primitives, and the frozen telemetry vocabulary. It
never imports Eshu core, sibling `eshu-sdk` modules, parsers, collectors,
the reducer, or storage code; the only external dependency is the
OpenTelemetry API (`go.opentelemetry.io/otel`, `attribute`/`codes`/`trace`).

Ported from Eshu core `go/internal/{truth,scope,graph,governanceaudit,status,telemetry,codeprovenance,buildinfo,tfstatewarning,query/auth,query/querycontract}`
at the core commit recorded in
[docs/provenance.md](../docs/provenance.md). Core adopts these packages by alias in the
follow-up AC3 change; until then both copies must stay byte-identical in
names, JSON tags, and string values.

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/runtimecontract`
- Tag prefix: `runtimecontract/vX.Y.Z`
- Latest published tag: `runtimecontract/v0.6.1` (see [CHANGELOG.md](CHANGELOG.md) and [docs/compatibility.md](../docs/compatibility.md))

There is no root Go module. Each module is tested and versioned
independently.

## Contracts

- `truth/` — evidence layers, citations, provenance, deployment tiers.
- `scope/`, `scope/selection/`, `scope/org/shard/` — ingestion scope and
  generation lifecycles, selection summaries, org sharding.
- `graph/`, `graph/edgetype/` — Cypher statement/executor value types,
  entity merge statement builder, infra search-key constants, uid/id
  constraint label sets, and the edge-type registry.
- `status/` plus `shared`, `queue`, `generation`, `changedsince`,
  `cloud`, `semantic`, `collector`, `tfstate` — status reports, the
  `Reader` seam, JSON/text rendering, and the HTTP handler.
- `telemetrycontract/` plus `observability`, `thirdparty` — span names,
  metric dimension keys, log keys, bootstrap settings, and loggers.
- `governanceaudit/`, `codeprovenance/`, `exactdeadcode/`, `buildinfo/`,
  `tfstatewarning/` — audit events, code provenance methods, pure-Go per-scope
  dead-code reachability evaluator and 6-clause fail-closed exactness certifier,
  build version reporting, and Terraform state warning classification.
- `auth/`, `auth/session/` — request-scoped auth context, permission-catalog
  gates, sign-in policy/audit-append/login admission ports, MFA recovery
  code issuance, and browser-session cookie/timeout contracts.
- `querycontract/` plus `fields`, `pagination`, `rowvalue` — response/error
  envelopes, truth/freshness/profile vocabularies, capability registry,
  bounded graph-read error mapping, repository-access authorization,
  collector-list readiness, `GraphQuery`/`ContentStore` read ports, sparse
  field projection, cursor pagination, and row-value decoding.

## What stays out

- Graph schema DDL, batch writers, and index guards: core owns writes.
- Telemetry `Instruments`, providers, exporters, and registration: core
  owns runtime wiring; this module carries names only.
- `core/auth` database/keyring/provider wiring and route-policy ledgers:
  core owns auth implementation; this module carries shared `auth`
  context/admission and `auth/session` contracts only.
- Query HTTP handlers, content artifacts, recovery handlers, queue, and
  storage/graph drivers: server internals, never a shared contract (this
  module carries `querycontract` wire shapes and read ports only).
