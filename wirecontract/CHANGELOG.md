# Changelog

This file records the new `github.com/eshu-hq/eshu-sdk/wirecontract` module
path. It starts an independent version line; there is no prior in-tree tag
for this path. Candidate entries describe source changes; tag publication
and production consumer support are separate states. Check Git tags and
the Go proxy for current availability. See the
[compatibility policy](../docs/compatibility.md).

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this module follows the versioning rule in
[Contract System v1 §5](https://github.com/eshu-hq/eshu/blob/main/docs/internal/design/contract-system-v1.md#5-versioning-and-compatibility-policy):
a renamed field, retag, narrowed type, or changed meaning is a major bump;
an additive optional field or entry is a minor bump; docs-only is a patch.
The preferred prerelease line remains `v0.1.0` until stable qualification.

Tags for the new module use the Go subdirectory-module format after separate
release approval: `wirecontract/vX.Y.Z`.

## [Unreleased]

## [0.3.1] - 2026-12-31

### Fixed

- `wirecontract`: default `ParseGraphBackend("")` (empty or whitespace-only
  input) to canonical `GraphBackendNeo4j` instead of unsupported
  `GraphBackendNornicDB`, retaining `GraphBackendNornicDB` and explicit
  `"nornicdb"` parsing for source compatibility, and align `profile.go` with
  `runtimecontract/querycontract/profile.go` (locked by
  `scripts/ci/test-httpwire-parity.sh`) (eshu-hq/eshu-sdk#197).

### Added

- `wirecontract/codegraph`: export `RepoMapSchemaJSON()` as a non-breaking
  alias for `GetRepoMapSchemaJSON()`, add package doc in
  `wirecontract/resultshape/doc.go`, and scrub internal tracker references
  from `env.go` and its golden (eshu-hq/eshu-sdk#176).

### Deprecated

- `wirecontract/codegraph`: mark `GetRepoMapSchemaJSON()` deprecated in favor
  of `RepoMapSchemaJSON()` while keeping it exported as a forwarder
  (eshu-hq/eshu-sdk#176).

## [0.3.0] - Prepared (unpublished)

### Added

- New stdlib-only subpackage `wirecontract/codegraph` publishing canonical
  DTOs, closed vocabularies (stores, extractors, risk levels, ADR #2222
  resolution methods, capabilities, and parameter bounds), pure request,
  response-data, and mode-conditional `TruthEnvelope` validators (local SQLite
  vs hosted Neo4j), and embedded Draft 2020-12 JSON Schemas
  (`DetectChangesSchemaJSON`, `GetRepoMapSchemaJSON`) for `detect_changes` and
  `get_repo_map` (eshu-hq/eshu-sdk#164, PR #165, refs eshu-hq/eshu#13400).

## [0.2.0] - Prepared (unpublished)

### Added

- Export `NewRegistry(entries []Entry) (*Registry, error)` as the canonical
  constructor for `Registry` (eshu-hq/eshu-sdk#156).

### Deprecated

- Mark `New` deprecated as a one-line forwarder to `NewRegistry` so existing
  callers keep compiling without change.

## [0.1.0] - 2026-12-24

Published stable (non-RC) tag `wirecontract/v0.1.0` at commit `2ed3d06` (PR #153).
Tag publication does not by itself claim consumer qualification or deployed
acceptance (see [compatibility](../docs/compatibility.md)).

It follows `wirecontract/v0.1.0-rc.1` and adds the shared HTTP wire helpers (`httpwire`, `resultshape`) for
eshu-hq/eshu-sdk#144; the core-pinned wire shapes are unchanged.

### Changed

- Raise the minimum Go toolchain directive in `go.mod` from `1.26.11` to
  `1.26.12` to pick up standard library `net/http` fixes (`GO-2026-7049`).

### Added

- Shared HTTP wire helpers for eshu-api and eshu-mcp (eshu-hq/eshu-sdk#144):
  `httpwire` (`WriteJSON`, `AcceptsEnvelope`, `CorrelationID`, `EnvelopeMIME`,
  `JSONContentType`, with a shared golden that pins core's encoder bytes —
  HTML escaping off, trailing newline — closing the eshu-api/eshu-mcp
  `writeJSON` drift) and `resultshape` (the MCP `tools/call` result layout,
  hoisted from eshu-mcp). Both are standard library only.
- Initial module (Refs eshu-hq/eshu#9509, part of #6707): publishes the API
  wire shapes a thin Tier-2 CLI needs — response/truth/error envelopes,
  query profiles, graph backends, freshness causes, the MCP tool-definition
  shape, and the client-scoped environment registry with its pure validator
  — with JSON goldens pinned byte-for-byte to the core `sdk/go/apicontract`
  types and parity tests on the SDK side. No `go/internal` imports; stdlib
  only. The `wirecontract/v0.1.0-rc.1` tag is NOT cut here — a maintainer
  cuts it per [release and cutover](../docs/release.md) after merge.

## Convention for future entries

Add a new `## [Unreleased]` entry at the top of this file for every
merge-worthy user-facing change to this module, grouped under `### Added`,
`### Changed`, `### Deprecated`, `### Removed`, `### Fixed`, or `### Security`
as needed (omit empty groups). When a maintainer cuts a release:

1. Rename the top `[Unreleased]` section to `[X.Y.Z] - YYYY-MM-DD` using the
   version chosen per the breaking/additive/patch rule above.
2. Add a fresh empty `## [Unreleased]` section above it.
3. Follow the [release and cutover checklist](../docs/release.md) before
   tagging a new module release with `wirecontract/vX.Y.Z`.

A wire-protocol-breaking change additionally needs a new protocol version
per Contract System v1 §5; do not reuse the existing wire shape for an
incompatible change.
