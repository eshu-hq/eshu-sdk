# rulepack/conformance

`github.com/eshu-hq/eshu-sdk/rulepack/conformance` runs the Docker-free
six-cell conformance suite for `correlation-pack/v1` rule packs:

1. `schema-validation` — strict YAML/JSON decode, validation, digest stability,
   and invalid/unbounded pack rejection.
2. `positive-admission` — admitted decisions, graph writes, expected intent
   kinds, and truth-ceiling clamping.
3. `negative-suppression` — zero graph writes on near-miss, missing-evidence,
   or stale cases, while keeping `admission_decision` records visible.
4. `ambiguous-abstention` — zero graph writes on competing candidates with
   bounded `CompetingWith`.
5. `determinism` — byte-identical decision/intent digests across reversed and
   seeded-shuffle fact permutations.
6. `retraction-lifecycle` — obsolete retraction keys removed, sibling writes
   preserved, and steady-state replay idempotent.

## Exported surface

- Cell constants: `CellSchemaValidation`, `CellPositiveAdmission`,
  `CellNegativeSuppression`, `CellAmbiguousAbstention`, `CellDeterminism`,
  `CellRetractionLifecycle`
- Runner: `Run(ctx, Options) (Report, error)`, `Cells(Shard) []string`,
  `ParseShard(string) (Shard, error)`, `ReadCorpus(path string) (Corpus, error)`
- Types: `Options`, `Shard`, `SuiteStatus`, `CellResult`, `Report`, `Corpus`,
  `Case`, `RetractCase`, `FactFixture`, `RetractionHook`, `RetractionEvent`

## Dependencies

Depends only on `rulepack`, `rulepack/model`, `rulepack/evaluator`,
`gopkg.in/yaml.v3`, and the Go standard library. Zero Docker or database
dependencies. Core graph label/edge allowlist and Cypher-writer fence checks
are outside this offline runner and stay in Eshu core via `Options.RetractionHook`.
