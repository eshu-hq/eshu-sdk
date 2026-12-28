# wirecontract/codegraph

Canonical wire contracts, closed vocabularies, mode-conditional truth
validators, and embedded Draft 2020-12 JSON Schemas for Eshu's code-graph
`detect_changes` and `get_repo_map` surfaces.

## Surface

| Group | Symbols |
| --- | --- |
| DTOs | `LineRange`, `ChangedFile`, `SymbolRecord`, `TraversalHit`, `ChangedSymbolImpact`, `DetectChangesSummary`, `DetectChangesRequest`, `DetectChangesData`, `RepoMapRequest`, `RepoMapData`, `RepoMapHub`, `ModuleCluster` |
| Vocabularies | `StoreSQLite`, `StoreNeo4j`, `ExtractorGoAST`, `ExtractorTreeSitter`, `ExtractorLexical`, `ExtractorSCIP`, `RiskLow`, `RiskMedium`, `RiskHigh`, `Resolution*`, `IsLocalResolutionMethod`, `IsValidResolutionMethod`, `Capability*`, request/budget bounds |
| Validators | `ValidateDetectChangesRequest`, `ValidateRepoMapRequest`, `ValidateDetectChangesTruth`, `ValidateRepoMapTruth`, `ErrInvalidArgument`, `ErrInvalidTruth` |
| Embedded Schemas | `DetectChangesSchemaJSON`, `RepoMapSchemaJSON`  (defensive copies; deprecated alias `GetRepoMapSchemaJSON`) |

## Mode Invariants

- **Local (`store == "sqlite"` or `profile == "local_lightweight"`):**
  `truth.backend` must be empty, `truth.basis` must not be
  `authoritative_graph`, `truth.capability` must be `localgraph.*`, and
  `truth.level` must be `derived`, `partial`, or `fallback`.
- **Hosted (`store == "neo4j"`):**
  `truth.capability` must be `codegraph.*`, `truth.profile` must not be
  `local_lightweight`, `truth.basis` may be `authoritative_graph`,
  `semantic_facts`, `content_index`, or `hybrid`, and `truth.backend` may be
  `neo4j`.

Standard library plus parent `github.com/eshu-hq/eshu-sdk/wirecontract` only.
Run `GOWORK=off go test -race -cover./codegraph` from `wirecontract/`.
