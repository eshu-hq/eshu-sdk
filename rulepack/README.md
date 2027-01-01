# rulepack

`github.com/eshu-hq/eshu-sdk/rulepack` is the standalone Go module for Eshu's
`correlation-pack/v1` declarative rule-pack contract, pure evaluator, host
manifest decoder, correlation candidate model, and offline six-cell conformance
suite.

## Packages

| Package | Responsibility |
| --- | --- |
| `github.com/eshu-hq/eshu-sdk/rulepack` | Typed `correlation-pack/v1` document (`DuplicatePolicy`, `join_list`, `map_kv`, `cidr_canonical`, `port_token`, rollup `group_by_key` and `RollupCollectMode`, edge `from_keys`/`to_keys` and `edge_identity_keys`), strict YAML/JSON `Decode`, `Pack.Normalized`, `Pack.Validate`, `CheckAnchoredRE2`, canonical SHA-256 `Pack.Digest`, hard bounds, and truth-level scale (`CoreTruthCeiling`). |
| `github.com/eshu-hq/eshu-sdk/rulepack/model` | Shared `CandidateState`, `RejectionReason`, `EvidenceAtom`, `Candidate`, and finite `ConfidenceInRange` vocabulary (stdlib only). |
| `github.com/eshu-hq/eshu-sdk/rulepack/evaluator` | Pure, order-independent `Evaluate` and `EvaluateForScope` execution with three-valued fail-closed predicates, bounded joins/rollups (including `group_by_key` and `max_int` collect), duplicate-policy collapse, list properties, composite edge endpoints (`Intent.FromKeys`/`ToKeys`) and parallel-edge identity, tie abstention, and truth-ceiling clamping. |
| `github.com/eshu-hq/eshu-sdk/rulepack/manifest` | Strict `rule-pack-manifest/v1` decoder (`DecodeManifest`, `Manifest`, `Entry`, `Grants`, `EdgeBinding`, `PropertyType`, `DeltaRetraction`, paired readiness/publish phases, `retract_nodes`, composite edge keys, `preserve_foreign_target_owner`, legacy-owner adoption, and `require_edge_endpoints`). |
| `github.com/eshu-hq/eshu-sdk/rulepack/conformance` | Docker-free six-cell conformance suite (`schema-validation`, `positive-admission`, `negative-suppression`, `ambiguous-abstention`, `determinism`, `retraction-lifecycle`) for offline CLI and CI verification. |

## Ownership boundary

- Owns: the `correlation-pack/v1` document schema, strict decoder, canonical
  digest, validator, pure evaluator, manifest codec, candidate state vocabulary,
  and offline six-cell conformance runner.
- Does not own: bundled core YAML packs, Neo4j Cypher graph writers, reducer
  readiness/queue wiring, or runtime admission grants (all remain in Eshu core).

## Dependencies

Depends only on the Go standard library, `gopkg.in/yaml.v3`, and
`github.com/eshu-hq/eshu-sdk/factschema` (`factschema/identity.StableID`).
Builds with `CGO_ENABLED=0` and zero Eshu core, storage, or parser
dependencies, enforced by `depguard_test.go` and
`scripts/ci/check-rulepack-deps.sh`.

## Testing

```sh
cd rulepack && GOWORK=off CGO_ENABLED=0 go test -race -count=1 ./... && GOWORK=off go vet ./...
```
