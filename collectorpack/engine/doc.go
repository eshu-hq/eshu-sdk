// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package engine executes a validated collector-pack/v1 pack against one
// allowlisted HTTPS API and returns canonical factschema envelopes.
//
// Run is the only entry point. It re-validates the pack, checks the base URL
// against the pack's SSRF allowlist, reads credentials only through
// RunOptions.EnvLookup (nil denies every lookup), and then reads every plain
// endpoint in declared order followed by every fan-out endpoint. Each
// endpoint applies degrade rules before retries, clamps Retry-After, pages
// through one of the five closed pagination modes with loop detection and a
// max_pages stop, and enforces max_response_bytes. Mappings then turn items
// into facts through the closed transform and three-valued predicate sets.
//
// Output is deterministic: facts sort by (kind, stable key, payload JSON),
// warnings sort and collapse, and fan-out results keep source order. Every
// payload must pass the SDK share-safe key rules and its factschema JSON
// Schema, and the whole result is scanned for the run's secrets before it is
// returned. Any failure returns an empty result and a wrapped sentinel error.
package engine
