# SDK module compatibility and release status

The repository contains thirteen independent Go module identities
([ADR-0009](decisions/ADR-0009-thirteen-independent-modules.md)). Nine modules
have published GA Git tags:

- `apicontract/v0.1.1` **(deprecated: use `wirecontract/httpwire.EnvelopeMIME`)**
- `collector/v0.6.3`
- `factschema/v0.4.0`
- `otel/v0.1.0`
- `parsercontract/v0.1.0`
- `runtimecontract/v0.6.1`
- `terraformschema/v0.1.0`
- `wirecontract/v0.3.1`
- `workflowv1/v0.1.1`

Three additional modules are prepared candidates in source (unreleased until
tagged via `.github/workflows/release.yml` on `main`):

- `registry` (`github.com/eshu-hq/eshu-sdk/registry` — `v0.1.0` candidate; pins `factschema/v0.4.0` with zero `replace` directives)
- `rulepack` (`github.com/eshu-hq/eshu-sdk/rulepack` — `v0.1.0` candidate; pins `factschema/v0.4.0` with zero `replace` directives)
- `collectorpack` (`github.com/eshu-hq/eshu-sdk/collectorpack` — `v0.1.0` candidate; pins `collector/v0.6.3` and `factschema/v0.4.0` with zero `replace` directives)

`otel/v0.1.0` (`github.com/eshu-hq/eshu-sdk/otel`) pins published
`collector/v0.5.0` and `runtimecontract/v0.5.0` directly in `otel/go.mod` with
zero `replace` directives.

The twelfth module, `reducer` (`github.com/eshu-hq/eshu-sdk/reducer`), is an
alpha `v0.x` module. It is not a GA module, and its first tag,
`reducer/v0.1.0`, is cut through the release workflow right after the module
merges; until that tag exists it has no Git tag. It carries the
`reducer-sdk/v1alpha1` protocol, which is proposed and not accepted by any
core host yet. It pins published `runtimecontract/v0.6.1` with no `replace`
directives and must not be pinned by production consumers until
`reducer/v0.1.0` is cut and proxy-proved; the compatibility table below lists it as unreleased
([ADR-0009](decisions/ADR-0009-thirteen-independent-modules.md)).

The thirteenth module, `collectorpack` (`github.com/eshu-hq/eshu-sdk/collectorpack`),
is a prepared `v0.1.0` candidate for the `collector-pack/v1` declarative HTTP
collector contract. It pins published `collector/v0.6.3` and `factschema/v0.4.0`
with zero `replace` directives. Until `collectorpack/v0.1.0` is cut through the
release workflow it has no Git tag.

Earlier release-candidate tags (`-rc`) remain immutable on the repository and
Go proxy for historical consumers. None of these tags qualifies a deployed
consumer/core pair on its own: pin exact versions and verify consumer and
runtime gates before declaring a deployed pair accepted.

| Legacy in-core module (if any) | Standalone SDK module identity | Latest published Git tag | Minimum Go version | Earlier tags |
| --- | --- | --- | --- | --- |
| n/a (new standalone module for `EnvelopeMIMEType`, separate from legacy in-tree `github.com/eshu-hq/eshu/sdk/go/apicontract`) | `github.com/eshu-hq/eshu-sdk/apicontract` **(deprecated: use `wirecontract/httpwire.EnvelopeMIME`)** | `apicontract/v0.1.1` (deprecation notice + CI parity guard) | `1.26.12` | `apicontract/v0.1.0`, `apicontract/v0.1.0-rc.1` |
| `github.com/eshu-hq/eshu/sdk/go/collector@v0.2.0` | `github.com/eshu-hq/eshu-sdk/collector` | `collector/v0.6.3` (opt-in `collector/transport` SSRF HTTPS guard, plus the `v1alpha4` stream schemas from `v0.6.2`, producer-fixture conformance and `ValidateFactPayload` from `v0.6.1`, and `scopecursor.LogDecisionContext`, fail-closed `stdio.DecodeReason`, and `collector/componentgrant` from `v0.6.0`) | `1.26.12` | `collector/v0.6.2`, `v0.6.1`, `v0.6.0`, `v0.5.0`, `v0.4.1`, `v0.4.0`, `v0.3.0`, `v0.2.0`, `v0.2.0-rc.1`..`rc.5`, `v0.1.0-rc.1`..`rc.5` |
| n/a (new standalone declarative HTTP collector-pack contract module; ADR-0009) | `github.com/eshu-hq/eshu-sdk/collectorpack` | unreleased (`v0.1.0` candidate: `collector-pack/v1` decoder/validator/digest, execution engine, embedded JSON Schema, and Docker-free six-cell conformance suite; pins `collector/v0.6.3` and `factschema/v0.4.0` with zero `replace` directives) | `1.26.12` | none |
| `github.com/eshu-hq/eshu/sdk/go/factschema@v0.2.0` | `github.com/eshu-hq/eshu-sdk/factschema` | `factschema/v0.4.0` (`factschema/docfacts` documentation payloads, stable IDs, encoders, and collector-neutral envelope; plus `factschema/packageidentity` from `v0.3.0`) | `1.26.12` | `factschema/v0.3.0`, `v0.2.0`, `v0.1.0`, `factschema/v0.1.0-rc.1`..`rc.30` |
| n/a (new standalone OpenTelemetry/Prometheus/logging bootstrap module; ADR-0006) | `github.com/eshu-hq/eshu-sdk/otel` | `otel/v0.1.0` (`BootstrapService`, `BootstrapCollector`, W3C trace propagation, `otelhttp`, `ManualReader` to `collector.Result.Telemetry`; pins `collector/v0.5.0` + `runtimecontract/v0.5.0` with zero `replace` directives) | `1.26.12` | none |
| n/a (new standalone pure-Go parser/core shared contract module; ADR-0003) | `github.com/eshu-hq/eshu-sdk/parsercontract` | `parsercontract/v0.1.0` (analysis engines, fingerprint codec/math, TOML bounds, path/line-ending rules, manifest helpers, Packer predicates, Terraform resource classifier) | `1.26.12` | none |
| n/a (new standalone out-of-tree reducer plugin contract module; ADR-0008) | `github.com/eshu-hq/eshu-sdk/reducer` | unreleased (alpha `v0.1.0` candidate: `reducer-sdk/v1alpha1` request, node/edge/finding intents, strict NDJSON stream, JSON Schemas, and offline conformance harness; pins `runtimecontract/v0.6.1` with zero `replace` directives) | `1.26.12` | none |
| `github.com/eshu-hq/eshu/go/internal/collector/discovery/component` + `workflow/component` namespace check (core-internal, never a module) | `github.com/eshu-hq/eshu-sdk/registry` | unreleased (`v0.1.0` candidate: community extension index schema, strict YAML decoder, publisher namespace check, offline verifier; pins `factschema/v0.4.0` with zero `replace` directives) | `1.26.12` | none |
| `github.com/eshu-hq/eshu/go/internal/correlation/{model,pack,pack/evaluator}`, `reducer/rulepack/manifest.go`, `tools/internal/conformance/runner/correlation_dsl*.go` (core-internal, never a module) | `github.com/eshu-hq/eshu-sdk/rulepack` | unreleased (`v0.1.0` candidate: `correlation-pack/v1` decoder/validator/digest, candidate model, pure evaluator, host manifest decoder, Docker-free six-cell conformance suite; pins `factschema/v0.4.0` with zero `replace` directives) | `1.26.12` | none |
| `github.com/eshu-hq/eshu/go/internal/terraformschema` (core-internal, never a module) | `github.com/eshu-hq/eshu-sdk/terraformschema` | `terraformschema/v0.1.0` (33 embedded bundles, 29 providers, strict loader, exact/union resolver, sensitive/write-only attributes, identity keys) | `1.26.12` | none |
| n/a (new standalone zero-parser shared runtime, auth/session, truth, scope, query, and exact dead-code contracts module) | `github.com/eshu-hq/eshu-sdk/runtimecontract` | `runtimecontract/v0.6.1` (`ParseGraphBackend("")` canonical Neo4j default, status godoc/doc polish, plus `querycontract/fields` `changed_symbols`/`hubs`, `TraceHandler`, `exactdeadcode`, evaluator/certifier, status/truth/scope/query/auth/telemetry contracts) | `1.26.12` | `runtimecontract/v0.6.0`, `v0.5.0`, `v0.4.0`, `v0.3.1`, `v0.3.0`, `v0.2.0`, `v0.1.0`, `v0.1.0-rc.1` |
| `github.com/eshu-hq/eshu/sdk/go/apicontract` (legacy in-core wire shapes) | `github.com/eshu-hq/eshu-sdk/wirecontract` | `wirecontract/v0.3.1` (`ParseGraphBackend("")` canonical Neo4j default, `codegraph.RepoMapSchemaJSON()` alias, `wirecontract/codegraph` DTOs/validators/schemas, `httpwire`, `resultshape`, `NewRegistry`) | `1.26.12` | `wirecontract/v0.3.0`, `v0.2.0`, `v0.1.0`, `v0.1.0-rc.1` |
| `github.com/eshu-hq/eshu-workflow/workflowv1` (promoted from `eshu-workflow` service repo; ADR-0005) | `github.com/eshu-hq/eshu-sdk/workflowv1` | `workflowv1/v0.1.1` (`workflow.v1` protocol types, 22-route table including `CoordinatorStatusSnapshot`, closed enums, validators, pacing, fairness, commit-fence contract) | `1.26.12` | `workflowv1/v0.1.0` |

All new collectors, clients, parsers, and standalone services should import
`github.com/eshu-hq/eshu-sdk/*`. The old and new import paths name different Go
types and are not drop-in replacements. All thirteen modules require Go `1.26.12`
or newer.

## Deferred pre-v1 breaking renames (`DEFER`)

To avoid silently breaking published consumers on the `v0.x` line, breaking
renames are deferred to the next breaking release (`v0.4` / `v1.0`):

- **`wirecontract/codegraph.GetRepoMapSchemaJSON`:** `RepoMapSchemaJSON()` is
  provided as a non-breaking alias; `GetRepoMapSchemaJSON()` stays exported as
  a deprecated forwarder until the next breaking release.
- **`runtimecontract/status/shared`:** Kept at its published package path so
  existing consumers do not break; any package rename is deferred to a breaking
  release.

## Scope and release history

The SDK includes the collector contracts and tooling: transport, conformance,
public `Request`, bounded `command.Run`, neutral entrypoint generation,
`collector/paging`, `collector/stream` (`v1alpha4`), `collector/scopecursor`,
and the optional `TrustedDeletion` attestation field. It includes the
factschema typed contracts, schemas, fixture pack, identity helper, and generic
contract assertions. The collector module also includes the optional
`conformance.Request.CoreFacts` context for trusted, exact-tuple coverage of
reserved kinds. Core still owns grant decisions, admission, graph truth,
queues, leases, and durable state. A grant-aware conformance result is required
before a reserved fact kind can qualify a collector; tag availability alone
does not qualify that collector.

The baseline comparison against legacy `factschema@v0.2.0` has 176 old schemas
and 179 current schemas: three added, none removed, and four existing schemas
with optional nullable field additions. This is an additive schema comparison,
not proof that old core accepts new SDK output. The
[migration evidence](sdk-migration-evidence.md) records the source counts,
per-file changes, and commands to reproduce them.

Historical prerelease highlights on the `v0.1.0-rc.*` and `v0.2.0-rc.*` lines
(all preserved immutably on Git and the Go module proxy; full per-release
detail lives in each module's `CHANGELOG.md`):

- `collector/v0.1.0-rc.2` added the neutral `marker` package; `collector/v0.2.0-rc.4`
  allowlisted the redaction-safe `env_from_secret` boolean on
  `kubernetes_live.pod_template` payloads.
- `factschema/v0.1.0-rc.2` repaired number-preserving typed decoding;
  `rc.6`–`rc.30` delivered additive optional fields across vulnerability,
  scanner warning, security alert, and AWS SSM payload families together with
  their fixture-pack goldens (all additive minors with no stable-key or
  decode-shim breaks).
- `wirecontract/v0.1.0-rc.1` published the Tier-2 API wire shapes ported from
  core `sdk/go/apicontract` with no `go/internal` imports and stdlib only. The
  two-sided oracle runs in this repo's gates as
  `scripts/ci/test-wirecontract-core-pin.sh` (also via `make shape`): Guard A
  requires golden == core == port remarshal on all seven goldens; Guard B
  compares fully-populated shape key sets core-vs-port on the four wire types.
  Run `cd wirecontract && GOWORK=off go test ./... -count=1` to reproduce the
  SDK side.

## Acceptance states

| State | Evidence required | Current status |
| --- | --- | --- |
| Release tag available | Merged compatibility mapping, reviewed source commit, green CI, immutable directory-prefixed tag, and fresh public Go proxy resolution | Nine modules have published GA tags (`apicontract/v0.1.1` deprecated, `collector/v0.6.3`, `factschema/v0.4.0`, `otel/v0.1.0`, `parsercontract/v0.1.0`, `runtimecontract/v0.6.1`, `terraformschema/v0.1.0`, `wirecontract/v0.3.1`, and `workflowv1/v0.1.1`); `registry`, `rulepack`, and `collectorpack` are prepared `v0.1.0` candidates (untagged), and the alpha `reducer` has no tag until `reducer/v0.1.0` is cut |
| Qualified consumer/core pair | Exact module pin plus contract and runtime gates for that consumer and core version | Tracked per consumer repository (`eshu-cli`, `eshu-api`, `eshu-mcp`, `eshu-parser`, and extracted collectors pin exact GA versions in `go.mod` and prove compatibility through their own CI gates) |
| Deployed accepted pair | Matching deployment, reducer, graph, API/MCP, retry, operator, and rollback evidence | `NOT_CHECKED` — deployed acceptance requires per-release deployment, reducer, graph, API/MCP, retry, operator, and rollback evidence outside this repository |

Use exact versions in consumer `go.mod` files; do not use `@latest`, a workspace,
or a `replace` directive as release evidence. Before a tag, bind approval to
the exact reviewed and merged commit. Do not copy a source SHA into this
document: its own edits change the candidate commit. After tagging, verify each
path and version through a fresh external consumer with `GOWORK=off`, no
replacement, proxy checksums, the tag's origin SHA, and a successful build.
Never retarget a published tag, including a prerelease.

The [migration evidence](sdk-migration-evidence.md) records the original
module tag origins and Go checksums. See [release and cutover](release.md) for
the release workflow and qualification order.

## MCP setup snippet scope decision

`mcp setup` offline snippets MUST NOT use remote `tools/list` instead of the
published `wirecontract.ToolDefinition` shape. Core `runMCPSetup` renders
snippets offline from the static platform table plus `SetupRequest` (mode,
posture, service URL) with no network and no `tools/list`; `RunVerification`
reuses the embedded in-process `mcp.ReadOnlyTools` catalog for the
tools-visible count, and the hosted first-query probe uses the API client
(`GET /health`, `GET /api/v0/index-status`) only when the posture holds a
credential — otherwise those stages skip. Remote `tools/list` needs a running
MCP server with the caller's credential chain, and its advertisement varies per
deployment via `ESHU_MCP_TOOL_SURFACE` and `ESHU_QUERY_PROFILE`. Offline
snippet generation therefore cannot depend on it. Keep offline rendering on the
published shape for decoding remote `tools/list` responses (verification
counts); do not replace snippet generation with a live call. Full details live
in `wirecontract/README.md`.

## Trusted conformance context

The collector module includes [`conformance.Request.CoreFacts`](conformance-grants.md).
This optional Go API binds a caller-evaluated grant snapshot to the manifest's
component identity, reserved kinds, exact collector and schema-version emission
tuples, reducer phases, and payload schema references. Nil context keeps the
prior source-only behavior and report bytes. The field is excluded from JSON
and YAML decoding; it does not change the collector wire protocol or report
schema. Adding a field to the exported `Request` struct can break external
unkeyed composite literals; callers using keyed literals are unaffected.

The caller must supply a complete reserved-kind inventory and authoritative,
fresh grant, expiry, revocation, scope, version, phase, and schema evidence.
It must keep all request inputs immutable while `Run` executes. The SDK checks
structural coverage and fixture tuples but does not load grants, assign core
phases, or authorize a live emission. Neither source nor a tag alone
establishes a qualified collector/core or deployed pair.
