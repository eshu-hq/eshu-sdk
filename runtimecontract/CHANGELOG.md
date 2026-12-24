# Changelog

This file records the new `github.com/eshu-hq/eshu-sdk/runtimecontract`
module path. It starts an independent version line; there is no prior
in-tree tag for this path. Candidate entries describe source changes; tag
publication and production consumer support are separate states.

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
