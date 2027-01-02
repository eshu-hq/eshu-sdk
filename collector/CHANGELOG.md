# Changelog

This file preserves the release history of the original in-tree
`github.com/eshu-hq/eshu/sdk/go/collector` module in Eshu. The `[0.1.0 in-tree]` and
`[0.2.0 in-tree]` entries and tags (archived in
[CHANGELOG-archive.md](CHANGELOG-archive.md)) belong to that original path and
repository. The new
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

## [0.6.3] - 2027-01-02

### Added

- `collector/transport`: add an opt-in SSRF HTTPS guard (`SSRFPolicy`,
  `NewSSRFPolicy`, `ParseSafeBaseURL`, `NewSafeHTTPClient`, `IsBlockedIP`,
  `ValidateDialAddr`, `SafeDialControl`) that requires HTTPS, an exact DNS
  `AllowedHosts` allowlist, no URL userinfo, no ambient proxy, refused
  redirects, and post-DNS blocking of loopback, RFC1918, link-local, CGNAT,
  multicast, unspecified, and reserved destinations. Runtime rejections wrap
  `ErrSSRFBlocked`; `ClassifyProviderFailure` treats that sentinel as terminal
  and `IsTransientTransportError` reports it as non-transient.
- `collector/transport`: add `JSONRequest.MaxRetryAfter`,
  `ParseRetryAfterWithMax`, and `ParseRetryAfterHeaderWithMax` so a caller can
  lower the Retry-After clamp below the existing 24h `MaxRetryAfter` ceiling.
  Values `<= 0` keep the 24h default.

### Fixed

- `collector/transport`: `ParseRetryAfter` clamps huge delta-seconds values
  that overflow integer parsing instead of wrapping to a short delay.

## [0.6.2] - 2027-01-01

### Added

- `collector`: add `JSONSchemaV1Alpha4` and `RequestJSONSchemaV1Alpha4` with the
  committed `schema/collector-sdk-v1alpha4.schema.json` (one NDJSON stream
  frame: `fact`, `status`, or closing `terminal`, with a 1-based `seq`) and
  `schema/collector-request-v1alpha4.schema.json` artifacts. Byte-pin tests tie
  both files to their generators, and a `collector/stream` test ties the frame
  and terminal members to the Go wire types.

### Changed

- `collector/conformance`: a manifest that declares
  `spec.runtime.sdkProtocol: collector-sdk/v1alpha4` is now admitted, and its
  fixtures are validated against the v1alpha4 contract. A paged fixture on
  v1alpha4 is rejected. The v1alpha1 default and v1alpha2-v1alpha3 behavior are
  unchanged.

### Fixed

- `collector/stream`: a v1alpha4 terminal payload decoded from JSON that omits
  `fact_count` or `status_count`, or sets either to `null`, now fails
  `Terminal.Validate`, `Frame.Validate`, and `Read` with `ErrInvalidTerminal`,
  matching the committed frame schema. An explicit `0` and a Go-constructed
  `Terminal` are unaffected. Terminal decoding is also strict about unknown keys.

## [0.6.1] - 2026-12-31

### Added

- `collector/conformance`: add dependency-free, zero-I/O producer-fixture
  recorder and verifier (`RecordProducerFixture`, `VerifyProducerFixture`,
  `ProducerFixtureOptions`, `ProducerFixtureArtifact`, `ProducerFixturePin`,
  `VerifyProducerFixtureOptions`, `CanonicalObservedAt`, and
  `ProducerFixturePinSchemaVersion`) with deterministic canonicalization,
  fail-closed `Contract`/`Manifest`/`PayloadSchemas` validation, share-safety
  guards (loopback/unspecified URLs, credential-bearing URLs, raw secret
  indicators, optional placeholder-host enforcement), repeated `Collect`
  determinism verification, and committed JSON/SHA-256 pin comparison
  (eshu-hq/eshu-sdk#196).
- `collector`: export `ValidateFactPayload` so already-decoded result callers
  such as producer-fixture conformance reuse the exact fact-aware redaction
  and payload-key rules (including reviewed kind-specific carve-outs)
  enforced by `Validator.ValidateResult` (eshu-hq/eshu-sdk#196).

### Changed

- `collector/redact`: replace internal test fixture key wording in
  `redact_test.go` with plain English (eshu-hq/eshu-sdk#197).

## [0.6.0] - 2026-12-30

### Added

- New `collector/componentgrant` package hoisting the read-only producer-grant evaluation and manifest validation the document-import and media-import collectors each carried internally: `ProducerGrant`, `ReadGrants`, `NormalizeGrantVersion`, caller-supplied `GovernedKind` sets (`DocumentationGovernedKinds()`), `EvaluateEmission` / `EvaluateEmissionReason` with closed deny reasons, and `Manifest.ValidateWithGrants` / `ValidateWithGrantsAt` matching both collectors' `manifest.yaml` tags. Dependency-free semver checks; never imports `factschema`, `otel`, `golang.org/x/mod`, or Eshu core; `collector/go.mod` unchanged. Refs eshu-hq/eshu-sdk#190.
- `scopecursor.LogDecisionContext`: Info-level `log/slog` cursor diagnostic with only the closed `event`, `cursor_decision`, and non-empty `reason` attributes; a nil logger is a silent no-op and a nil context becomes `context.Background()`. Refs eshu-hq/eshu-sdk#190.
- `stdio.DecodeReason`: closed caller-safe classification of `DecodeRequest` failures that follows `%w`/`errors.Join` wrapping without echoing decoded input; the trailing-value error wraps an unexported sentinel with its message unchanged. Refs eshu-hq/eshu-sdk#190.

### Deprecated

- `scopecursor.LogDecision` in favor of `LogDecisionContext`; its stderr JSON output stays byte-identical. Refs eshu-hq/eshu-sdk#190.

## [0.5.0] - 2026-12-29

### Added

- Additive W3C trace propagation `TraceContext` (`traceparent`, `tracestate`,
  JSON `trace_context,omitempty`) on `Request` (gated to `collector-sdk/v1alpha3`
  and `collector-sdk/v1alpha4` so legacy strict decoders never break) and bounded
  `Telemetry` delta snapshot types (`CounterDelta`, `HistogramDelta`, JSON
  `telemetry,omitempty`) on `Result` and `stream.Terminal`, with strict
  fail-closed validation (`ErrInvalidTelemetry`, `MaxTelemetrySeries`,
  `MaxTelemetryLabels`, `MaxTelemetryHistogramBuckets`, finite/non-negative
  checks, sensitive-key and secret-value screening, non-nil histogram bounds,
  and duplicate-series denial) and updated `v1alpha1`/`v1alpha3` JSON Schemas
  (`v1alpha1` request schema unchanged; `trace_context` added to `v1alpha3`
  request schema) (eshu-hq/eshu-sdk#182).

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

The `0.2.0 in-tree` and `0.1.0 in-tree` entries in [CHANGELOG-archive.md](CHANGELOG-archive.md) belong to the original in-tree module; their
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
  `resource_is_secret` (plain `bool` or `nil`) on `gcp_iam_permission_policy`
  v1 payloads, and `secret_mount_count` and `dns_authorization_count`
  (non-negative whole numeric counts or `nil`) in `gcp_cloud_resource.attributes`
  (eshu-hq/eshu#12265); wrong types, negatives, or non-finite floats fail closed.
- Payload validation closes the root of `security_alert.secret_scanning_alert`
  payloads on schema `1.x` (eshu-hq/eshu-sdk#110) to declared
  `securityalert/v1.SecretScanningAlert` fields (scalar, null, or string array);
  undeclared keys, nested objects, and raw-secret canaries fail closed.
- `secret_type` and `secret_type_display_name` are admitted at the root of
  `security_alert.secret_scanning_alert` schema `1.x.y` as string or null only;
  raw-value-shaped keys fail closed at any depth without echoing values.
- Conformance payload schema validation reports out-of-enum and malformed
  `date-time` failures by field name only, never echoing rejected values.
- Payload validation admits metadata-only Secret reference fields on
  `kubernetes_live.*` schema major `1` (`secret_refs`, `tls_secret_names`,
  `secret_type`, `target_secret_name`, `remote_refs[].secret_key`;
  eshu-hq/eshu#12233, eshu-hq/eshu-sdk#108) scoped to exact kind/path/shape.
- Payload validation admits AWS IMDSv2 enum keys `http_tokens` and
  `imds_http_tokens` (`"required"`, `"optional"`, or `nil`) on Terraform
  `aws_launch_template` and AWS `aws_ec2_launch_template` (eshu-hq/eshu#12317).
- Payload validation admits `bearer_token_authentication_enabled` (`bool` or
  `nil`) on `aws_cloudwatch_log_group` payloads (eshu-hq/eshu-sdk#71).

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

## Older entries

Entries from `0.1.0-rc.4` back to `0.1.0 in-tree` are in
[CHANGELOG-archive.md](CHANGELOG-archive.md).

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
