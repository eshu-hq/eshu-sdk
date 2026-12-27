// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package codegraph publishes the canonical wire contracts for Eshu's
// code-graph change-impact (detect_changes) and architectural-map
// (get_repo_map) surfaces across both local SQLite and hosted Neo4j modes.
//
// It carries:
//   - Canonical request and response DTOs hand-transcribed from Eshu core
//     PR #13400 local shapes (with self-consistency round-trip fixtures in
//     testdata/*_local_pr13400.json; automated cross-repo core-pin parity is
//     tracked in eshu-sdk#164 / eshu-mcp#159 once wirecontract/v0.3.0 is
//     published), plus additive omitempty fields for hosted multi-repo impact
//     (SymbolRecord.RepoID, DetectChangesRequest.ChangedFiles,
//     DetectChangesRequest.CommitRange, DetectChangesData.AffectedServices,
//     DetectChangesData.CrossRepoCallers).
//   - Closed vocabulary constants for stores, extractors, risk levels,
//     ADR #2222 resolution methods, capabilities, and parameter bounds.
//   - Pure request and mode-conditional TruthEnvelope validators enforcing
//     local (sqlite / local_lightweight) and hosted (neo4j) invariants.
//   - Embedded Draft 2020-12 JSON Schemas accessible via defensive-copy
//     helpers (DetectChangesSchemaJSON, GetRepoMapSchemaJSON).
//
// This package imports only the Go standard library and its parent
// github.com/eshu-hq/eshu-sdk/wirecontract package, keeping the wirecontract
// module free of external dependencies and Eshu core internal imports.
package codegraph
