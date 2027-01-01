// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package stream implements the additive collector-sdk/v1alpha4 NDJSON
// streaming wire protocol for out-of-tree Eshu collectors.
//
// Admission boundary: collector-sdk/v1alpha4 is admitted on this streaming
// collector/stream surface (together with collector.Request.Validate,
// collector.Validator.NewStreamValidator, the collector/conformance manifest and
// fixture validator, and the committed v1alpha4 JSON Schemas described by
// collector.JSONSchemaV1Alpha4 and collector.RequestJSONSchemaV1Alpha4).
// Single-shot and paged surfaces — collector/command, collector/entrypoints, and
// the published v1alpha1–v1alpha3 JSON schemas — remain scoped to v1alpha1–v1alpha3.
//
// Streaming collectors (such as git repository collectors whose fact and
// content streams exceed a single JSON stdout response and cannot safely repeat
// collection via collector-sdk/v1alpha3 pagination) read one JSON
// collector.Request from stdin and write line-delimited JSON (NDJSON) frames
// to stdout: zero or more "fact" and "status" frames followed by exactly one
// closing "terminal" frame.
//
// Every frame carries a strictly monotonic 1-based sequence number. The closing
// terminal frame records the exact fact and status frame counts, claim,
// generation, result state, and optional share-safe bounded metadata. Both
// Emitter.EmitTerminal and Read enforce result-state status requirements
// (matching collector.Validator) and claim binding.
//
// Satellite collectors invoke Run with a Handler that streams records through
// the mutex-protected Emitter. Core hosts consume stdout incrementally with
// Read, pairing ReadOptions.ExpectedClaim with
// collector.Validator.NewStreamValidator(claim) so ValidateFact and
// ValidateStatus validate every frame inline without buffering the full stream
// in memory.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/collector.
package stream
