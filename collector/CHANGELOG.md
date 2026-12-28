# Changelog

This file preserves the release history of the original in-tree
`github.com/eshu-hq/eshu/sdk/go/collector` module in Eshu. The `[0.1.0]` and `[0.2.0]` entries and
tags below belong to that original path and repository. The new
`github.com/eshu-hq/eshu-sdk/collector` path starts an independent version
line. Candidate entries describe source changes; tag publication and
production consumer support are separate states. Check Git tags and
the Go proxy for current availability. See the
[compatibility policy](../docs/compatibility.md).

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this module follows the versioning rule in
[Contract System v1 §5](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/internal/design/contract-system-v1.md#5-versioning-and-compatibility-policy):
a breaking change to the `collector-sdk/v1alpha1` wire protocol or the public
Go API is a major bump, an additive backward-compatible change is a minor
bump, and a docs-only or internal change is a patch for stable releases.
The stable `collector/v0.2.0` tag is published; earlier `v0.2.0-rc.*` and
`v0.1.0-rc.*` tags remain immutable on the repository and Go proxy. See
[SDK Compatibility](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/public/extend/sdk-compatibility.md) for how
this module version lines up with core Eshu releases and the wire protocol.

Tags for the new module use the Go subdirectory-module format after separate release approval:
`collector/vX.Y.Z`.

## [Unreleased]

## [0.4.1] - 2026-12-27

### Fixed

- Admit root `imports_map` on version-1 `repository` facts when strictly shaped
  as `map[string][]string` (or `null`), preventing false-positive
  `ErrSensitivePayloadKey` rejections when indexed source-code symbol names
  contain substrings such as `secret`, `password`, or `token` (for example
  `read_secret`). Non-string path values, nested objects, other fact kinds,
  other schema majors, nested paths, and context-free `ValidateShareSafeKeys`
  still fail closed.
- Add `dockerfile_dropped_credentials` to `redactionCountBoundKeys` (admitting
  only non-negative whole numeric counts or untyped `nil`) so Dockerfile parse
  drop counters do not trip the generic sensitive-key heuristic while raw
  strings remain rejected fail-closed.

## [0.4.0] - Prepared (unpublished)

### Added

- `ProtocolVersionV1Alpha4` (`collector-sdk/v1alpha4`): additive NDJSON
  streaming wire protocol admitted on `collector/stream` (and
  `Request.Validate` / `Validator.NewStreamValidator`); `collector/command`,
  `collector/entrypoints`, `collector/conformance`, and published
  `v1alpha1`–`v1alpha3` schemas remain scoped to single-shot/paged
  `v1alpha1`–`v1alpha3`, and continuation cursors remain `v1alpha3`-only.
- `Validator.NewStreamValidator` (`StreamValidator`): incremental per-fact and
  per-status validation seam (`ValidateFact`, `ValidateStatus`, `Finalize`)
  reusing `Validator`'s contract, `source_ref`, redaction, duplicate-key, and
  state-status rules without buffering fact payloads in memory.
- `stream`: NDJSON framing (`FrameType`, `Frame`, `Terminal` with bounded
  share-safe `Metadata`), thread-safe `Emitter`, satellite `Run`, and bounded
  incremental host `Read` enforcing monotonic 1-based sequences, claim binding
  (`ExpectedClaim` / `ErrClaimMismatch`), state-status rules, exact counts,
  and a single closing terminal frame (imports stdlib + root `collector`).

## [0.3.0] - Prepared (unpublished)

### Added

- Export typed validation error `*ValidationError` (`Field`, `Err`, `Message`)
  and 10 sentinel errors (`ErrUnsupportedProtocol`, `ErrInvalidClaim`,
  `ErrInvalidFact`, `ErrInvalidPayload`, `ErrSensitivePayloadKey`,
  `ErrInvalidSourceRef`, `ErrInvalidStatus`, `ErrInvalidPage`,
  `ErrPageBoundExceeded`, `ErrInvalidRequest`) across `ValidateResult`,
  `Request.Validate`, `PageBoundForStdout`, and `SplitFacts` while preserving
  existing error strings and credential-redaction invariants
  (eshu-hq/eshu-sdk#156).
- `redact`: shared redaction helpers aliasing `marker.Key`, `marker.Value`, and
  `marker.Prefix`, plus `Scalar`, shape-based `IsRedactedValue`, `Fingerprint`,
  and `FingerprintJoined` (imports stdlib + `collector/marker` only).
- `paging`: shared `collector-sdk/v1alpha3` pagination primitives
  (`CanonicalFactOrder`, payload-inclusive `PageDigest`, strict versioned
  `Cursor` codec, `SplitFactsWithLimit`, `SplitFactsWithBounds`, and
  `PaginateResult` with digest/ceiling verification and standalone-valid
  statuses; imports stdlib + root `collector` only).

## [0.2.0] - 2026-12-24

Published stable (non-RC) tag `collector/v0.2.0` at commit `2ed3d06` (PR #153).
Tag publication does not by itself claim consumer qualification or deployed
acceptance (see [compatibility](../docs/compatibility.md)).

It is the stable cut of the `0.2.0-rc.*` line: everything in `0.2.0-rc.1` through `0.2.0-rc.5` below, plus the
shared bootstrap helpers collectors hand-copied (eshu-hq/eshu-sdk#144):

### Added

- `health`: generic `Monitor[R]` with `ObserveRetryAttempt` (the corrected name for the
  `ObserveRetryNevertheless` method copied into four collectors) and the saturating `ObserveRetry`.
- `seed`: the shared `collector seed` subcommand (`ParseArgs`, `ManifestFor`, `StampImageRef`, `Install`, `Run`).
- `stdio`: `DecodeRequest`, `RequireProtocol`, nested config accessors, `OptionalLimits`, `FirstLine`,
  `TerminalCause`.
- `urlredact`: shared URL credential redaction hoisted from eshu-cli (`Query`, `Authority`, `CarriesUserinfo`,
  `ParseErrorReason`).
- `transport`: opt-in `JSONRequest.MaxResponseBytes` with terminal `ErrResponseTooLarge`, `MaxRetryAfter`
  clamp, `NoRedirectHTTPClient`, and `StatusPolicy.TerminalRedirects`.

### Changed

- `transport.ParseBaseURL` accepts only `http` and `https`, and a parse failure now wraps the new
  `ErrInvalidBaseURL` instead of the `*url.Error`, which quoted the whole input (a base URL may carry a credential).
- `transport.ParseRetryAfter` never returns more than 24 hours.

The `0.2.0 in-tree` and `0.1.0 in-tree` entries further down belong to the original in-tree module; their
headings carry that label so the release verifier's `## [0.2.0]` match can only mean this module.

## [0.2.0-rc.5] - 2026-12-20

### Changed

- Raise the minimum Go toolchain directive in `go.mod` from `1.26.11` to
  `1.26.12` to pick up standard library `net/http` fixes (`GO-2026-7049`).

### Fixed

- Payload validation admits the six optional collection-coverage root keys
  (`source_freshness`, `collection_coverage_state`, `collection_truncated`,
  `collection_pages_fetched`, `collection_state_filter`,
  `collection_incomplete_reasons`) in the closed `secretScanningRootKeys`
  allowlist for `security_alert.secret_scanning_alert` schema `1.x` in
  lockstep with `factschema/v0.1.0-rc.28` (eshu-hq/eshu-sdk#136,
  Refs eshu-hq/eshu#12785). All six remain flat scalar or string-list
  metadata values; nested objects, undeclared keys, and raw-secret canaries
  still fail closed.
- Payload validation admits the redaction-safe GCP metadata-only keys
  `resource_is_secret` as plain Go `bool` (or untyped `nil`) on
  `gcp_iam_permission_policy` v1 payloads, and `secret_mount_count` and
  `dns_authorization_count` as non-negative whole numeric counts (or untyped
  `nil`) in `gcp_cloud_resource.attributes` payloads (eshu-hq/eshu#12265):
  these fields record only whether a target resource is a Secret Manager secret
  or how many secret mounts / DNS authorizations exist, and never carry secret
  values or credentials. Any string, wrong type, negative number, fractional
  number, or non-finite float under those keys is still rejected fail-closed.
- Payload validation closes the root of `security_alert.secret_scanning_alert`
  payloads on the schema `1.x` line, prereleases included
  (eshu-hq/eshu-sdk#110). Only the declared fields of factschema
  `securityalert/v1.SecretScanningAlert` are admitted; any other root key
  (such as `excerpt`, `context`, `body`,
  `push_protection_bypass_request_comment`, or the redaction-allowlisted
  `token_count` and `token_policy_join_keys`) fails closed before the
  context-free redaction allowlist runs. Declared values must be a scalar,
  null, or an array of strings; nested objects fail closed. A drift test pins
  the allowlist to the factschema JSON Schema properties. This is
  admission-first: a host must deploy a `collector` pin at or after the #110
  merge commit before any collector emits this kind, and a new field must
  land in this allowlist and the factschema decoder before it is emitted.
- `secret_type` and `secret_type_display_name` are admitted at the root of
  that kind at schema release versions `1.x.y` as string or null only. Both
  name the detector, never the leaked value. The same kind rejects
  raw-value-shaped keys (`snippet`, `match`, `value`, `raw`, `plaintext`,
  `resolution_comment`) at any depth and any schema version, and the existing
  sensitive-key heuristic still rejects `secret`, `secret_value`,
  `raw_secret`, and `token`. Errors name the key path, never the value.
- Conformance payload schema validation no longer echoes a rejected value: an
  out-of-enum value and a malformed `date-time` string are reported by field
  name only, so a credential forwarded into a closed field never reaches host
  logs or findings.
- Payload validation admits the metadata-only Secret reference fields of
  `kubernetes_live.*` payloads at schema major `1` (eshu-hq/eshu#12233,
  eshu-hq/eshu-sdk#108): `secret_refs` on `pod_template`, `tls_secret_names`
  on `ingress` and `gateway_route`, `secret_type` on `secret_metadata`, and
  `target_secret_name` plus `remote_refs[].secret_key` on `external_secret`.
  Each is scoped to its exact fact kind, root key path, and value shape
  (string, string array, or null); these names stay out of
  `redactionSafePayloadKeys`, so `ValidateShareSafeKeys` and
  `IsSensitiveKeyName` still reject them. Other kinds, other schema majors,
  other paths, wrong value types, and other sensitive-looking keys inside
  `remote_refs[]` still fail closed.
- Payload validation admits the redaction-safe `http_tokens` and
  `imds_http_tokens` AWS IMDSv2 configuration enum keys as exact plain Go
  string `"required"` or `"optional"` (or untyped nil) on Terraform state
  `aws_launch_template` (`metadata_options.http_tokens`) and AWS
  `aws_ec2_launch_template` (`attributes.imds_http_tokens`) payloads
  (eshu-hq/eshu#12317): these fields record only the IMDSv2 token-requirement
  mode and never carry a credential. Any other string or Go type under either
  key is still rejected.
- Payload validation admits the redaction-safe `bearer_token_authentication_enabled`
  flag as a plain Go bool (or untyped nil) on `aws_cloudwatch_log_group`
  payloads (eshu-hq/eshu-sdk#71): the flag records only whether bearer-token
  authentication is enabled and never carries a credential. Any other Go type
  under that key is still rejected.

## [0.2.0-rc.4] - Prepared (unpublished)

This candidate source is not tagged. Publishing it needs a separate release
ruling against the merged commit, and no proxy verification is claimed for it.
It adds one optional claim field on the `v0.2.0` prerelease line core Eshu
pins (the counter moves from rc.3 to rc.4; eshu-hq/eshu-sdk#83, for core
eshu-hq/eshu#9876). No required field, existing field, or wire format
changes; the four claim schemas only gain the optional `scope_cve_ids`
property, omitted from the wire when empty. File digests (SHA-256) at this
source:
`schema/collector-sdk-v1alpha3.schema.json`
`5f322699e039301a964eec7569c6d242413a262ba6be33df81d7b86a74ff7015`,
`schema/collector-sdk-v1alpha1.schema.json`
`22994f93d176650607383700c0538bc72ad4779bb5ffd83bd3fbfd0dafecaf62`,
`schema/collector-request-v1alpha3.schema.json`
`65fb69c91c89429883f1e3999b33dfd82ad9995235add30b1975deb889359f55`,
`schema/collector-request-v1alpha1.schema.json`
`a9002e2daa9043b4906df7d0b62e3c48095173d8c8fc240f51700c277ab31874`.
The release workflow's `expect_file` pair is
`collector/schema/collector-sdk-v1alpha3.schema.json` with the first digest.

### Added

- `Claim.ScopeCVEIDs` carries the per-scope CVE id list (`scope_cve_ids`;
  at most `MaxScopeCVEIDs` entries) for scope ids that name a shard rather
  than its contents (findings-derived FIRST EPSS scopes,
  eshu-hq/eshu#9876). Empty on every other scope id and omitted from the
  wire then, so old satellites read byte-identical claims. The wire change
  is additive: no required field, existing field, or v1alpha1/v1alpha2 wire
  format changes. `validateClaim` rejects more than `MaxScopeCVEIDs` entries
  and any blank entry; shape and join validation against the FIRST client
  boundary lives satellite-side.

## [0.2.0-rc.3] - 2026-11-01

Tagged `collector/v0.2.0-rc.3` at `1d52cadeb598d48d3c51b2198938b552800f041a`
(the merge of eshu-hq/eshu-sdk#68) by release run 41327854308. The proxy
reports that commit as the origin, and the `collector-sdk-v1alpha3` schema
digest below matched at release. At release time core Eshu pinned `collector/v0.2.0-rc.2`;
its bump to this tag is tracked in eshu-hq/eshu#9385.
It continues the `v0.2.0` prerelease line because core Eshu pins
`collector/v0.2.0-rc.2`; a `v0.1.0-rc.N` tag would sort below that pin. The
`Claim.ScopeQueries` entry first shipped in `collector/v0.2.0-rc.2`, whose tag
points at `a663423`, a commit that was never merged to `main`; this source
carries that change as a cherry-pick. The Fixed and Changed entries first
shipped in `collector/v0.1.0-rc.5` and `collector/v0.2.0-rc.2`. The new item is
the additive `collector-sdk/v1alpha3` pagination contract, so the module bump
is a prerelease step within the 0.2 line (rc.2 to rc.3). No required field,
existing field, or v1alpha1/v1alpha2 wire format changes. Schema file digests
(SHA-256) at this source:
`schema/collector-sdk-v1alpha3.schema.json` `c8a6a10926bfc3cf99c1c0f7d6c857cfd3e1637feed364154c06ebc8059124a0`,
`schema/collector-request-v1alpha3.schema.json` `68dc5c58beb1da8f80782301838c29a80d0f58def5928e2b18e5f4768e454490`,
and `schema/collector-sdk-v1alpha1.schema.json`, unchanged since `v0.2.0-rc.2`,
`c665efe4b9021fe25791822a5990c19460ac8189f8707733513d579c8d5bb2b1`. The release
workflow's `expect_file` pair is
`collector/schema/collector-sdk-v1alpha3.schema.json` with the first digest.

### Breaking (Go API)

- `Claim` is no longer comparable, because `Claim.ScopeQueries` is a slice.
  `a.Claim != b.Claim` and `a.Claim == b.Claim` stop compiling. This first
  shipped in `collector/v0.2.0-rc.2` and cannot change there; this candidate
  adds no further break. Migrate by comparing field by field and using
  `slices.Equal` on `ScopeQueries`, or use `reflect.DeepEqual`. The
  `collector-sdk/v1alpha1` schema artifacts were also changed in place under
  the same `$id` in that release.

### Added

- `Claim.ScopeQueries` carries the per-scope query list (`ScopeQuery`
  with `ecosystem`, `package_name`, `version`; at most `MaxScopeQueries`
  entries) for scope ids that name a shard rather than its contents
  (pinned virtual-slot scopes, eshu-hq/eshu#9432). Empty on every legacy
  scope id and omitted from the wire then, so old satellites read
  byte-identical claims. The wire change is additive: the
  `collector-sdk/v1alpha1` required sets are unchanged.
  `validateClaim` now rejects more than `MaxScopeQueries` entries and any entry
  whose `package_name` or `version` is empty or only whitespace. The schemas
  already require non-empty `package_name` and `version` but carry no cap on
  the entry count, so the cap is a Go-side check the host also applies. The Go change is not fully additive:
  the slice field makes `Claim` incomparable, so `a.Claim != b.Claim`
  no longer compiles. Compare with `reflect.DeepEqual` or field by field.
  Several satellite test suites use `==` on `Claim` and need that edit
  when they move to `v0.2.0-rc.2` or later.
- `ProtocolVersionV1Alpha3` (`collector-sdk/v1alpha3`): third collector
  extension wire contract with versioned multi-call pagination
  (eshu-hq/eshu#9385), ported from the Eshu host's in-tree mirror
  (eshu-hq/eshu#9395, eshu-hq/eshu#9635). Hosts admit it only when explicitly
  configured; the v1alpha1 default is unchanged. `Result.Page`
  (`ResultPage`) carries the resume `cursor` (required while `more` is true,
  empty on the final page), the zero-based `page_index`, and the optional
  declared `total_facts`; only `complete` and `partial` results may request
  continuation. `Request.Continuation` (`PageContinuation`) carries the
  cursor back on resumed calls and is admitted only on v1alpha3 with a
  non-blank cursor. `PageBoundForStdout`, `FactWireBytes`, and `SplitFacts`
  size every page against the host stdout limit minus 64 KiB of envelope
  headroom; a single fact above the bound fails closed naming its kind and
  stable key, never dropped. `command.Run`, `entrypoints` manifests, and the
  conformance manifest admit the new protocol when listed. New artifacts:
  `schema/collector-sdk-v1alpha3.schema.json` (`JSONSchemaV1Alpha3`) and
  `schema/collector-request-v1alpha3.schema.json`
  (`RequestJSONSchemaV1Alpha3`). Compatibility: this change leaves the v1alpha1 result and
  request schema artifacts byte-identical to `v0.2.0-rc.2`, pageless results and
  first-call requests serialize unchanged, and a strict decoder of the
  older shapes rejects a page or continuation member, so older hosts and
  collectors fail closed instead of dropping the continuation. Adding the
  exported `Result.Page` and `Request.Continuation` fields can break external
  unkeyed `Result` or `Request` literals; keyed literals stay source
  compatible.

### Fixed

- Payload validation admits the redaction-safe Vault auth-role metadata keys
  `token_ttl_seconds` (integer TTL duration), `token_policy_count` (integer
  policy count), and `token_policy_name_fingerprints` (HMAC redaction
  markers, never raw names) on `vault_auth_role` facts
  (eshu-hq/eshu#8869): the substring heuristic rejected the first key and
  the fail-closed walk would reject the other two, ending collection with
  `invalid_result` and zero emitted facts.

### Changed

- Go directive `1.26.5` → `1.26.10` (toolchain floor only; clears the 11
  standard-library advisories govulncheck reports as reachable from this
  module at the old floor — `GO-2026-6809`, `GO-2026-6617`, `GO-2026-6613`,
  `GO-2026-6612`, `GO-2026-6611`, `GO-2026-6610`, `GO-2026-6608`,
  `GO-2026-6607`, `GO-2026-6605`, `GO-2026-6604`, `GO-2026-6603` —
  with no language or library break for consumers).

## [0.1.0-rc.4] - 2026-10-27

This tag is published and proxy-verified; it does not qualify a core consumer
or deployed pair. It carries the RC3 source below plus the `env_from_secret`
allowlist fix.

### Fixed

- Payload validation admits the redaction-safe `env_from_secret` boolean on
  `kubernetes_live.pod_template` containers (issue #26, PR #28): the flag
  records only whether a container references secret-backed env and never
  carries a value. Non-boolean values under that key are still rejected, and
  the pod template valid fixture now carries the key.

## [0.1.0-rc.3] - 2026-10-25

This tag is published and proxy-verified; it does not qualify a core consumer
or deployed pair. This candidate source includes the strict native JSON
duplicate-member guard and the Azure tag and Kubernetes posture validation
corrections below. The guard does not freeze the caller's payload; custom
serialization must remain stable through subsequent use.

### Fixed

- Native fact payloads with custom JSON serialization reject duplicate decoded
  member names at every object depth before later values can overwrite earlier
  raw values. Validation does not mutate or freeze the caller's result; callers
  must keep serialization stable through subsequent use.
- Fact validation admits Kubernetes posture fields only at schema `1.0.0`
  roots: `k8s_service_account` and `k8s_service_account_token_posture` allow
  `secret_ref_count` and `image_pull_secret_ref_count` as JSON numbers or null,
  and `automount_token` as `"true"`, `"false"`, `"unknown"`, or null.
  `k8s_workload_identity_use` allows `projected_service_account_token` only as
  a boolean. Generic sensitive-key checks remain strict; payload schemas
  separately own integer validity.
- Fact validation admits original tag names only in the root fingerprint map
  of `azure_tag_observation` schema `1.0.0`, and requires every value to be a
  complete HMAC-SHA256 redaction marker. Native and JSON-decoded payloads
  reject credential-shaped keys everywhere else.

## [0.1.0-rc.2] - 2026-10-24

Preferred collector candidate on the initial `v0.1.0` line. This source includes
the neutral `marker` API already present in the published
`collector/v0.2.0-rc.1` candidate.

The tag is published. Verify its public-proxy origin before use; publication
alone does not qualify a consumer/core pair.

## [0.2.0-rc.1] - 2026-10-24

Published historical candidate. The owner subsequently chose the `v0.1.0`
prerelease line for the preferred next candidate; this immutable tag remains
published but is not the preferred pin or a qualified consumer/core pair.

### Added

- `marker` provides deployment-keyed legacy-compatible HMAC-SHA256 markers
  for sensitive string and byte values, with normalized classification labels.

## [0.1.0-rc.1] - 2026-10-23

Candidate source prepared for separate review, merge, CI, and tag approval.
This entry belongs to the new module path, not the historical `v0.2.0` line.

### Added

- Public `Request`, structural validation, and its JSON Schema promote the
  existing host request shape without adding wire fields.
- Optional `TrustedDeletion` is an explicit collector attestation; core still
  decides whether deletion is admitted. It is part of this candidate source.
- `command.Run` provides explicit protocol and byte budgets, exact JSON-number
  configuration, deadline propagation, staged output and safe failure stages.
- The neutral `entrypoints` generator and `collector-entrypoints-gen` CLI create
  stdio commands around provider-owned handlers, with strict manifests and
  contained write/check behavior. Legacy hosted core templates remain separate.
- Current transport and conformance tooling are included. Optional trusted
  `conformance.Request.CoreFacts` binds a caller-evaluated authorization
  snapshot to manifest identity, reserved kinds, exact collector/schema tuples,
  reducer phases, and payload schemas. Nil context keeps source-only behavior
  and report bytes; JSON/YAML request decoding and the wire protocol are
  unchanged. Adding this exported struct field can break external unkeyed
  `Request` literals; keyed literals remain source compatible. The caller
  supplies authoritative grants, expiry/revocation, scope, version, phase,
  and schema evidence. This API does not itself qualify a collector.
- `ProtocolVersionV1Alpha2` (`collector-sdk/v1alpha2`): second collector
  extension wire contract, admitted only when explicitly configured;
  v1alpha1 default unchanged.

## [0.2.0 in-tree] - 2026-09-16

Historical additive post-`v0.1.0` changes in the original module only. Verified against upstream tag
`sdk/go/collector/v0.1.0`: no `collector-sdk/v1alpha1` wire-protocol change
and no removed or renamed exported Go identifier, so this stays a minor bump
per the rule above. See
[SDK Compatibility](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/public/extend/sdk-compatibility.md) for the
version row for this release.

### Added

- `payloadSchemaRef` on conformance manifest fact families, letting a
  namespaced component fact declare the fixture-pack payload schema shape the
  host and CI should validate before publication or activation.
- `IsSensitiveKeyName` and `ValidateShareSafeKeys` — thin, behavior-preserving
  exports over the fail-closed sensitive-key-name predicate and recursive walk
  `validatePayloadKeys` already applies to `Fact.Payload`
  (`collector/validation.go`). They let a caller outside a collector
  (for example `go/internal/reportbundle`'s wrong-answer report bundle) reuse
  the exact same redaction/validation rule instead of duplicating or drifting
  from it.
- Payload-enum conformance coverage (`conformance/payload_enum_test.go`) plus
  conformance benches and a credential canary test, locking the
  fail-closed redaction and validation behavior external collectors rely on.
- Regression test locking the unsupported-protocol rejection:
  `ValidateResult` fails a result carrying an unknown, blank, or
  whitespace-only `protocol_version` with the error
  `protocol_version %q is unsupported`, naming the offending value (#6708).

### Changed

- Core Eshu now generates the host-side adapter from `collector.Fact` into the
  durable fact envelope. This does not change the `collector-sdk/v1alpha1` wire
  protocol or the public Go API.
- `ValidateResult` now refuses a `source_ref.uri` whose credential hides in an
  opaque URL body. `url.Parse` only surfaces userinfo after `//`, so
  `svc:SECRET@host/x` — the shape an operator produces by omitting `https://`
  — parsed with `User == nil` and passed "must not contain credentials".
  The validator re-parses the authority spelling when the opaque body has an
  `@` ahead of its first `/` and lets net/url decide; purls and other
  slash-first opaque bodies stay accepted. Validation errors for unparseable
  URIs no longer repeat the URI value, which can carry the credential into
  collector logs — and that promise now covers the error net/url NESTS inside
  its envelope too, where `invalid port ":secret" after host` quoted the exact
  bytes an operator leaves in port position (`svc:user@host:SECRET/x`). The
  nested reason is classified into fixed text instead of wrapped verbatim,
  failing closed to a generic reason for message shapes the classifier does
  not know. No wire-protocol or Go API change.
- Go directive `1.26.0` → `1.26.5` (toolchain floor only; no language or
  library break for consumers).

## [0.1.0 in-tree] - 2026-07-06

First tagged release of the original in-tree module (`sdk/go/collector/v0.1.0` at `92061fe39`, fetchable via
the Go module proxy). Content below is the module tree at that tag.

### Added

- `Claim`, `Scope`, and `Generation` types describing a core-owned work item
  handed to an out-of-tree collector.
- `Fact`, `SourceRef`, and `Redaction` types for source evidence records.
- `Status` and `Result` types for `complete`, `unchanged`, `partial`,
  `retryable`, and `terminal` collector outcomes.
- `Contract`, `FactDeclaration`, `Validator`, and `ValidationReport` for
  fail-closed host-side validation via `NewValidator(contract).ValidateResult`.
- `collector-sdk/v1alpha1` wire protocol, published as
  `schema/collector-sdk-v1alpha1.schema.json`.
- `conformance` subpackage (`collector/conformance`) — the public,
  importable conformance harness (`conformance.Run`) an out-of-tree collector
  runs in its own CI, including payload-shape validation against
  `factschema` schemas via `conformance.Request.PayloadSchemas`.
- `schema/cassette-format.v1.schema.json` — a generated mirror of the host's
  replay cassette envelope contract, so credential-free replay fixtures can be
  validated offline against the same schema the host enforces.

## Convention for future entries

Add a new `## [Unreleased]` entry at the top of this file for every
merge-worthy user-facing change to this module, grouped under `### Added`,
`### Changed`, `### Deprecated`, `### Removed`, `### Fixed`, or `### Security`
as needed (omit empty groups). When a maintainer cuts a release:

1. Rename the top `[Unreleased]` section to `[X.Y.Z] - YYYY-MM-DD` using the
   version chosen per the breaking/additive/patch rule above.
2. Add a fresh empty `## [Unreleased]` section above it.
3. Follow the [release and cutover checklist](../docs/release.md) before
   tagging a new module release with `collector/vX.Y.Z`.

A wire-protocol-breaking change additionally needs a new protocol version
(for example `collector-sdk/v1`) per Contract System v1 §5; do not reuse
`v1alpha1` for an incompatible wire shape.
