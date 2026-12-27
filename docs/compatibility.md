# SDK module compatibility and release status

The repository contains seven independent Go module identities (ADR-0004). The
initial stable GA Git tags for the first five modules were cut at commit
`2ed3d06` (2026-12-24, PR #153): `apicontract/v0.1.0`, `collector/v0.2.0`,
`factschema/v0.1.0`, `runtimecontract/v0.1.0`, and `wirecontract/v0.1.0`.
Wave 0 (eshu-hq/eshu-sdk#156) published `apicontract/v0.1.1` (deprecated in
favor of `wirecontract/httpwire.EnvelopeMIME`), `wirecontract/v0.2.0`,
`factschema/v0.2.0`, and `collector/v0.3.0`, while `runtimecontract` remains
at `v0.1.0`. Wave 0B (eshu-hq/eshu-sdk#159) adds `parsercontract`, prepared
for `v0.1.0-rc.1` / `v0.1.0` (no tag cut yet; `v0.1.0` is cut only after
Eshu core and `eshu-parser` are both green on the same release candidate).
Wave 0 of eshu-hq/eshu-sdk#168 adds `terraformschema`, prepared for `v0.1.0`
(no tag cut yet; Eshu core adopts it in Wave 1, replacing
`go/internal/terraformschema`).
`wirecontract/v0.3.0` (eshu-hq/eshu-sdk#164, PR #165) is prepared on `main`
with the stdlib-only `wirecontract/codegraph` subpackage (`detect_changes` and
`get_repo_map` DTOs, validators, and dual local/hosted Draft 2020-12 JSON
Schemas); tag publication runs separately through `.github/workflows/release.yml`.
Earlier release-candidate tags (`-rc`) remain immutable on the repository and
Go proxy for historical consumers. None of these tags qualifies a deployed
consumer/core pair on its own: pin exact versions and verify consumer and
runtime gates before declaring a deployed pair accepted.

| Legacy in-core module (if any) | Standalone SDK module identity | Latest GA Git tag (and prepared next release) | Minimum Go version | Earlier release-candidate tags |
| --- | --- | --- | --- | --- |
| n/a (new standalone module for `EnvelopeMIMEType`, separate from legacy in-tree `github.com/eshu-hq/eshu/sdk/go/apicontract`) | `github.com/eshu-hq/eshu-sdk/apicontract` **(deprecated: use `wirecontract/httpwire.EnvelopeMIME`)** | `apicontract/v0.1.1` (deprecation notice + CI parity guard) | `1.26.12` | `apicontract/v0.1.0-rc.1` |
| `github.com/eshu-hq/eshu/sdk/go/collector@v0.2.0` | `github.com/eshu-hq/eshu-sdk/collector` | `collector/v0.3.0` (typed validation errors, `collector/redact`, `collector/paging`) | `1.26.12` | `collector/v0.2.0-rc.1`..`rc.5`; `collector/v0.1.0-rc.1`..`rc.5` |
| `github.com/eshu-hq/eshu/sdk/go/factschema@v0.2.0` | `github.com/eshu-hq/eshu-sdk/factschema` | `factschema/v0.2.0` (`factschema/packageidentity`, `refoverlay/v1` rename, AWS SSM doc fix) | `1.26.12` | `factschema/v0.1.0-rc.1`..`rc.30` |
| n/a (new standalone pure-Go parser/core shared contract module; eshu-hq/eshu-sdk#159, ADR-0003) | `github.com/eshu-hq/eshu-sdk/parsercontract` | Prepared (unpublished): `v0.1.0-rc.1` / `v0.1.0` (tag `v0.1.0` only after core and `eshu-parser` are green on the same rc) | `1.26.12` | none yet |
| `github.com/eshu-hq/eshu/go/internal/terraformschema` (core-internal, never a module) | `github.com/eshu-hq/eshu-sdk/terraformschema` | Prepared (unpublished): `v0.1.0` (33 bundles, 29 providers; tag only after the PR merges with green `ci-complete`) | `1.26.12` | none yet |
| n/a (new standalone zero-parser shared runtime, auth/session, truth, scope, and query contracts module; eshu-hq/eshu-sdk#143) | `github.com/eshu-hq/eshu-sdk/runtimecontract` | `runtimecontract/v0.1.0` (at `2ed3d06`, 2026-12-24) | `1.26.12` | `runtimecontract/v0.1.0-rc.1` |
| `github.com/eshu-hq/eshu/sdk/go/apicontract` (legacy in-core wire shapes) | `github.com/eshu-hq/eshu-sdk/wirecontract` | `wirecontract/v0.2.0` (`NewRegistry`, deprecated `New` forwarder); `wirecontract/v0.3.0` prepared (`wirecontract/codegraph` DTOs, validators, dual local/hosted Draft 2020-12 JSON Schemas) | `1.26.12` | `wirecontract/v0.1.0-rc.1` |

All new collectors, clients, parsers, and standalone services should import
`github.com/eshu-hq/eshu-sdk/*`. The old and new import paths name different Go
types and are not drop-in replacements. All seven modules require Go `1.26.12`
or newer.

## Scope and release-candidate history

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

| State | Evidence required | Current status |
| --- | --- | --- |
| Release tag available | Merged compatibility mapping, reviewed source commit, green CI, immutable directory-prefixed tag, and fresh public Go proxy resolution | All five GA tags exist at `2ed3d06` (2026-12-24): `apicontract/v0.1.0`, `collector/v0.2.0`, `factschema/v0.1.0`, `runtimecontract/v0.1.0`, and `wirecontract/v0.1.0` |
| Qualified consumer/core pair | Exact module pin plus contract and runtime gates for that consumer and core version | Tracked per consumer repository (`eshu-cli`, `eshu-api`, `eshu-mcp`, and extracted collectors pin exact GA versions in `go.mod` and prove compatibility through their own CI gates) |
| Deployed accepted pair | Matching deployment, reducer, graph, API/MCP, retry, operator, and rollback evidence | `NOT_CHECKED` — deployed acceptance requires per-release deployment, reducer, graph, API/MCP, retry, operator, and rollback evidence outside this repository |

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
