# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/rulepack` module path.
It starts an independent version line; there is no prior tag for this path.
Candidate entries describe source changes; tag publication and production
consumer support are separate states.

## [Unreleased]

## [0.2.0] - 2027-01-01

Additive `correlation-pack/v1` DSL and `rule-pack-manifest/v1` extensions
ported from Eshu core (eshu-hq/eshu#13761) so code-metadata packs (CODEOWNERS
ownership and runtime declarations) decode, validate, hash, and evaluate the
same in the SDK as in core. Every new field is optional: packs and manifests
that do not use them decode, validate, evaluate, and hash exactly as in 0.1.0.

- `rulepack`: rollup `group_by_key` (`Rule.GroupByKey`); rollup collect
  `mode` (`RollupCollect.Mode`, `RollupCollectMode`,
  `RollupCollectUniqueValues`, `RollupCollectMaxInt`); edge composite
  endpoints `from_keys` and `to_keys` (`Output.FromKeys`, `Output.ToKeys`) as
  an exclusive alternative to `from` and `to`; and edge
  `edge_identity_keys` (`Output.EdgeIdentityKeys`), which must name required
  properties, are unique, are bounded by `HardMaxFanIn`, and are edge-only.
  New fields sit in the same canonical JSON positions as in core, so digests
  match core byte for byte.
- `rulepack/evaluator`: `Intent.FromKeys` and `Intent.ToKeys` for composite
  endpoints; edge IDs fold in `edge_identity_keys` property values so parallel
  edges between the same endpoints stay distinct (edges without them hash as
  before); `group_by_key` rollups fold subjects by (scope, key) across facts;
  `max_int` collect keeps the largest signed 64-bit integer; duplicate-content
  comparison covers composite endpoint keys.
- `rulepack/manifest`: `Entry.DeltaRetraction` (`DeltaRetraction`,
  `DeltaRetractionRepoPathFenced`, `DeltaRetractionCandidatePathsWholeRepo`),
  `Entry.AdoptLegacyOwner`, `Entry.AdoptUnownedStubLabels`,
  `Entry.RequireEdgeEndpoints`, `EdgeBinding.SourceKeys`,
  `EdgeBinding.TargetKeys`, `EdgeBinding.PreserveForeignTargetOwner`, and
  `EdgeBinding.SourceIdentityKeys`/`TargetIdentityKeys`. `source_key` and
  `target_key` are now `omitempty`. `Manifest.Validate` requires exactly one of
  the single or composite key per endpoint, a granted node label behind
  `preserve_foreign_target_owner`, `adopt_legacy_owner` behind
  `adopt_unowned_stub_labels`, and a well-formed `delta_retraction` mode.
- `rulepack/conformance`: a six-cell conformance pack and fixtures
  (`testdata/composite_edge_ownership.yaml`) covering composite endpoints and
  parallel-edge identity. That pack and the core code-metadata packs are
  pinned as testdata with the digests (and, for the conformance pack, edge
  IDs) that Eshu core computes for them.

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
