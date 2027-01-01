// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package reducer defines the reducer-sdk/v1alpha1 contract: the records an
// out-of-tree Eshu reducer plugin reads from a core-owned extension host and
// the graph intents it may return.
//
// A reducer plugin never touches Postgres or the graph. The host hands it a
// Request (claim, facts, quotas, and the declared Contract). The plugin answers
// with a stream of typed intents: NodeIntent, EdgeIntent and FindingIntent.
// The host, not the plugin, turns intents into graph writes, so a plugin cannot
// submit raw SQL or Cypher. Every intent carries an idempotency key, a
// retraction key, a truth layer, a confidence in [0,1], and provenance or
// evidence, so a retry or a replay converges on the same graph state.
//
// Admission is fail closed. Request.Validate and each Intent's Validate reject
// unknown protocol versions, malformed identifiers, raw SQL or Cypher text,
// secret-looking keys, and credential-looking values. Guard is the single
// admission rule shared by the streaming Emitter, the host-side reader and the
// offline conformance harness: it enforces the intent-count and per-intent byte
// quotas, the labels, edge types and finding kinds the manifest declared, and
// idempotency-key uniqueness.
//
// The wire framing lives in the stream subpackage, the published JSON Schemas
// in the schema subpackage, and the offline conformance harness in the
// conformance subpackage.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/runtimecontract/truth. It does not import the
// collector module; Telemetry is a deliberate copy of the collector shape, and
// scripts/ci/test-reducer-telemetry-parity.sh keeps the two in step.
package reducer
