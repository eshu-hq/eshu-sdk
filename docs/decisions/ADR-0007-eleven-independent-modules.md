# ADR-0007: Eleven independent Go modules, adding rulepack and registry

## Status

Superseded by
[ADR-0008](ADR-0008-twelve-independent-modules.md). Previously superseded
[ADR-0006](ADR-0006-nine-independent-ga-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md) and [compatibility policy](../compatibility.md).

## Context

[ADR-0006](ADR-0006-nine-independent-ga-modules.md) established nine
independent Go modules across `eshu-sdk`. Meanwhile, `correlation-pack/v1`
decoding, validation, deterministic evaluation, manifest decoding, Docker-free
six-cell conformance, and `CommunityExtensionIndex` verification lived under
`eshu/go/internal/`.

Standalone consumers — including `eshu-cli` (HTTP-only per its own ADR-0001),
`eshu-api`, and `eshu-registry` CI — cannot import `eshu/go/internal/` without
duplicating the evaluator and verifier or violating repository boundaries.

## Decision

Ship the SDK as eleven independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/rulepack` and
`github.com/eshu-hq/eshu-sdk/registry`:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `rulepack` | `correlation-pack/v1` model, strict decode/validate/digest, deterministic evaluator (`factschema/identity.StableID`), `rule-pack-manifest/v1` decoder/validator, and Docker-free six-cell conformance | standard library, published `factschema`, `gopkg.in/yaml.v3` (`CGO_ENABLED=0`) |
| `registry` | `CommunityExtensionIndex` schema, strict `DecodeIndex`, `PublisherNamespaceGranted`, and offline verifier parameterized by `ReservedFactKinds` and `factschema/docfacts.ValidSourceConfidence` | standard library, published `factschema`, `golang.org/x/mod`, `gopkg.in/yaml.v3` (`CGO_ENABLED=0`) |

Both new modules sit alongside the existing nine modules (`apicontract`,
`collector`, `factschema`, `otel`, `parsercontract`, `runtimecontract`,
`terraformschema`, `wirecontract`, `workflowv1`) with no root `go.mod`, no
`go.work`, and no `replace` directives. They depend only on published sibling
`factschema` (never vice versa), and `otel` continues to forbid all sibling
modules except `collector` and `runtimecontract`.

## Consequences

- Eshu core, `eshu-cli`, `eshu-api`, and `eshu-registry` CI share one single
  source of truth for `correlation-pack/v1` evaluation/conformance and
  community index verification while keeping Cypher-writer fence checks,
  core admission, and runtime grants inside core.
- Dedicated dependency guards (`rulepack/depguard_test.go`,
  `registry/depguard_test.go`, `scripts/ci/check-rulepack-deps.sh`,
  `scripts/ci/check-registry-deps.sh`, and default-deny sibling rules in
  `scripts/ci/check-otel-deps.sh`) enforce module independence in CI.
- Release ordering: whenever `rulepack` or `registry` requires new symbols in
  `factschema`, `factschema` must be tagged and proxy-proved first so both
  modules always pin published tags with zero `replace` directives.
- Both modules join the CI matrix, coverage floors (`90.0` for `rulepack`,
  `95.0` for `registry`), Dependabot, `CODEOWNERS`, and release workflow.
