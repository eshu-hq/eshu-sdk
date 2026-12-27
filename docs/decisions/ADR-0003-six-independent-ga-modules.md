# ADR-0003: Six independent GA Go modules, adding parsercontract

## Status

Superseded by [ADR-0004](ADR-0004-seven-independent-ga-modules.md) (which adds
`terraformschema` as the seventh independent Go module and moves Terraform
provider schema loading and the embedded bundles out of Eshu core).
Previously superseded
[ADR-0002](ADR-0002-five-independent-ga-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md), [provenance](../provenance.md), and the
[compatibility policy](../compatibility.md).

## Context

[ADR-0002](ADR-0002-five-independent-ga-modules.md) shipped five
independent Go modules (`apicontract`, `collector`, `factschema`,
`runtimecontract`, and `wirecontract`) so collectors, standalone API/MCP
servers, and thin clients never import Eshu core internals.

Splitting `eshu-parser` and `eshu-collector-git` out of Eshu core exposes a
sixth shared contract boundary — pure-Go code that both `eshu-parser` and
Eshu core (reducer, relationships, storage, replay) must share
byte-identically so Eshu core binaries can drop tree-sitter, CGO, and
`hashicorp/hcl/v2`:

- Pure-Go analysis engines (`cfg`, `taint`, `summary`, `interproc`,
  `valueflow`) built during parsing and solved by the core reducer.
- Body-fingerprint wire codec (`EncodeSketch`, `DecodeSketch`,
  `EncodeShingles`, `DecodeShingles`, `BandHashes`), metadata keys, `Stats`,
  and token-level MinHash/shingle/LSH math (without tree-sitter AST leaf
  extraction).
- The linear-time TOML nesting-depth and key-lookup work guard (`toml/bounds`)
  plus pure-Go manifest helpers (`manifest/composer`, `manifest/maven`,
  `manifest/python`) that depend on `github.com/pelletier/go-toml/v2`.
- Pure-Go shared path rules (`pathrule`), classic-Mac line-ending
  normalization (`lineending`), Packer HCL/JSON detection predicates
  (`packer`, without `hashicorp/hcl/v2` or `go-cty`), and static Terraform
  resource service/category classification (`terraform/resource`, without
  provider schema loading or embedded schema files).

Neither `runtimecontract` nor `factschema` can host these packages:

- `runtimecontract` is scoped to zero-parser shared runtime and query
  contracts for `eshu-api` and `eshu-mcp`; its dependency guard forbids
  `go-toml/v2`, and analysis engines must not enter API/MCP server closures.
- `factschema` is the typed fact-payload module (`invopop/jsonschema`);
  adding `go-toml/v2` or analysis engines would pull parser dependencies
  into every collector's module graph.

## Decision

Ship the SDK as six independent Go modules in this repository by adding
`github.com/eshu-hq/eshu-sdk/parsercontract`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `apicontract` | Frozen HTTP API envelope media type (`EnvelopeMIMEType`, deprecated in favor of `wirecontract/httpwire.EnvelopeMIME`) | standard library only |
| `collector` | Out-of-tree collector request/result protocol, paging, validation, transport, redaction, conformance | `gopkg.in/yaml.v3` |
| `factschema` | Typed fact payload structs, JSON Schemas, fixtures, `StableID` helpers, `packageidentity`, contract assertions | `github.com/invopop/jsonschema` |
| `parsercontract` | Pure-Go parser/core shared analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, and static Terraform resource classifier | standard library + `github.com/pelletier/go-toml/v2` |
| `runtimecontract` | Zero-parser shared runtime, auth/session, truth, scope, status, telemetry-name, and query contracts | OpenTelemetry API only (test-only: `stretchr/testify`) |
| `wirecontract` | HTTP API wire envelopes, `httpwire`, `resultshape`, query profiles, freshness causes, MCP tool-definition shape, client env registry | standard library only |

Keep every isolation invariant from ADR-0001 and ADR-0002 across all six
modules:

- Each module owns its own `go.mod` (minimum Go `1.26.12`), `CHANGELOG.md`,
  and `<module>/vX.Y.Z` Git tags.
- No root `go.mod`, no Go workspace, no `replace` directives, and zero
  build-time imports of Eshu core internals or sibling `eshu-sdk` modules.
- Eshu core keeps authority over admission, grants, graph writes, queues,
  leases, durable state, and Terraform provider schema loading/embedded
  schemas. `eshu-parser` keeps tree-sitter AST extraction, full HCL/JSON
  Packer parsing, and the parser registry/content-store policy catalog.
- Tag `parsercontract/v0.1.0-rc.N` first and cut `parsercontract/v0.1.0`
  only after Eshu core and `eshu-parser` are both green on the same release
  candidate.

## Consequences

- `eshu-parser` and Eshu core share one canonical pure-Go contract for
  analysis, fingerprint codecs, TOML bounds, manifest normalization, Packer
  detection, and Terraform resource classification while keeping Eshu core
  free of tree-sitter, CGO, and `hashicorp/hcl/v2`.
- `parsercontract` carries a dedicated dependency guard
  ([`parsercontract/depguard_test.go`](../../parsercontract/depguard_test.go),
  [`scripts/ci/check-parsercontract-deps.sh`](../../scripts/ci/check-parsercontract-deps.sh),
  and seeded RED/GREEN
  [`scripts/ci/test-parsercontract-depguard.sh`](../../scripts/ci/test-parsercontract-depguard.sh))
  enforcing that its production and test closures contain only the standard
  library and `github.com/pelletier/go-toml/v2`.
- `runtimecontract` and `factschema` keep their narrow dependency closures
  untouched.
- Maintaining six independent tag lines adds one module to the CI, coverage
  floor, Dependabot, and release verification matrix.
