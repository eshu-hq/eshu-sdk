# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/rulepack` module path.
It starts an independent version line; there is no prior tag for this path.
Candidate entries describe source changes; tag publication and production
consumer support are separate states.

## [Unreleased]

## [0.1.0] - 2027-01-01

Initial standalone `correlation-pack/v1` declarative rule-pack contract,
pure evaluator, host manifest decoder, correlation model, and offline
six-cell conformance suite extracted from Eshu core so `eshu`, `eshu-cli`,
`eshu-api`, and `eshu-registry` CI share one single source of truth without
importing Eshu core internals or requiring Docker.

- `rulepack` root package: typed `correlation-pack/v1` document (`Pack`,
  `Metadata`, `Input`, `Index`, `Rule`, `JoinSpec`, `RollupClass`,
  `RollupCollect`, `ForEach`, `Expr` including `join_list` and `map_kv`,
  `StableID`, `Normalizer`, `Predicate`, `Output`, `Retraction`, `Limits`),
  closed enums (`DuplicatePolicy`, `NormCIDRCanonical`, `NormPortToken`) and
  truth-level scale (`CoreTruthCeiling`, `TruthLevel`, `WeakerOf`), hard bounds
  (`HardMaxRules`, `HardMaxMatches`, `HardMaxForEach`, `HardMaxIntents`,
  `HardMaxExpressionDepth`, `HardMaxInputFacts`, `HardMaxRecords`, etc.),
  strict YAML/JSON `Decode`, `Pack.Normalized`, `Pack.Validate`,
  `CheckAnchoredRE2`, and canonical SHA-256 `Pack.Digest`.
- `rulepack/model`: shared candidate admission lifecycle vocabulary
  (`CandidateState`, `RejectionReason`, `EvidenceAtom`, `Candidate`, and
  finite-range `ConfidenceInRange`).
- `rulepack/evaluator`: pure, deterministic, order-independent evaluator
  (`Evaluate`, `EvaluateForScope`) with three-valued fail-closed predicates,
  bounded joins/rollups/aggregates, duplicate-policy collapse
  (`first_writer_wins`, `last_writer_wins`, `max_source_order_key`), list
  properties (`join_list`, `map_kv`), `cidr_canonical` and `port_token`
  normalizers, tie-policy abstention, truth-ceiling clamping, and
  `factschema/identity.StableID` field hashing.
- `rulepack/manifest`: strict `rule-pack-manifest/v1` decoder
  (`DecodeManifest`, `Manifest`, `Entry` with `publish_keyspace`,
  `publish_phase`, and `retract_nodes`, `Grants`, `EdgeBinding`,
  `PropertyType`, `Manifest.Validate`).
- `rulepack/conformance`: offline, Docker-free six-cell conformance suite
  (`schema-validation`, `positive-admission`, `negative-suppression`,
  `ambiguous-abstention`, `determinism`, `retraction-lifecycle`) with shard
  partitioning (`Shard`, `ParseShard`, `Cells`), companion fixture discovery,
  synthetic invalid pack probes, and an optional `RetractionHook` for
  storage/writer verification layers.
- Production and test dependency guards (`depguard_test.go`,
  `scripts/ci/check-rulepack-deps.sh`, and seeded RED/GREEN
  `scripts/ci/test-rulepack-depguard.sh`) enforcing a `CGO_ENABLED=0` closure
  of stdlib, `factschema`, and `gopkg.in/yaml.v3` only.
