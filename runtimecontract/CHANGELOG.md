# Changelog

This file records the new `github.com/eshu-hq/eshu-sdk/runtimecontract`
module path. It starts an independent version line; there is no prior
in-tree tag for this path. Candidate entries describe source changes; tag
publication and production consumer support are separate states.

## [Unreleased]

## [0.1.0] - Prepared (unpublished)

Stable (non-RC) cut of the `runtimecontract` line. Prepared source only: no `runtimecontract/v0.1.0` tag exists until the
`release` workflow creates it after merge, and nothing here claims consumer qualification or deployed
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
