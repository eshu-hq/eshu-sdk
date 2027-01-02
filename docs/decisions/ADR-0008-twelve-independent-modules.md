# ADR-0008: Twelve independent Go modules, adding the alpha reducer module

## Status

Superseded by
[ADR-0009](ADR-0009-thirteen-independent-modules.md). Previously superseded
[ADR-0007](ADR-0007-eleven-independent-modules.md). Recorded in
[AGENTS.md](../../AGENTS.md) and [compatibility policy](../compatibility.md).

Accepting the module layout is not the same as accepting the protocol. The
`reducer-sdk/v1alpha1` contract is proposed: no core host has accepted it, and
promotion of `reducer` to a GA module needs a follow-up ADR that records a
consumer acceptance.

## Context

[ADR-0007](ADR-0007-eleven-independent-modules.md) established eleven
independent Go modules across `eshu-sdk`, adding `rulepack` and `registry`.
Out-of-tree collectors already have a public SDK. Reducers, the part of Eshu
that turns facts into graph truth, do not: every reducer domain is in-tree
code with direct access to storage. To let a reducer live outside core, the
contract between a plugin and the host has to be public, bounded, and testable
without the host.

## Decision

Ship the SDK as twelve independent Go modules by adding
`github.com/eshu-hq/eshu-sdk/reducer` as an alpha `v0.x` module carrying the
`reducer-sdk/v1alpha1` contract:

| Module | Scope | Dependency allowlist |
| --- | --- | --- |
| `reducer` | Request and intent types with idempotency and retraction keys, a truth layer, a confidence in `[0,1]`, provenance or evidence on every intent, a strict NDJSON stream (`reducer/stream`), committed JSON Schemas (`reducer/schema`), and an offline conformance harness (`reducer/conformance`) that checks the manifest, the declared graph surface, quotas, determinism, and idempotent re-emission | standard library and `runtimecontract/truth` |

The module sits alongside the existing eleven modules (`apicontract`,
`collector`, `factschema`, `otel`, `parsercontract`, `registry`, `rulepack`,
`runtimecontract`, `terraformschema`, `wirecontract`, `workflowv1`) with no
root `go.mod`, no `go.work`, and no `replace` directives.

Dependency rules between siblings are default-deny:

- `reducer` may import only `runtimecontract/truth`. It does not import
  `collector`, `rulepack`, `registry`, or any future sibling; its `Telemetry`
  is a copy kept in step by `scripts/ci/test-reducer-telemetry-parity.sh`.
- `otel` keeps the ADR-0006 rule: it may import only `collector` and
  `runtimecontract`, and every other sibling, including `reducer`, is
  rejected.
- `rulepack` and `registry` keep the ADR-0007 rule: they may import only
  published `factschema`, and now reject `reducer` as well.

The module is in the release module allowlist (`scripts/ci/release-lib.sh` and
the `release.yml` module choice), so its first tag, `reducer/v0.1.0`, is cut
through the `release` workflow like every other module. A `v0` tag is a
published candidate, not acceptance.

## Consequences

- Reducer plugin authors can build and test against a public contract before a
  host admits them.
- The host, not the plugin, turns intents into graph writes, so a plugin has no
  path to raw SQL or Cypher.
- Dedicated dependency guards (`reducer/depguard_test.go`,
  `scripts/ci/check-reducer-deps.sh`, and the reducer rows added to the
  `otel`, `rulepack`, and `registry` guards) enforce module independence in CI.
  The `reducer`, `otel`, `rulepack`, and `registry` guards are each seeded
  RED/GREEN by their `scripts/ci/test-*-depguard.sh` scripts.
- The repository carries one more module to keep in CI (coverage floor `90.0`,
  dependency guard, parity guard) while it has no published consumer. It also
  joins Dependabot, `CODEOWNERS`, and the release workflow.
