// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package codegraph publishes the canonical wire contracts for Eshu's
// code-graph change-impact (detect_changes) and architectural-map
// (get_repo_map) surfaces across both local SQLite and hosted Neo4j modes.
//
// It carries:
//   - Canonical request and response DTOs matching local SQLite shapes (with
//     self-consistency round-trip fixtures in testdata/), plus additive
//     omitempty fields for hosted multi-repo impact (SymbolRecord.RepoID,
//     DetectChangesRequest.ChangedFiles, DetectChangesRequest.CommitRange,
//     DetectChangesData.AffectedServices, DetectChangesData.CrossRepoCallers).
//   - Closed vocabulary constants for stores, extractors, risk levels,
//     code-provenance resolution methods, capabilities, and parameter bounds.
//   - Pure request and mode-conditional TruthEnvelope validators enforcing
//     local (sqlite / local_lightweight) and hosted (neo4j) invariants.
//   - Embedded Draft 2020-12 JSON Schemas accessible via defensive-copy
//     helpers (DetectChangesSchemaJSON, RepoMapSchemaJSON, and deprecated
//     alias GetRepoMapSchemaJSON).
//
// This package imports only the Go standard library and its parent
// github.com/eshu-hq/eshu-sdk/wirecontract package, keeping the wirecontract
// module free of external dependencies and Eshu core internal imports.
package codegraph
