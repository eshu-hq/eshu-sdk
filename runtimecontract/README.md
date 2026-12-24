# Runtime Contract Module

This module publishes the zero-parser shared runtime and query contracts a
standalone Eshu API server needs: truth and scope lifecycles, the graph
edge-type registry and read-side graph leaf, operator status report
shapes, governance audit events, and the frozen telemetry vocabulary. It
never imports Eshu core, sibling `eshu-sdk` modules, parsers, collectors,
the reducer, or storage code; the only external dependency is the
OpenTelemetry API (`go.opentelemetry.io/otel`, `attribute`/`codes`/`trace`).

Ported from Eshu core `go/internal/{truth,scope,graph,governanceaudit,status,telemetry,codeprovenance,buildinfo,tfstatewarning}`
at the core commit recorded in
[docs/provenance.md](../docs/provenance.md) (Refs eshu-hq/eshu-sdk#143,
epic eshu-hq/eshu#13254). Core adopts these packages by alias in the
follow-up AC3 change; until then both copies must stay byte-identical in
names, JSON tags, and string values.

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/runtimecontract`
- Tag prefix: `runtimecontract/vX.Y.Z`
- Prepared candidate: `v0.1.0-rc.1` (see CHANGELOG.md; no tag cut yet)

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
- `governanceaudit/`, `codeprovenance/`, `buildinfo/`,
  `tfstatewarning/` — audit events, code provenance methods, build
  version reporting, and Terraform state warning classification.

## What stays out

- Graph schema DDL, batch writers, and index guards: core owns writes.
- Telemetry `Instruments`, providers, exporters, and registration: core
  owns runtime wiring; this module carries names only.
- Content artifacts, recovery handlers, query handlers, auth, queue, and
  storage: server internals, never a shared contract.
