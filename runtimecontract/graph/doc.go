// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package graph is the read-side leaf of Eshu core's go/internal/graph,
// ported at the core commit recorded in docs/provenance.md. It carries
// only what query code needs without the graph write path: Cypher
// statement and executor value types, the entity merge statement
// builder, Cypher identifier validation, the infra search-key
// constants, and the uid/id uniqueness-constraint label sets.
//
// Schema DDL, batch writers, the index-key guard, and the anchor,
// capture, and legacy subpackages stay in core. The label sets in
// constraint_labels.go are the literal projection of core's DDL-derived
// sets; core aliases this package after AC3 and keeps its DDL tests as
// the drift check.
package graph
