# Changelog

This file preserves the release history of the original in-tree
`github.com/eshu-hq/eshu/sdk/go/factschema` module in Eshu. The `[0.1.0]`
and `[0.2.0]` entries and tags below belong to that original path and
repository. The new `github.com/eshu-hq/eshu-sdk/factschema` path starts an
independent version line. Candidate entries describe source changes; tag
publication and production consumer support are separate states. Check Git tags and
the Go proxy for current availability. See the
[compatibility policy](../docs/compatibility.md).

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Per-fact-kind payload schemas follow the breaking-change policy in
[Contract System v1 §5](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/internal/design/contract-system-v1.md#5-versioning-and-compatibility-policy):
removing or renaming a field, narrowing a field's type, or changing a stable
key's derivation is a major bump with a decode shim in the same change; an
additive optional field is a minor bump; docs-only is a patch. The **module**
version tracks the highest bump any fact kind needed in that release. See
[SDK Compatibility](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/public/extend/sdk-compatibility.md) for how
this module version lines up with core Eshu releases and fixture-pack pins.

Tags for the new module use the Go subdirectory-module format after separate release approval:
`factschema/vX.Y.Z`. The fixture pack
(`factschema/fixturepack`) ships inside this module and has no separate
version — pinning this module pins the fixture pack too.

## [Unreleased]

## [0.1.0-rc.21] - 2026-12-09

### Added

- `observability/v1` and `incident/v1` add additive-optional plaintext
  structural fields on observed/source/record structs and seven new typed v1
  kinds (`observability.contact_point`, `observability.active_alert`,
  `observability.service_graph_edge`, `incident.alert`, and
  `incident_routing.observed_pagerduty_{escalation_policy,schedule,service_dependency}`),
  preserving legacy fingerprint compatibility and redaction by schema
  construction (eshu-hq/eshu-sdk#109).
- `securityfinding/v1` adds the provider-neutral `cloud_security_finding`
  v1 fact contract (eshu-hq/eshu-sdk#118, eshu-hq/eshu#12404):
  `CloudSecurityFinding`, `ActionSummary`, `ActorSummary`, and
  `AffectedResource`, `FactKindCloudSecurityFinding`,
  `DecodeCloudSecurityFinding` / `EncodeCloudSecurityFinding`, canonical and
  `fixturepack` schemas, and valid/invalid fixtures. `DecodeCloudSecurityFinding`
  strictly validates required non-empty strings, closed enums (`severity_label`,
  `record_state`, optional `category`, optional `workflow_status`), bounded
  `severity_score` (0..100), non-negative `event_count`, and RFC3339
  `first_seen_at`/`last_seen_at` timestamps while keeping the top-level JSON
  Schema open and nested action/actor summaries sanitized.

## [0.1.0-rc.20] - 2026-11-15 (unpublished)

This candidate source is not tagged. Publishing it needs the `release`
workflow dispatch against the merged commit, and no proxy verification is
claimed for it.

### Added

- `kuberneteslive/v1` gains thirteen typed fact kinds (eshu-hq/eshu-sdk#108,
  Wave 0 of eshu-hq/eshu#12233): `kubernetes_live.service`, `.ingress`,
  `.node`, `.persistent_volume_claim`, `.persistent_volume`,
  `.config_map_metadata`, `.secret_metadata`, `.network_policy`, `.hpa`,
  `.pdb`, `.external_secret`, `.gateway_route`, and `.gitops_application`,
  with `DecodeKubernetesLive*` / `EncodeKubernetesLive*` seams, canonical and
  `fixturepack` schemas, and valid/invalid fixtures. Each requires only
  `object_id`; `secret_metadata` also requires `observation_source`, a closed
  `inferred_ref` / `live_metadata` schema enum. The family stays
  metadata-only: no Secret or ConfigMap data values, certificates, condition
  messages, or unbounded annotation maps.
- `kubernetes_live.pod_template` (`PodTemplate`, `PodTemplateContainer`) gains
  optional `node_name`, `secret_refs`, `configmap_refs`, `pvc_refs`,
  `security_context`, `restart_count`, and `conditions`, plus per-container
  `cpu_request`, `cpu_limit`, `memory_request`, `memory_limit`,
  `security_context`, and `restart_count` (additive minor, no decode shim).
  Payloads without these keys decode unchanged, with the new fields nil.
  The `collector` redaction scanner still rejects keys containing `secret`
  (`secret_refs`, `tls_secret_names`, `target_secret_name`, `secret_type`,
  `secret_key`), so the valid fixtures omit them until a scoped carve-out
  lands in `collector`.
- `sbom.document` (`sbom/v1.Document`) and `attestation.statement`
  (`sbom/v1.Statement`) gain optional `subject_kind` and `subject_id` fields
  for typed host/AMI subject identification (`"ami"`, `"host"`, `"ec2"`,
  `"ec2_instance"`, `"vm_host"`, `"container_image"`; eshu-hq/eshu#12310;
  additive minor, no decode shim). Both fields are omitted when nil so existing
  container-digest payloads stay wire-identical, and both canonical and
  `fixturepack` schemas declare them as nullable strings outside `required`.
- `cloudflare/v1` additive minor factschema family (eshu-hq/eshu#12301, part of
  eshu-hq/eshu#12316): eight typed payload contracts (`cloudflare_zone`,
  `cloudflare_dns_record`, `cloudflare_waf_ruleset`, `cloudflare_edge_rule`,
  `cloudflare_zero_trust_tunnel`, `cloudflare_access_app`,
  `cloudflare_logpush_job`, `cloudflare_collection_warning`), `DecodeCloudflare*`
  / `EncodeCloudflare*` seams, direct `map[string]int32` coercion in the map
  decoder (`anyToInt32Map`), canonical + `fixturepack` JSON Schemas, and 16
  valid/invalid fixture payloads with zero secret, credential, raw-expression,
  or raw-log-body fields. No schema-version or stable-key change for existing
  kinds.
- `aws/v1` gains 17 additive attack-surface `ResourceType*` constants (using
  the existing prefix-free convention: `ResourceTypeAutoScalingGroup` through
  `ResourceTypeRoute53HostedZone`, including `ResourceTypeVPCRouteTable` =
  `aws_vpc_route_table`), canonical `WarningKind*` and `ErrorClass*` constants
  for `aws_warning`, and 10 typed nested-attribute shapes + `Decode*` accessors
  staged contract-first for Epic `eshu-hq/eshu#12317` (ahead of `#12304` live
  collector loaders and `#12305` core reducers; no core reducer reads them yet),
  aligned with live/core AWS scanner keys (`type`/`security_groups` on ELBv2
  load balancers, `subnet_ids` on ASG, `advanced_security_enabled`/
  `node_to_node_encryption_on` on OpenSearch, `logging_enabled` on CloudTrail)
  and sharing `factschema/internal/jsonnum` for exact `json.Number` integer
  decoding. All existing v1 JSON schemas remain unchanged.
- `terraformstate/v1` expands `DriftAllowlistFor` with explicit non-secret leaf
  dot-paths (never whole composite blocks or `tags`) for `aws_autoscaling_group`,
  `aws_launch_template`, `aws_lb`, `aws_lb_target_group`, `aws_lb_listener_rule`,
  `aws_wafv2_web_acl`, `aws_opensearch_domain`, and `data.aws_lb_target_group`,
  omitting secret-bearing fields/sub-blocks (`user_data`, `master_user_options`,
  `authenticate_oidc`, `saml_options`, `jwt_options`; eshu-hq/eshu#12317,
  #12307).
- `vulnerability.affected_product` gains optional version-range fields (`version_start_including`, `version_start_excluding`, `version_end_including`, `version_end_excluding`, eshu-hq/eshu#11098).
- `fixturepack/payloads/source_terms_golden.json` gains a `vulncheck_nvdpp` row
  (eshu-hq/eshu#10720, collector#103): license
  `LicenseRef-VulnCheck-NVDPP-Terms` and a one-line attribution. The attribution
  wording is Eshu's proposal, not legal advice, and no vendor confirmed it. No
  payload schema, stable key, or wire change; the collector source ships off.
  The golden's SHA-256 is now
  `8f1107d2525569d5046f7bb0618d992e003fe3e2ef1e6a505f509fa5100e06ca`.
- `vulnerability.cve` declares six optional fields the vulnerability collector
  already emits, `collector_instance_id`, `source_identifier`, `descriptions`,
  `cwes`, `cvss_metrics`, and `correlation_anchors` (eshu-hq/eshu#10755, part of
  eshu-hq/eshu#9209; additive minor, no decode shim). Nothing is narrowed and no
  field becomes required: `advisory_id` is still the only required key, and the
  wire `schema_version` stays `1.0.0` because every older and current fact still
  decodes unchanged. Declared types follow what the NVD, CVE List, GHSA, OSV,
  and GitLab Gemnasium envelopes write: `collector_instance_id` and
  `source_identifier` are strings, `descriptions` is a list of `{lang, value}`
  objects, `cvss_metrics` is an open object (NVD maps a version key to a list of
  metric objects; the CVE List maps a container and version key to one metric
  object), `correlation_anchors` is a list of strings, and `cwes` is a list
  whose elements are id strings (NVD, GitLab Gemnasium) or `{"cwe_id": ...}`
  objects (CVE List). The `cwes` schema therefore declares element
  `type: ["string", "object"]` rather than open `items: true`, which the
  collector conformance validator cannot compile; `internal/schemagen` applies
  that in a post-step. The reducer still does not attach CWEs; the advisory
  query reads `cwes` at read time. The generated schema only gains optional
  properties, mirrored into the fixture-pack copy in lockstep.
- The fixture pack gains `payloads/nvd_verdict_keys_golden.json` and
  `NVDVerdictKeysGolden()` (eshu-hq/eshu-sdk#93, part of eshu-hq/eshu#9209,
  refs eshu-hq/eshu#10732): the shared vector for the NVD window and baseline
  checkpoint verdict keys a satellite stamps on `vulnerability.source_snapshot`
  and the core extension host reads. Each section lists the payload keys with
  their JSON type, unit and reader, then named cases: a stamped payload, its
  scope id, the commit outcome the core reader reaches (`advanced`, `held`,
  `not_covered` with a closed reason, `refused` with a closed class), and an
  `emitted_by_collector` flag that is false for reader pins the collector never
  emits. eshu-hq/eshu-sdk#97 extends the baseline section with the resume
  position: keys `nvd_baseline_advance_to_cve_id` (conditional) and
  `nvd_baseline_year_generated_unix_us` (always, so core can refuse a seed
  rollback), four-segment scopes, and a `position` block (scope grammar,
  round-trip and rejection cases, byte-order cases). The four older emitted
  baseline cases gain the year stamp; the other 23 are unchanged. No collector
  stamps these keys and core does not read them yet. This adds the vector and
  its shape tests only, and no payload schema, decoder, stable key, or wire
  change. SHA-256 of the file: `fdb456f8bac262f62374514e041663d8a771e3f5993c9a63fc759815c9b670f9`.
  The key set tracks core `f6c9b68d4d5d` (replayed at `6bf9450d7acb`), the
  collector window builder `ffbeade7d383`, and the collector's unmerged
  `drive/158-nvd-baseline-snapshot-keys` at `6965a17` for the baseline keys.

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

## [0.1.0-rc.15] - 2026-11-04

This tag is published. The `release` workflow ([run 41852031597](https://github.com/eshu-hq/eshu-sdk/actions/runs/41852031597))
verified commit `10f6c1772aa1f6f15b3ced4d26f2a7a59ebc4818`, created the tag
`factschema/v0.1.0-rc.15` at it on 2026-11-04, and ran its public-proxy proof,
which succeeded. The public proxy lists the version and reports that commit as
its origin; module zip checksum `h1:lJ99lFqDQtZd5YfCBLRJC2up31A9SDBzVaGr1qvKes4=`.
It carries one additive change, four optional fields on an existing kind plus
one fixture-pack payload, so the module bump is a minor step within the 0.1
line (the release candidate counter moves from rc.14 to rc.15). No required
field, existing field, stable key, schema version, or wire format changes; the
generated schema only gains optional properties. Schema file digest (SHA-256)
at this source: `schema/vulnerability.source_snapshot.v1.schema.json`
`17905bba18014b479b61b3709747130877842a8d3f41ca5336b2c65ad8eeeead`.

### Added

- `vulnerability.source_snapshot` gains four optional fields, `license`,
  `attribution`, `cache_expires_at`, and `cache_mode` (core eshu-hq/eshu#9958,
  Phase 4 item 4.0 of eshu-hq/eshu#9209, additive minor, no decode shim).
  `license` names the terms the source's data was collected under: an SPDX
  identifier such as `CC0-1.0`, a `LicenseRef-` identifier where the source
  publishes terms with no SPDX identifier, or `NOASSERTION` where no stated
  license was found. It describes the source, not each record, and it is a
  disclosure carried with the snapshot, not an access decision; no reader
  enforces it. `attribution` is one plain-text credit line. `cache_expires_at`
  and `cache_mode` were already written by the cache-wrapping layer but absent
  from the typed struct. A snapshot without the keys decodes as before, with nil
  fields, and a value of the wrong JSON type now fails the decode as
  `input_invalid`.
- The fixture pack gains `payloads/source_terms_golden.json` and
  `SourceTermsGolden()`: the per-source `license` and `attribution` that the
  `osv`, `nvd`, `cisa_kev`, and `first_epss` snapshots carry (SHA-256
  `2c60495311714fcac206c7df467657c8d7e0430370a4cd21554374046ee5b335`). Core and
  the extracted collector each replay it against their own snapshot builder.
  The NVD paging golden's expected `source_snapshot` payload gains the same two
  keys, so its digest moves to
  `2c7c83dcfd8905ae7eddb753268fcbb0485e2cbda37839659e9ceacb3233c76a`; a
  consumer pinned to rc.14 keeps the old bytes and the old expectation.

## [0.1.0-rc.14] - 2026-11-04

This tag is published. The `release` workflow ([run 41750345061](https://github.com/eshu-hq/eshu-sdk/actions/runs/41750345061))
verified commit `dd82190ef9192564c410c32892e3b2caf0751d27`, created the tag
`factschema/v0.1.0-rc.14` at it on 2026-11-04, and ran its public-proxy proof.
The first two proof attempts ran before `proxy.golang.org` had indexed the tag
and failed with a 404; a re-run of the proof job after the proxy served the
version succeeded, and the run concluded success. The public proxy lists the
version and reports that commit as its origin.
It carries two additive changes: three optional fields on an existing kind and
one fixture-pack payload, so the module bump is a minor step within the 0.1
line (the release candidate counter moves from rc.13 to rc.14). No required
field, existing field, stable key, schema version, or wire format changes; the
generated schema only gains optional properties. File digests (SHA-256) at this
source:
`schema/vulnerability.cve.v1.schema.json` `5bc338252fd10e126ad4aef9e0de7305fd50c6f2984565c76e2dd3edd8ef8941`,
`fixturepack/payloads/osv_identity_edges_golden.json` `3df283f40ecbe08dcd559bd3e3500c865411d247d8e644383c52fda8b3266010`.

### Added

- `vulnerability.cve` gains three optional raw identity-edge fields, `aliases`,
  `related`, and `upstream` (core eshu-hq/eshu#9954, Phase 3 item 3.1 of
  eshu-hq/eshu#9209, additive minor, no decode shim). Each is a string array
  copied from the OSV record field of the same name; the collector trims each
  value, drops blanks and duplicates, and sorts the list, and writes the edges
  without interpreting them. An absent key, a null, and an empty list read
  alike. `aliases` is a symmetric identity edge: the ids name the same
  advisory, and it is the only edge a reducer may group advisories through.
  `related` is display-only and never groups, keys, or enriches. `upstream` is
  directed: this distro or downstream record names the upstream CVEs it
  repackages, and a reducer may pass CVE enrichment down to this record, never
  up. `upstream` is never an alias or a correlation anchor; folding it into the
  symmetric set over-merged advisory groups in osv.dev (core
  `docs/internal/design/advisory-intelligence-correlation-plan.md` section 4.2).
  A fact without the keys decodes as before, with nil fields, and an unknown
  extra key is still ignored. A value of the wrong JSON type (a string, a
  number, an object, or a non-string element) now fails the decode and
  quarantines the fact as `input_invalid`, where the extra key used to be
  ignored; a conforming collector emits a string array or null. An rc.13 reader
  ignores the keys, so a producer may emit them before every reader reads them.

- Fixture-pack payload `payloads/osv_identity_edges_golden.json` and the
  accessor `OSVIdentityEdgesGolden()` (core eshu-hq/eshu#9954), byte-identical
  to the core copy. Seven synthetic OSV records and the `aliases`, `related`,
  `upstream`, and `status` a conforming OSV collector writes for each:
  `aliases` and `related` are always written, an empty list as JSON `null`;
  `upstream` is written only when it has an id; `status` is `withdrawn` only for
  a record with a non-blank `withdrawn` timestamp. A DSA bundle of CVEs is
  `upstream`, not `aliases`. The pack test derives every expected field from
  the case record and pins the file digest.

## [0.1.0-rc.13] - 2026-11-03

This tag is published. The `release` workflow ([run 41726236370](https://github.com/eshu-hq/eshu-sdk/actions/runs/41726236370))
verified commit `9e57ec4a90c0a76d86b0cb84fc94ea455178a935`, created the tag
`factschema/v0.1.0-rc.13` at it on 2026-11-03, and ran its public-proxy proof;
the run concluded success. The public proxy lists the version and reports that
commit as its origin.
It carries three additive changes, each an optional field on an existing kind,
so the module bump is a minor step within the 0.1 line (the release candidate
counter moves from rc.12 to rc.13). No required field, existing field, stable
key, or wire format changes; the generated schemas only gain optional
properties. Schema file digests (SHA-256) at this source:
`schema/vulnerability.affected_package.v1.schema.json` `fbe6f43e156e6db8e40e7fdc960584f3023136d2c90e1061244fc62a95da99b6`,
`schema/vulnerability.os_package.v1.schema.json` `0d0dd4eae5d6a24b09ac795be698a31d1455faad601bd47d22afea9348bdf8de`,
`schema/reducer_supply_chain_impact_finding.v1.schema.json` `bd3af73b4ee64eea5feca757caef14c753ad182c633d398ed91e88eb3ecfdfcb`.

### Added

- `vulnerability.affected_package` gains an optional `releases` field on each
  `AffectedRange` (core eshu-hq/eshu#9806, additive minor, no decode shim). It
  names the operating-system release lines a range applies to, so a reducer can
  match an installed OS package against the range for its own release instead of
  every release at once. Each element is `<vendor>:<line>` in lowercase, for
  example `debian:12`, `alpine:3.18`, `ubuntu:22.04`; the list is sorted and has
  no duplicates. The line comes from the source ecosystem string by one closed
  rule: Debian uses the major version, Alpine and Ubuntu use major.minor, a
  leading `Pro` segment, a trailing `LTS` segment, and a leading `v` are
  dropped, and a non-numeric ecosystem suffix gives no tag. The field is omitted
  when the producer did not tag the range (an empty list means the same), and a
  reader treats an omitted value as
  "release unknown", never "every release". A fact is tagged on every ECOSYSTEM
  range or on none. A fact without the key decodes as before, with a nil
  `Releases`, and an unknown extra key on a range is still tolerated. A value of
  the wrong JSON type (a string for `releases`, a non-string element) now fails
  the decode and quarantines the fact as `input_invalid`, where the extra key
  used to be ignored; a conforming producer always emits a string array. An rc.12
  reader ignores the key because the range item keeps `additionalProperties:
  true`, so a producer may emit `releases` before every reader reads it.

- `vulnerability.os_package` gains an optional `source_package` field (core
  eshu-hq/eshu#9859, additive minor, no decode shim). It names the source
  package the installed binary was built from (`openssl` for the dpkg row
  `libssl3`), verbatim from the installed database's Source field. Only
  dpkg-family rows carry one today; a fact without the key decodes as before,
  with a nil `SourcePackage`, and `name` stays the installed binary key, never
  rewritten. A value of the wrong JSON type now fails the decode and quarantines
  the fact as `input_invalid`, where the extra key used to be ignored. There is
  deliberately no `source_version` field: impact is decided by
  vendor-advisory-source matching only, never by version comparison. An rc.12
  reader ignores the key, so a producer may emit `source_package` before every
  reader reads it.

- `reducer_supply_chain_impact_finding` gains three optional evidence fields
  (core eshu-hq/eshu#9859, additive minor, no decode shim):
  `os_package_match_derivation`, `installed_package_name`, and
  `source_package`. They record which installed-row key an OS advisory finding
  joined through: `os_package_match_derivation` is `binary_package` or
  `source_package`, `installed_package_name` is the binary name joined on, and
  `source_package` is the source name joined through (set only on a
  source-joined row). A finding written before them decodes with nil fields, and
  nil fields stay off the wire. A value of the wrong JSON type now fails the
  decode and quarantines the fact as `input_invalid`.

## Older entries

Entries from `0.1.0-rc.12` back to `0.1.0` are in [CHANGELOG-archive.md](CHANGELOG-archive.md).
