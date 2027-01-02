// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package conformance executes the offline, Docker-free six-cell conformance
// suite for collector-pack/v1 packs: schema-validation, positive-emission,
// negative-suppression, redaction-and-secret-safety, determinism, and
// pagination-and-bounds.
//
// Every HTTP exchange replays from a recorded cassette through the engine's
// HTTPDoer seam, so Run never opens a network connection. Cassette exchanges
// are stateless: each request must match exactly one exchange, and an
// unmatched or ambiguous request fails the case.
//
// Run accepts either a multi-pack corpus (Options.CorpusDir or an in-memory
// Options.Corpus) or a single pack (Options.PackPath) with companion fixtures
// from Options.FixturesPath or discovered beside the pack. Single-pack mode
// backs `eshu collector-pack test <pack> [--fixtures <dir>]`; when the
// fixtures list no invalid packs, the schema cell derives six invalid
// mutations of the target pack.
package conformance
