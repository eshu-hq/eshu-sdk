// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package conformance is the offline conformance harness for reducer-sdk
// plugins.
//
// Run takes a Manifest, one or more fixture requests, and a ReduceFunc (the
// plugin's reduce logic called in process) and returns a Report whose
// SchemaVersion is eshu.extension.conformance.v1. It performs no network,
// filesystem, database or subprocess I/O, so it is safe to call from a unit
// test or a CI job.
//
// For each fixture the harness checks the manifest, the request, and every
// returned intent against reducer.Guard. Findings name the failing rule:
// duplicate idempotency keys, missing retraction keys, a bad truth layer or
// confidence, raw SQL or Cypher, secret-looking keys, labels, edge types or
// finding kinds the manifest did not declare, and quota breaches. The harness
// then replays the fixture with its facts in several deterministic orders and
// compares the canonical intent sets, which proves order independence, and
// re-runs the reducer on identical input to prove idempotent re-emission.
// A fixture with fewer than two facts cannot prove order independence and
// produces a non-blocking determinism_unverified advisory instead.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/reducer.
package conformance
