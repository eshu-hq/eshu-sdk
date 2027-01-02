# ADR-0009: Thirteen independent Go modules, adding collectorpack

## Status

Accepted. Supersedes
[ADR-0008](ADR-0008-twelve-independent-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md) and [compatibility policy](../compatibility.md).

Accepting the module layout is not the same as accepting a published tag.
`collectorpack` is a prepared `v0.1.0` candidate: no `collectorpack/v0.1.0`
tag exists until the release workflow cuts it, and candidate publication
alone does not establish consumer or production acceptance.

## Context

[ADR-0008](ADR-0008-twelve-independent-modules.md) established twelve
independent Go modules across `eshu-sdk`, adding the alpha `reducer`.
Out-of-tree collectors already have a public SDK (`collector`) and a fact
payload contract (`factschema`). Declarative HTTP collector packs, the
`collector-pack/v1` documents that describe how to read one allowlisted
HTTPS API and map records to typed facts, need their own module so pack
authors and the host can share one decoder, validator, engine, and offline
conformance suite without importing Eshu core.

## Decision

Ship the SDK as thirteen independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/collectorpack`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `collectorpack` | Typed `collector-pack/v1` document, strict YAML/JSON decode, canonical digest, static validator, execution engine (`collectorpack/engine`), embedded JSON Schema, and a Docker-free six-cell conformance suite (`collectorpack/conformance`) | standard library, `collector` (exact path or `collector/` subpackage), `factschema` (exact path or `factschema/` subpackage), and `gopkg.in/yaml.v3` |

The module sits alongside the existing twelve modules (`apicontract`,
`collector`, `factschema`, `otel`, `parsercontract`, `reducer`, `registry`,
`rulepack`, `runtimecontract`, `terraformschema`, `wirecontract`,
`workflowv1`) with no root `go.mod`, no `go.work`, and no `replace`
directives.

Dependency rules between siblings are default-deny:

- `collectorpack` may import only `collector` and `factschema`. The
  allowlist matches the exact module path or a slash-separated subpackage.
  A `collector*` prefix glob is never used, because that would also admit
  `collectorpack` itself and any future collector-named sibling such as
  `collector-extra`. Every other sibling, including `rulepack`, `registry`,
  `reducer`, `otel`, and `runtimecontract`, is rejected.
- `otel` keeps the ADR-0006 rule: it may import only `collector` and
  `runtimecontract`, and every other sibling, including `collectorpack`, is
  rejected.
- `rulepack` and `registry` keep the ADR-0007 rule: they may import only
  published `factschema`, and now reject `collectorpack` as well.
- `reducer` keeps the ADR-0008 rule: it may import only
  `runtimecontract/truth`, and now rejects `collectorpack` as well.

The module is in the release module allowlist (`scripts/ci/release-lib.sh`
and the `release.yml` module choice), so its first tag,
`collectorpack/v0.1.0`, is cut through the `release` workflow like every
other module. A `v0` tag is a published candidate, not acceptance.
`collectorpack` pins published `collector/v0.6.3` and `factschema/v0.4.0`
with zero `replace` directives.

## Consequences

- Pack authors can decode, validate, hash, execute, and run offline
  conformance on `collector-pack/v1` documents against a public contract.
- Dedicated dependency guards (`collectorpack/depguard_test.go`,
  `scripts/ci/check-collectorpack-deps.sh`, and the collectorpack rows
  added to the sibling guards) enforce module independence in CI. The
  `collectorpack`, `otel`, `rulepack`, `registry`, and `reducer` guards
  are each seeded RED/GREEN by their `scripts/ci/test-*-depguard.sh`
  scripts, including a `collector-extra` prefix-trap case.
- The repository carries one more module to keep in CI (coverage floor
  `90.0` and a dependency guard) while it has no published tag. It also
  joins Dependabot, `CODEOWNERS`, and the release workflow.
