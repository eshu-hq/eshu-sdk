// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package stream implements the reducer-sdk/v1alpha1 NDJSON wire protocol for
// out-of-tree Eshu reducer plugins.
//
// A plugin reads one JSON reducer.Request from stdin and writes line-delimited
// JSON frames to stdout: zero or more node_intent, edge_intent, finding_intent
// and status frames, then exactly one closing terminal frame. Every frame
// carries a strictly monotonic 1-based seq. The terminal frame records the
// exact intent and status counts, the claim, the generation, the result state,
// optional share-safe metadata, and optional telemetry.
//
// Plugins call Run with a Handler that streams through the mutex-protected
// Emitter. The Emitter encodes each frame, checks its size, and only then asks
// reducer.Guard to admit the intent, so an oversize frame never consumes a
// quota slot. Hosts consume stdout incrementally with Read, which applies the
// same Guard, verifies the terminal counts, and checks claim binding.
//
// Decoding uses DisallowUnknownFields and UseNumber, and every read is bounded
// by DefaultMaxRequestBytes or DefaultMaxFrameBytes. Errors are typed sentinels
// and never echo request or frame content.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/reducer.
package stream
