// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package evaluator runs a validated correlation-pack/v1 pack over a set of
// facts and returns deterministic admission decisions and write intents.
//
// Evaluate is a pure function of the pack and the set of facts. Facts are
// sorted by (Kind, ScopeID, ID) before any rule runs, so input order never
// matters, and the caller's slice is not modified.
//
// Every candidate ends in one of eight states: admitted, rejected,
// provisional, ambiguous, missing_evidence, conflict, stale, or superseded.
// The evaluator fails closed. A condition whose evidence is missing or
// unparseable is unknown, and unknown never admits: an aggregate over a list
// is unknown for an empty, absent, non-list, or over-bound list, and a
// proven false still outweighs an unknown element. Equal-confidence
// competitors abstain as ambiguous; the evaluator never breaks a tie by
// identifier order.
//
// Truth is capped three ways: by the core ceiling, by the pack ceiling, and by
// the weakest evidence tier among the facts a decision used. Decisions record
// when a declared level was clamped.
//
// Evaluate emits one admission_decision intent per decision and node, edge,
// node_properties, or finding intents for admitted decisions. Every intent
// carries the pack name, version, digest, the matched rules, the truth level,
// and a retraction key. An admitted decision whose outputs cannot all be
// resolved is downgraded to missing_evidence and emits no partial write set.
// An edge output with from_keys or to_keys fills Intent.FromKeys or
// Intent.ToKeys and sets From or To to the sorted "key=value" parts joined by
// NUL; an edge with edge_identity_keys folds those property values into its
// ID so parallel edges between the same endpoints stay distinct.
//
// A rollup with group_by_key groups subjects and items by (scope, key) across
// facts instead of by (scope, fact), so repeated observations of one logical
// key fold into one decision. A collect entry in max_int mode keeps the
// largest signed 64-bit integer across matching items and skips values that
// do not parse.
//
// Failures that are not evidence problems return an error and no partial
// result: ErrInvalidFact, ErrInputLimit, ErrIntentLimit, ErrIntentCollision,
// and rulepack.ErrInvalid. Evaluate does no I/O and holds no state between
// calls.
package evaluator
