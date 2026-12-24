# Changelog archive (2)

Older entries of the `github.com/eshu-hq/eshu-sdk/factschema` changelog, moved here so
[CHANGELOG.md](CHANGELOG.md) stays under the repository file cap. The format and
versioning policy are the ones stated in CHANGELOG.md. Entries run newest first, from
`0.1.0-rc.19` back to `0.1.0-rc.16`. Earlier entries are in
[CHANGELOG-archive.md](CHANGELOG-archive.md).

## [0.1.0-rc.19] - Published (`factschema/v0.1.0-rc.19` at `5537eb64`, 2026-11-08)

Tagged `factschema/v0.1.0-rc.19` at the merge-#85 commit; the Go proxy lists
`v0.1.0-rc.19` with tag-ref origin `refs/tags/factschema/v0.1.0-rc.19`
(verified 2026-11-13 for eshu-hq/eshu#10621).

### Added

- `vulnerability.source_snapshot` gains one optional field,
  `covered_through` (RFC 3339; eshu-hq/eshu#10037 S3a; additive minor, no
  decode shim). Pointer with omitempty, additive-optional like
  `cache_expires_at`: a payload written before the window walk carries no key
  and decodes with a nil field. A rolling-window producer states how far its
  collection proved coverage; the host advances the stream cursor to that
  instant only inside the generation's commit transaction. Non-window
  snapshots omit it. No required field, existing field, stable key, schema
  version, or wire format changes; the generated schema only gains the
  optional property, mirrored into the fixture-pack copy in lockstep.

## [0.1.0-rc.18] - Published (`factschema/v0.1.0-rc.18` at `947f8449`, 2026-11-07)

Tagged `factschema/v0.1.0-rc.18` at the merge-#84 commit (which also carries
collector `v0.2.0-rc.4`); the Go proxy lists `v0.1.0-rc.18` with tag-ref origin
`refs/tags/factschema/v0.1.0-rc.18` (verified 2026-11-13 for
eshu-hq/eshu#10621).
It adds one optional field to one existing kind and rewords one attribution
line (the counter moves from rc.17 to rc.18; eshu-hq/eshu#9876 and core
eshu-hq/eshu#9882 item 4.5). No required field, existing field, stable key,
schema version, or wire format changes; the generated schema only gains one
optional property. File digests (SHA-256) at this source:
`schema/reducer_supply_chain_impact_finding.v1.schema.json`
`733575bfb56dd4fc54dd3eaffd48d3af3724db6cbe17f0d6c6d3db4f7d82b935`,
`fixturepack/payloads/source_terms_golden.json`
`d2572732bd167504eaa87e3c60c8dc21d7ce58e88887a116dfd3ee6091564bf8`.
The release workflow's `expect_file` pair is
`factschema/schema/reducer_supply_chain_impact_finding.v1.schema.json` with
the first digest.

### Changed

- `first_epss` source-snapshot attribution is the arbiter-approved line
  (eshu-hq/eshu#9876): `EPSS scores are provided by FIRST (Forum of Incident
  Response and Security Teams, Inc.), https://www.first.org/epss`. License
  stays `NOASSERTION`. Wording only, not legal clearance.

### Added

- `reducer_supply_chain_impact_finding` gains one optional field,
  `exploited_tier` (core eshu-hq/eshu#9882 item 4.5; additive minor, no decode
  shim). Pointer with omitempty, additive-optional like
  `os_package_match_derivation`: a payload written before the tier existed
  carries no key and decodes with a nil field. Closed vocabulary `kev`,
  `ssvc_active`, `epss`, `none`. No required field, existing field, stable
  key, schema version, or wire format changes; the generated schema only gains
  the optional property.

## [0.1.0-rc.17] - Published (`factschema/v0.1.0-rc.17` at `0acd485a`)

Tagged `factschema/v0.1.0-rc.17`; the Go proxy lists `v0.1.0-rc.17` with
tag-ref origin `refs/tags/factschema/v0.1.0-rc.17` (verified 2026-11-13 for
eshu-hq/eshu#10621).
It adds five optional fields to one existing kind, so the module bump is a
minor step within the 0.1 line (the counter moves from rc.16 to rc.17). No
required field, existing field, stable key, schema version, or wire format
changes; the generated schema only gains optional properties. File digests
(SHA-256) at this source:
`schema/vulnerability.go_call_reachability.v1.schema.json`
`9470f63b617a4650dcfe9dd73f65bf8cc794d204fd62e52c3b736397e55fba7d`,
`fixturepack/payloads/vulnerability.go_call_reachability.valid.json`
`cbcc32e16ab71db090acb25cd720f6c7d71cc52297a6513a6069b9ddadbdf48e`.

A second change in this candidate (core eshu-hq/eshu#10043) adds two optional
fields to `scanner_worker.warning`; it is the same kind of step, with the same
no-shim, no-stable-key, no-schema-version guarantees. File digests (SHA-256):
`schema/scanner_worker.warning.v1.schema.json`
`d1ded1c9cfe3703b6a72d6d53706116a23a436042e74d1acfbf35bc3bcff12a6`,
`fixturepack/payloads/scanner_worker.warning.valid.json`
`f8a9c84b816c38cb9e6568fdd6165a0c604bb7874b4203558b7e62c900cbd942`.

### Added

- `vulnerability.go_call_reachability` gains five optional provenance fields,
  `scan_level`, `scan_mode`, `scanner_version`, `source_commit_sha`, and
  `trace_count` (core eshu-hq/eshu#10026, part of eshu-hq/eshu#10002; additive
  minor, no decode shim). `scan_level` (`module`, `package`, or `symbol`) says
  how deep the scan went, so a reader can tell a `symbol` scan, the only kind
  that can show no call path exists, from a shallower one. `scan_mode` is
  `source` or `binary`. `scanner_version` names the scanner release,
  `source_commit_sha` the commit that was scanned, and `trace_count` how many
  traces the scanner found; `trace` carries one of them. `scan_level` and
  `scan_mode` are open strings: the schema does not restrict them and the
  decode does not check them, so a reader keeps a value it does not know. A
  payload without the keys decodes as before, with nil fields, and a value of
  the wrong JSON type now fails the decode as `input_invalid`.
- The struct documentation now states Eshu's trace order: `trace` runs entry
  point first and vulnerable symbol last, and `deepest_*` describes the last
  frame. This is the opposite of govulncheck's own order, which lists the
  vulnerable symbol first, so a producer reading govulncheck output reverses it.
  `position` stays one string rendered `filename:line:column`; govulncheck
  reports an object, so a producer renders it and drops the offset. No bytes on
  the wire change meaning: the order was already entry first in every recorded
  fact.
- The type documentation states what a producer writes for each outcome
  (`symbol`, `import`, `module`, `not_called`, and a partial scan, for which it
  writes no fact from the failed go.mod scan and warns instead) and ties
  `reachability_level` to `scan_level`: `import` and `module` are for package
  and module scans, and a symbol scan's package-only or module-only finding is
  `not_called`, because the reducer reads `import` as reachable. Every finding
  that names a module sets `deepest_module`, including a `not_called` finding
  with an empty `trace`: the core reducer joins on it, and a fact without it
  reads as "no govulncheck evidence loaded". The finding depth is the deepest
  finding for one (advisory, module) pair: govulncheck reports an advisory
  several times as the scan deepens (module, then package, then function), so a
  producer folds all of those messages into one fact before it picks the level,
  and never takes a level from a single message. The reducer also needs a
  `go_module_evidence` row and an `affected_package` row for the advisory and
  module; without either it emits no finding for that module. The `module`
  outcome reads in the reducer as "govulncheck matched only the vulnerable
  module, not an import or call". The generated schema is unchanged.
- The fixture pack's `vulnerability.go_call_reachability.valid.json` carries the
  five new fields, a frame `version`, and string positions, so a conformance run
  validates them against the schema. The invalid payload is unchanged.
- `scanner_worker.warning` gains two optional fields, `repository_id` and
  `relative_path` (core eshu-hq/eshu#10043, part of eshu-hq/eshu#10002;
  additive minor, no decode shim). They scope a failed or partial Go
  reachability scan (`analyzer: go_reachability`) to a repository and to the
  go.mod file that failed. `relative_path` is the slash-separated go.mod file
  path relative to the repository root, byte-equal to the `relative_path` on that
  file's `go_module_evidence` rows; blank or absent means the whole repository,
  and a warning with no `repository_id` joins nothing. The file path is the
  scope, not a module path, because a finding is keyed by the vulnerable
  dependency and a scan by its go.mod file. A producer MUST put the failure class
  in `reason`, MUST leave `warning_class` as the constant
  `scanner_worker_warning`, and MUST NOT write a `go_call_reachability` fact from
  the failed scan of a go.mod it warns about; a sibling go.mod's finished scan
  still writes its facts, even for the same dependency. The type documentation gives the reader
  rule: a reachable fact wins; any other fact, or none, beside a joined warning is
  missing evidence naming the `reason`; a `module` or `unknown` level fact with no
  joined warning keeps its own state, `module_only` or `unknown`. The core reducer does not read this kind
  yet (eshu-hq/eshu#10043); until that lands a failed scan stays unknown.
  Neither field is required, a payload without them decodes with nil fields, and
  a value of the wrong JSON type fails the decode as `input_invalid`. The
  hand-written `EncodeScannerWorkerWarning` writes both keys when set, and a new
  reflection test fails when any `Warning` field has no encoder line. The fixture
  pack's valid payload sets every optional field so a conformance run validates
  them; it is not the shape any one producer writes. The invalid payload is
  unchanged.
- The `go_call_reachability` failed-scan guidance no longer offers a
  `reachability_level "unknown"` fact: a producer that warns for a go.mod writes
  no fact from that go.mod's failed scan; a sibling go.mod's finished scan still
  writes its facts, even for the same dependency. No schema property changes, so that schema's digest is
  unchanged.

## [0.1.0-rc.16] - 2026-11-04

This tag is published. The `release` workflow ([run 41860075638](https://github.com/eshu-hq/eshu-sdk/actions/runs/41860075638))
verified commit `95bae1a95dd5080cb90fc3a120d99c18af872607`, created the tag
`factschema/v0.1.0-rc.16` at it on 2026-11-04, and the run concluded success.
It changes one fixture-pack payload and adds no field, so the module bump is a
minor step within the 0.1 line (the counter moves from rc.15 to rc.16). No
payload schema changes. File digest (SHA-256) at this source:
`fixturepack/payloads/source_terms_golden.json`
`c8a611ffb9afd154c3ecc3377ae73d073d1394086c3fdc569fa4470ede8ec6a4`.

### Added

- The shared `source_terms_golden.json` gains a `ghsa` row (core
  eshu-hq/eshu#9959, Phase 4 item 4.2 of eshu-hq/eshu#9209): license
  `CC-BY-4.0`, with an attribution line that credits the GitHub Advisory
  Database, links `https://github.com/advisories` (the link GitHub's terms say
  fulfils the attribution term), names the license and its URL, and says Eshu
  normalizes the records. A consumer that replays the golden through its
  source table must add the `ghsa` row to pass, so a consumer pinned to rc.15
  keeps the old bytes and the old expectation.
