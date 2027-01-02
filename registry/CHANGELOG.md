# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/registry` module path.
It starts an independent version line; there is no prior tag for this path.
Candidate entries describe source changes; tag publication and production
consumer support are separate states.

## [Unreleased]

- Reserve `lifecycleChannel: first-party` to `publisher: eshu-hq` and exempt
  those entries from `Options.ReservedFactKinds`, dotted-namespace, and
  cross-first-party uniqueness checks for canonical fact kinds during offline
  index verification (still rejecting intra-entry duplicates), while keeping all
  non-first-party entries fail-closed against reserved kinds, undotted kinds,
  and cross-entry fact-kind collisions.

## [0.1.0] - 2027-01-01

Initial standalone `eshu.dev/community-extension-index/v1alpha1` extension
registry index schema, strict YAML decoder, publisher namespace check, and
offline verifier extracted from Eshu core so `eshu`, `eshu-cli`, `eshu-api`,
and `eshu-registry` CI validate community collector and rule-pack index
entries with one shared contract.

- Index schema and constants: `Index`, `Entry`, `ArtifactRef`, `FactClaim`,
  `EmittedGraph`, `ConsumerContracts`, `ReducerContract`, `Telemetry`,
  `SourceRef`, `ReviewRef`, `Provenance`, `ConformanceProof`, `Publication`,
  `CompatibilityBadge`, `Revocation`, `IssueCode` (`Issue*` constants),
  `Issue`, `Report`, lifecycle channel constants, component-type constants,
  and publication/badge constants.
- Strict YAML decoding via `DecodeIndex(data []byte) (Index, error)` with
  `KnownFields(true)`, single-document enforcement, and `MaxIndexBytes` cap.
- Offline validation via `Validate(Index)` and
  `ValidateWithOptions(Index, Options)` with parameterized
  `Options.ReservedFactKinds` for core-owned fact-kind reservation and
  `factschema/docfacts.ValidSourceConfidence` for source-confidence checks.
- Publisher namespace authorization helpers `PublisherNamespaceGranted` and
  `ValidatePublisherNamespace`.
- Production and test dependency guards (`depguard_test.go`,
  `scripts/ci/check-registry-deps.sh`, and seeded RED/GREEN
  `scripts/ci/test-registry-depguard.sh`) enforcing a `CGO_ENABLED=0` closure
  of stdlib, `factschema`, `golang.org/x/mod`, and `gopkg.in/yaml.v3` only.
