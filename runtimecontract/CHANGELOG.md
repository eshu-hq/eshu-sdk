# Changelog

This file records the new `github.com/eshu-hq/eshu-sdk/runtimecontract`
module path. It starts an independent version line; there is no prior
in-tree tag for this path. Candidate entries describe source changes; tag
publication and production consumer support are separate states.

## [0.6.1] - 2026-12-31

### Fixed

- `querycontract`: default `ParseGraphBackend("")` (empty or whitespace-only
  input) to canonical `GraphBackendNeo4j` instead of unsupported
  `GraphBackendNornicDB`, retaining `GraphBackendNornicDB` and explicit
  `"nornicdb"` parsing for source compatibility and aligning
  `querycontract/profile.go` with `wirecontract/profile.go`
  (eshu-hq/eshu-sdk#197).

### Changed

- `status/...`: add godoc comments for all 41 exported symbols across
  `status/{generation,tfstate,queue,semantic,cloud,collector}`, replace stale
  `internal/status` references in `status/shared/doc.go` with
  `runtimecontract/status`, and remove internal phase references in
  `status/read_admission.go` (eshu-hq/eshu-sdk#197).

## [0.6.0] - 2026-12-30

### Added

- `querycontract/fields`: add `"changed_symbols"` and `"hubs"` to the
  recognized `collectionKeys` set for `IsCollectionKey` and `Set.Project`,
  preserving row markers, `rank_walk` `entity_id` retention, mixed-collection
  projection, and empty-collection retention (eshu-hq/eshu-sdk#193).

### Fixed

- `querycontract/fields`: restore extraction parity with `eshu-api`'s codegraph
  `detect-changes` and `repo-map` collection keys so consumers no longer need a
  local projection shim (eshu-hq/eshu-sdk#193).

## [0.5.0] - 2026-12-29

### Fixed

- `telemetrycontract.TraceHandler`: clone attribute slices in `WithAttrs` via
  immutable parent-linked nodes (`slices.Clip`) so sibling child loggers never
  alias backing arrays, and keep `trace_id`, `span_id`, `severity_number`, and
  pre-group attributes at the top level of canonical JSON log records even when
  `WithGroup` (including nested groups) is used (eshu-hq/eshu-sdk#182).

## [0.4.0] - 2026-12-28

### Added

- `graph`: add `KubernetesCrossplaneResource` to the UID uniqueness
  constraint label set, so `HasUIDUniquenessConstraint` and
  `UIDUniquenessConstrainedLabels` cover live Crossplane resources.

## [0.3.1] - 2026-12-28

### Fixed

- `exactdeadcode`: recognize zero-arg `func main()` in any `package main` file
  regardless of filename or directory (including root-level `app.go` with
  `ModulePath == "."`), add optional `FileRecord.PackageName` so non-`main`
  library `func main()` helpers are never misclassified as roots, and apply
  `Options.Offset` uniformly across `dead`, `test_only_consumers`, and
  `suppressed` while computing root/framework summaries from pre-bound totals
  (eshu-hq/eshu-sdk#177).

## [0.3.0] - 2026-12-28

### Added

- `exactdeadcode`: pure-Go, stdlib-only per-scope dead-code evaluator and
  6-clause fail-closed exactness certifier (`Evaluate`, `CertifyScope`,
  `ClassifyGoRoots`, `IsGoTestFile`, `ModeledGoFrameworks`) extracted from Eshu
  core so core `eshu` and `eshu-mcp` share one authoritative exactness
  predicate (eshu-hq/eshu-mcp#165).

## [0.2.0] - 2026-12-27

### Added

- `codeprovenance.MethodCompilerTypeCheck` (`"compiler_type_check"`, derived
  confidence `0.98`, non-inferred, reason `"Resolved by compiler type-checker analysis"`)
  so compiler type-checked edges such as pure-Go `go/types` no longer overload
  `MethodDeclared` (`0.95`, equal to `LegacyConfidence`) (eshu-hq/eshu-sdk#167).

## [0.1.0] - 2026-12-24

Published stable (non-RC) tag `runtimecontract/v0.1.0` at commit `2ed3d06` (PR #153).
Tag publication does not by itself claim consumer qualification or deployed
acceptance (see [compatibility](../docs/compatibility.md)).

It promotes `0.1.0-rc.1` and carries everything merged since: the zero-parser `auth`, `session`, and
`querycontract` packages (eshu-hq/eshu-sdk#147), which add exported API. This change adds no exported API and adds
the package-internal seam test
`TestServeHTTPRenderFailureHidesBackendText` (eshu-hq/eshu-sdk#152): it drives the real `status` HTTP handler
through the unexported `render` seam and proves the response carries only `RenderFailureMessage` while the
renderer error is still logged server-side.

## [0.1.0-rc.1]

- Initial port of the zero-parser shared runtime and query contracts from
  Eshu core at the commit recorded in `docs/provenance.md`: `truth`,
  `scope` (+ `selection`, `org/shard`), `graph` read-side leaf,
  `graph/edgetype`, `status` (+ 8 subpackages), `telemetrycontract`
  (+ `observability`, `thirdparty`), `governanceaudit`,
  `codeprovenance`, `buildinfo`, and `tfstatewarning`.
- Additive stdlib-only query-surface contracts ported from Eshu core:
  `auth` (+ `session`) and `querycontract` (+ `fields`, `pagination`,
  `rowvalue`).
- Dependency guard proving the module closure contains no Eshu core,
  tree-sitter, HCL, parser, collector-ingestion, reducer, projector,
  storage, or queue package.
