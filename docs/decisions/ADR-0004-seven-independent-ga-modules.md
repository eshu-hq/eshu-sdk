# ADR-0004: Seven independent GA Go modules, adding terraformschema

## Status

Superseded by [ADR-0005](ADR-0005-eight-independent-ga-modules.md) (which promotes
`workflowv1` from `eshu-workflow/workflowv1` as the eighth independent Go
module so Eshu core and `eshu-workflow` share a stdlib-only contract module).
Previously superseded
[ADR-0003](ADR-0003-six-independent-ga-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md), [provenance](../provenance.md), and the
[compatibility policy](../compatibility.md).

## Context

[ADR-0003](ADR-0003-six-independent-ga-modules.md) shipped six independent
Go modules and kept Terraform provider schema loading and the embedded
`schemas/*.json.gz` bundles inside Eshu core `go/internal/terraformschema`.

That package can no longer stay core-private. Three consumers need it:

- Eshu core relationship extraction (`go/internal/relationships`) needs
  schema-driven identity keys for every resource type.
- The out-of-tree Terraform-state collector needs to know which state
  attributes the provider schema defines and which are sensitive or
  write-only, so it can redact them before emitting facts.
- `eshu-parser` and enterprise HCL work need the same answer for the provider
  major a configuration pins.

The core package held one bundle per provider and deleted the previous
version on every refresh. Enterprise estates run several majors at once (AWS
v5 and v6, Kubernetes v2 and v3), and they also run providers it never
bundled (`google-beta`, Vault, Datadog, Snowflake, Okta, MongoDB Atlas,
Fastly, Confluent). The bundles also carried descriptions and optionality
that no consumer reads. They did not record versions or checksums in a
manifest.

No existing module can host this. `parsercontract` is the parser/core
analysis contract with a `go-toml/v2` allowlist; schema bundles and their
resolver are data plus lookup, not parsing. `runtimecontract` and
`factschema` must not grow a multi-megabyte embedded payload in every API,
MCP, or collector closure that does not need it.

## Decision

Ship the SDK as seven independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/terraformschema`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `apicontract` | Frozen HTTP API envelope media type (deprecated in favor of `wirecontract/httpwire.EnvelopeMIME`) | standard library only |
| `collector` | Out-of-tree collector request/result protocol, paging, validation, transport, redaction, conformance | `gopkg.in/yaml.v3` |
| `factschema` | Typed fact payload structs, JSON Schemas, fixtures, `StableID` helpers, `packageidentity`, contract assertions | `github.com/invopop/jsonschema` |
| `parsercontract` | Pure-Go parser/core shared analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, and static Terraform resource classifier | standard library + `github.com/pelletier/go-toml/v2` |
| `runtimecontract` | Zero-parser shared runtime, auth/session, truth, scope, status, telemetry-name, and query contracts | OpenTelemetry API only (test-only: `stretchr/testify`) |
| `terraformschema` | Embedded multi-major Terraform provider schema bundles, their `index.json` manifest, the strict loader, the exact/union/not-found resolver, sensitive and write-only metadata, identity-key inference, provider-source and major-version parsing, and the `slimschema` packaging CLI | standard library only, `CGO_ENABLED=0` |
| `wirecontract` | HTTP API wire envelopes, `httpwire`, `resultshape`, query profiles, freshness causes, MCP tool-definition shape, client env registry | standard library only |

Binding rules for `terraformschema`:

- One bundle per `(provider, major)`, named
  `<namespace>.<type>.v<major>.json.gz`, listed in a sorted one-line-per-entry
  `index.json` with source, major, exact version, SHA-256 and counts.
  Packaging upserts one entry and never deletes a sibling major or another
  provider.
- Bundles are slimmed to types, nested types, nesting modes and the
  sensitive and write-only flags, with the counts proven equal to the raw
  schema. Size limits are tests: 1.5 MiB per bundle, 16 MiB decompressed,
  and 6.0 MiB in total.
- A bundled requested major answers from that major alone and never borrows
  from a sibling. An unknown or unbundled major gets an explicit
  `union_fallback` result, never a silent one.
- Identity keys are never sensitive or write-only.

The isolation invariants from ADR-0001 through ADR-0003 hold for all seven
modules: each owns its `go.mod` (minimum Go `1.26.12`), `CHANGELOG.md` and
`<module>/vX.Y.Z` tags, and none has a root module, workspace, `replace`
directive, or build-time import of Eshu core or a sibling `eshu-sdk` module.

## Consequences

- Eshu core, the Terraform-state collector and `eshu-parser` share one
  versioned schema answer. Follow-up core adoption swaps Eshu core
  `go/internal/terraformschema` for this module. The per-file
  `LoadProviderSchema` contract and `ProviderSchemaInfo` fields stay, so the
  swap is drop-in.
- The embedded payload (33 bundles for 29 providers at `v0.1.0`) enters only
  binaries that import `terraformschema`.
- A dedicated dependency guard
  ([`terraformschema/depguard_test.go`](../../terraformschema/depguard_test.go),
  [`scripts/ci/check-terraformschema-deps.sh`](../../scripts/ci/check-terraformschema-deps.sh),
  seeded RED/GREEN
  [`scripts/ci/test-terraformschema-depguard.sh`](../../scripts/ci/test-terraformschema-depguard.sh))
  keeps the closure stdlib-only and CGO-free.
- `scripts/dev/check-file-cap.sh` skips `*.gz` (binary in `.gitattributes`):
  compressed bytes contain newline bytes that are not lines.
  `scripts/dev/test-file-cap-binary.sh` proves the exemption and that text
  files stay capped.
- A seventh tag line joins the CI, coverage floor (90.0), Dependabot, and
  release verification matrix, and a quarterly
  `refresh-terraform-schemas.yml` run opens bundle refresh PRs for review.
