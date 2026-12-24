# SDK module compatibility and candidate status

The repository contains five independent Go module identities. The published
Git tags include collector `v0.2.0-rc.4` (at `947f8449`), factschema
`v0.1.0-rc.30` (at `ec35feff`, release run `50669501756`, proxy-proved 2026-12-20),
and `wirecontract/v0.1.0-rc.1` (at `3a653648`); earlier candidate tags remain
immutable, and the public Go proxy lists each tag with its tag ref as origin.
None of these tags qualifies an Eshu consumer on its own: recheck tag origin
and fresh public-proxy resolution before claiming candidate availability.

| Existing supported module | New module identity | Latest checked Git tag | Prepared next candidate |
| --- | --- | --- | --- |
| n/a (new identity; MIME-only copy from core-internal `go/internal/query/querycontract`, not a continuation of in-tree `github.com/eshu-hq/eshu/sdk/go/apicontract`) | `github.com/eshu-hq/eshu-sdk/apicontract` | none cut | `apicontract/v0.1.0` prepared (tag NOT cut; non-RC heading in `apicontract/CHANGELOG.md`; earlier candidate `v0.1.0-rc.1` also uncut) |
| `github.com/eshu-hq/eshu/sdk/go/collector@v0.2.0` | `github.com/eshu-hq/eshu-sdk/collector` | `collector/v0.2.0-rc.4` (at `947f8449`; proxy origin `refs/tags/collector/v0.2.0-rc.4` verified 2026-11-13 for eshu-hq/eshu#10621). Earlier: `collector/v0.2.0-rc.3` (at `1d52cade`, adds `collector-sdk/v1alpha3`; release run 41327854308); `collector/v0.2.0-rc.2` (off `main`, at `a663423`); `collector/v0.1.0-rc.5` on the `v0.1.0` line | `collector/v0.2.0` prepared (tag NOT cut; non-RC heading in `collector/CHANGELOG.md`) |
| `github.com/eshu-hq/eshu/sdk/go/factschema@v0.2.0` | `github.com/eshu-hq/eshu-sdk/factschema` | `factschema/v0.1.0-rc.30` (at `ec35feff`, release run [50669501756](https://github.com/eshu-hq/eshu-sdk/actions/runs/50669501756), proxy origin `refs/tags/factschema/v0.1.0-rc.30` verified 2026-12-20; adds `aws_ssm_host_application`/`aws_ssm_host_platform` via #139 for eshu-hq/eshu-sdk#90 and `DecodeError.Field` population via #138 for eshu-hq/eshu#12437). Earlier: `factschema/v0.1.0-rc.29` (at `fa4efc7`, #140), `factschema/v0.1.0-rc.28` (at `ee3d412b`, #137), `factschema/v0.1.0-rc.19` (at `5537eb64`) | `factschema/v0.1.0` prepared (tag NOT cut; non-RC heading in `factschema/CHANGELOG.md`, no payload change since `rc.30`) |
| n/a (new identity; zero-parser shared runtime/query contracts ported from core `go/internal/{truth,scope,graph,status,telemetry,governanceaudit,codeprovenance,buildinfo,tfstatewarning}` for eshu-hq/eshu-sdk#143, epic eshu-hq/eshu#13254) | `github.com/eshu-hq/eshu-sdk/runtimecontract` | none cut | `runtimecontract/v0.1.0` prepared (tag NOT cut; non-RC heading in `runtimecontract/CHANGELOG.md`; earlier candidate `v0.1.0-rc.1` also uncut) |
| `github.com/eshu-hq/eshu/sdk/go/apicontract@v0.1.0` (release-prepared in core, tag NOT cut) | `github.com/eshu-hq/eshu-sdk/wirecontract` | `wirecontract/v0.1.0-rc.1` (at `3a653648`; proxy origin `refs/tags/wirecontract/v0.1.0-rc.1` verified 2026-11-13 for eshu-hq/eshu#10621) | `wirecontract/v0.1.0` prepared (tag NOT cut; non-RC heading in `wirecontract/CHANGELOG.md`) |

The old and new import paths name different Go types. The new `v0.1.0`
line is a new module identity, not a continuation of the old path's `v0.2.0`
line or a drop-in replacement. All five modules require Go `1.26.12` or newer.
The old `v0.2.0` paths, their source, and their support and security policy
remain in place until consumer and deployed acceptance authorize a cutover.

## Scope of the candidates

The candidate includes the current collector contracts and tooling: transport,
conformance, public `Request`, bounded `command.Run`, neutral entrypoint
generation, and the optional `TrustedDeletion` attestation field. It includes
the current factschema typed contracts, schemas, fixture pack, identity helper,
and generic contract assertions. The collector candidate also includes the
optional `conformance.Request.CoreFacts` context for trusted, exact-tuple
coverage of reserved kinds. Core still owns grant decisions, admission, graph
truth, queues, leases, and durable state. A grant-aware conformance result is
required before a reserved fact kind can qualify a collector; candidate
availability alone does not qualify that collector.

The comparison against the supported old `factschema@v0.2.0` has 176 old
schemas and 179 current schemas: three added, none removed, and four existing
schemas with optional nullable field additions. This is an additive schema
comparison, not proof that old core accepts new SDK output. The
[migration evidence](sdk-migration-evidence.md) records the source counts,
per-file changes, and commands to reproduce them.

The preferred collector `v0.1.0-rc.2` candidate includes the neutral `marker` package from
[SDK PR #10](https://github.com/eshu-hq/eshu-sdk/pull/10), an additive Go API
change. The immutable collector `v0.2.0-rc.1` tag already includes it, but is
a historical candidate rather than the preferred pin. Factschema `v0.1.0-rc.2`
repairs number-preserving typed decoding from
[SDK PR #11](https://github.com/eshu-hq/eshu-sdk/pull/11), including exact
integral decimal/exponent values and nested integer lists. Schemas, fixtures
and wire protocols are unchanged by these two earlier changes.

The collector RC3 and RC4 and factschema RC4 through RC13 source changes have
separate immutable Git tags. RC6 adds the optional EPSS `model_version` field;
FIRST API rows do not supply it. RC7 adds the synthetic NVD paging golden
without changing a wire schema. RC8 publishes the `terraformstate` drift
attribute allowlist as Go API only, with no payload schema or fixture change.
RC9 unexports that allowlist table behind its accessor functions, a Go API
change with no payload schema or fixture change. RC10 adds the optional NVD
`coverage_descriptor`, `collector_instance_id`, and `result_count` fields to
`vulnerability.source_snapshot` (core eshu-hq/eshu#9227), an additive minor
schema change with no stable-key change.
RC11 (tag `factschema/v0.1.0-rc.11`, at commit `d966966`, created by the release workflow on 2026-10-31) adds the fixture-pack
payload `osv_severity_golden.json` and `OSVSeverityGolden()` (core
eshu-hq/eshu#9692), additive, with no schema or wire change.
RC12 (tag `factschema/v0.1.0-rc.12`, at commit `7bfa786`, published by the
release workflow, [run 41250267912](https://github.com/eshu-hq/eshu-sdk/actions/runs/41250267912), on 2026-10-31) adds two
additive optional-field changes: `status` and `replaced_by` on
`vulnerability.cve` (core eshu-hq/eshu#9695) and the NVD operator and negate
flags on `vulnerability.affected_product` (core eshu-hq/eshu#9696). The public
proxy lists it with that commit as its origin.
RC13 (tag `factschema/v0.1.0-rc.13`, at commit `9e57ec4`, published by the
release workflow, [run 41726236370](https://github.com/eshu-hq/eshu-sdk/actions/runs/41726236370), on 2026-11-03) carries
the releases change (SDK PR #72) and the source-package join (SDK PR #74). It
adds three additive
optional-field changes: `releases` on each `vulnerability.affected_package`
range (core eshu-hq/eshu#9806): the OS release lines the range applies to,
written as `<vendor>:<line>` such as `debian:12` or `alpine:3.18`;
`source_package` on `vulnerability.os_package` (core eshu-hq/eshu#9859): the
source package name the installed binary was built from (`openssl` for dpkg row
`libssl3`), with deliberately no `source_version` field; and three evidence
fields on `reducer_supply_chain_impact_finding` (core eshu-hq/eshu#9859):
`os_package_match_derivation` (`binary_package` or `source_package`),
`installed_package_name`, and `source_package`. Each change is an additive minor
with no decode shim and no stable-key change; an rc.12 reader ignores the keys.
The public proxy lists it with that commit as its origin.
RC14 (tag `factschema/v0.1.0-rc.14`, at commit `dd82190`, published by the
release workflow, [run 41750345061](https://github.com/eshu-hq/eshu-sdk/actions/runs/41750345061), on 2026-11-04) adds three
optional raw identity-edge fields on `vulnerability.cve` (core
eshu-hq/eshu#9954): `aliases` (symmetric, the only edge a reducer may group
through), `related` (display-only), and `upstream` (directed, a distro or
downstream record naming the upstream CVEs it repackages; never an alias or a
correlation anchor). It is an additive minor with no decode shim, no
stable-key change, and no schema-version change; an rc.13 reader ignores the
keys. It also adds the fixture-pack payload `osv_identity_edges_golden.json` and
`OSVIdentityEdgesGolden()`, byte-identical to the core copy. The public proxy lists it with that commit as its origin.
RC15 (tag `factschema/v0.1.0-rc.15`, at commit `10f6c1772a`, published by the
release workflow, [run 41852031597](https://github.com/eshu-hq/eshu-sdk/actions/runs/41852031597), on 2026-11-04) adds four
optional fields on `vulnerability.source_snapshot` (core eshu-hq/eshu#9958):
`license` (an SPDX identifier, a `LicenseRef-` identifier, or `NOASSERTION`),
`attribution` (one credit line), and the two cache fields `cache_expires_at` and
`cache_mode` that the cache layer already wrote. It is an additive minor with no
decode shim, no stable-key change, and no schema-version change; an rc.14 reader
ignores the keys. It also adds the fixture-pack payload
`source_terms_golden.json` and `SourceTermsGolden()`. The public proxy lists it
with that commit as its origin.
RC16 (tag `factschema/v0.1.0-rc.16`, at commit `95bae1a95d`, created by the
release workflow, [run 41860075638](https://github.com/eshu-hq/eshu-sdk/actions/runs/41860075638), on 2026-11-04) adds a
`ghsa` row (CC-BY-4.0 with its attribution line) to the shared
`source_terms_golden.json` for core eshu-hq/eshu#9959 and changes no payload
schema.
Published: `factschema/v0.1.0-rc.17` (tag at `0acd485a`; proxy origin
`refs/tags/factschema/v0.1.0-rc.17` verified 2026-11-13 for
eshu-hq/eshu#10621). It adds five
optional provenance fields (`scan_level`, `scan_mode`, `scanner_version`,
`source_commit_sha`, `trace_count`) to `vulnerability.go_call_reachability` for
core eshu-hq/eshu#10026 and states Eshu's trace order (entry point first,
vulnerable symbol last). It is an additive minor with no decode shim and no
stable-key or schema-version change; an rc.16 reader ignores the keys. It also
adds two optional fields, `repository_id` and `relative_path`, to
`scanner_worker.warning` for core eshu-hq/eshu#10043, with the same guarantees,
so a failed Go reachability scan's warning can be joined to a repository and to
the go.mod file that failed. Proxy origin `refs/tags/factschema/v0.1.0-rc.17`, verified 2026-11-13 for eshu-hq/eshu#10621.
Published: `factschema/v0.1.0-rc.30` (tag at `ec35feff`, published by the
release workflow, [run 50669501756](https://github.com/eshu-hq/eshu-sdk/actions/runs/50669501756),
on 2026-12-20; proxy origin `refs/tags/factschema/v0.1.0-rc.30` verified).
It publishes `aws_ssm_host_application` and `aws_ssm_host_platform` (`aws/v1`,
schemas, fixtures, and `Decode`/`Encode`/stable-key helpers) ported from core
for eshu-hq/eshu-sdk#90 (PR #139), and populates `DecodeError.Field` across
four field-level validator helpers with `: invalid field` formatting when
`Err != nil` for core eshu-hq/eshu#12437 (PR #138). Earlier on this line:
`factschema/v0.1.0-rc.29` (at `fa4efc7`, PR #140, `security_alert.scanning_coverage`)
and `factschema/v0.1.0-rc.28` (at `ee3d412b`, PR #137, scanning alert
collection-coverage fields).
Published: `factschema/v0.1.0-rc.19` (tag at `5537eb64`; proxy origin
`refs/tags/factschema/v0.1.0-rc.19` verified 2026-11-13 for
eshu-hq/eshu#10621). It adds
one optional field, `covered_through` (RFC 3339), to
`vulnerability.source_snapshot` for core eshu-hq/eshu#10037 S3a. It is an
additive minor with no decode shim and no stable-key or schema-version
change; older readers ignore the key.
Published: collector RC4 (tag `collector/v0.2.0-rc.4` at `947f8449`; proxy
origin `refs/tags/collector/v0.2.0-rc.4` verified 2026-11-13 for
eshu-hq/eshu#10621) allowlists the redaction-safe
`env_from_secret` boolean on `kubernetes_live.pod_template` payloads
([SDK PR #28](https://github.com/eshu-hq/eshu-sdk/pull/28), issue #26). Core
and extracted consumers must prove the same pinned fixture bytes, payloads,
stable keys, and two-page traversal.

Published: `wirecontract/v0.1.0-rc.1` (tag at `3a653648`; proxy origin
`refs/tags/wirecontract/v0.1.0-rc.1` verified 2026-11-13 for
eshu-hq/eshu#10621). The `wirecontract` module publishes the Tier-2 API wire shapes only:
response/truth/error envelopes, query profiles, graph backends, freshness
causes, the MCP tool-definition shape, and the client-scoped environment
registry with its pure validator. It ports core `sdk/go/apicontract`
(Refs eshu-hq/eshu#9509, port source `c606960c97`) with no `go/internal`
imports and stdlib only. The two-sided oracle runs in this repo's gates as
`scripts/ci/test-wirecontract-core-pin.sh` (also via `make shape`): Guard A
requires golden == core == port remarshal on all seven goldens (a
mistranscribed tag fails the port side only); Guard B compares
fully-populated shape key sets core-vs-port on the four wire types, which
catches an additive omitempty field that remarshal-equality cannot see.
Both guards carry seeded-violation RED/GREEN pairs. Core's own suite
regenerates its goldens from live types (green at `fb4b777757ab`). The
in-module tests then pin SDK output to those bytes. Run
`cd wirecontract && GOWORK=off go test ./... -count=1` to reproduce the
SDK side.

## Acceptance states

The recorded status below is a snapshot from 2026-10-28. Tag origin was
checked against `origin` (`collector/v0.1.0-rc.4` and
`factschema/v0.1.0-rc.10` match locally), and both tags resolve, download,
and build through the public Go proxy with `GOWORK=off` and no `replace`
directive (the RC4/RC7 proof records a scratch consumer pinning
`collector v0.1.0-rc.4` plus `factschema v0.1.0-rc.7` through tidy, build,
vet, and run, and the RC10 proof records scratch consumers pinning
`factschema v0.1.0-rc.10` through the same steps).

| State | Evidence required | Recorded snapshot |
| --- | --- | --- |
| Candidate available | Merged core compatibility mapping, exact reviewed and merged source commit, green CI, separate tag approval, immutable directory-prefixed tag, and fresh proxy resolution | Collector `v0.2.0-rc.4`, factschema `v0.1.0-rc.19`, and wirecontract `v0.1.0-rc.1` Git tags exist and are proxy-verified as above (origins checked 2026-11-13 for eshu-hq/eshu#10621) |
| Qualified consumer/core pair | Exact candidate pin plus contract and runtime gates for that consumer and core version | RC10 consumer NOT_CHECKED: core PR eshu-hq/eshu#9435 carries the RC10 pin and core `main` still pins factschema RC7; `eshu-collector-kubernetes-live` still pins collector RC3 plus factschema RC6 and its `StillBlocked` pin records the pre-fix expectation; wirecontract pair parity pinned, NOT qualified (module-pair scope): `github.com/eshu-hq/eshu-sdk/wirecontract` at this source pins byte-identical JSON to core `sdk/go/apicontract` via committed `wirecontract/testdata/golden/*.json` and green `TestGoldenEnvelopeBytes`, `TestGoldenErrorEnvelope`, `TestGoldenToolDefinition`, `TestClientEntriesMatchGolden`, `TestValidateVectors` — unverified against a core consumer gate; consumer qualification and Tier-2 CLI repoint (Box 3) follow the published tag |
| Deployed accepted pair | Matching deployment, reducer, graph, API/MCP, retry, operator, and rollback evidence | RC10 deployment NOT_CHECKED; wirecontract deployment NOT_CHECKED |

Use exact versions in consumer `go.mod` files; do not use `@latest`, a workspace,
or a `replace` directive as release evidence. Before a tag, bind approval to
the exact reviewed and merged commit in the decision packet. Do not copy a
source SHA into this document: its own edits change the candidate commit.
After tagging, verify each path and version through a fresh external consumer
with `GOWORK=off`, no replacement, proxy checksums, the tag's origin SHA, and a
successful build. Never retarget a published tag, including a prerelease. If
`rc.1` needs repair, review a new commit and use `rc.2`. A stable `v0.1.0`
release needs separate evidence and approval; it does not follow automatically
from a candidate.

The [factschema RC2 public-consumer proof](evidence/factschema-v0.1.0-rc.2.md)
records its exact tag origin, checksums, and typed-decoder smoke check.
The [collector RC4 plus factschema RC7 public-consumer proof](evidence/collector-v0.1.0-rc.4-factschema-v0.1.0-rc.7.md)
records the pair's tag-origin match, proxy checksums, and scratch-consumer build.
The [factschema RC8 public-consumer proof](evidence/factschema-v0.1.0-rc.8.md)
records the RC8 tag-origin match, proxy checksums, and scratch-consumer build.
The [factschema RC10 public-consumer proof](evidence/factschema-v0.1.0-rc.10.md)
records the RC10 tag-origin match, proxy checksums, scratch-consumer builds,
and a typed decode of the new `coverage_descriptor`.
The [migration evidence](sdk-migration-evidence.md) also records the original
module tag origins and Go checksums. See [release and cutover](release.md) for
the order of approval and qualification.

## MCP setup snippet scope decision (Box 4)

`mcp setup` offline snippets MUST NOT use remote `tools/list` instead of the
published `wirecontract.ToolDefinition` shape. Evidence: core
`runMCPSetup` renders snippets offline from the static platform table plus
`SetupRequest` (mode, posture, service URL) with no network and no
`tools/list` (`go/internal/cli/mcpsetup/snippet.go` takes no tool
definitions); `RunVerification` reuses the embedded in-process
`mcp.ReadOnlyTools` catalog for the tools-visible count, and the hosted
first-query probe uses the API client (`GET /health`, `GET
/api/v0/index-status`) only when the posture holds a credential — otherwise
those stages skip. Remote `tools/list` needs a running MCP server with the
caller's credential chain (API key, scoped tokens, or OIDC resource URI;
headerless requests to non-public routes are rejected 401), and its
advertisement varies per deployment via `ESHU_MCP_TOOL_SURFACE` and
`ESHU_QUERY_PROFILE`. Offline snippet generation therefore cannot depend on
it. Recommendation: keep offline rendering on the published shape for
decoding remote `tools/list` responses (verification counts); do not replace
snippet generation with a live call. Full evidence lives in
`wirecontract/README.md`.

## Trusted conformance context in the candidate

The expanded first collector candidate includes
[`conformance.Request.CoreFacts`](conformance-grants.md). This optional Go API
binds a caller-evaluated grant snapshot to the manifest's component identity,
reserved kinds, exact collector and schema-version emission tuples, reducer
phases, and payload schema references. Nil context keeps the prior source-only
behavior and report bytes. The field is excluded from JSON and YAML decoding;
it does not change the collector wire protocol or report schema. Adding a field
to the exported `Request` struct can break external unkeyed composite literals;
callers using keyed literals are unaffected by the new field.

The caller must supply a complete reserved-kind inventory and authoritative,
fresh grant, expiry, revocation, scope, version, phase, and schema evidence.
It must keep all request inputs immutable while `Run` executes. The SDK checks
structural coverage and fixture tuples but does not load grants, assign core
phases, or authorize a live emission. Neither this candidate source nor an
eventual tag establishes a qualified collector/core or deployed pair.
