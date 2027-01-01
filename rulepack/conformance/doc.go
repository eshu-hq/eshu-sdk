// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package conformance executes the offline, Docker-free six-cell conformance
// suite for correlation-pack/v1 rule packs: schema-validation,
// positive-admission, negative-suppression, ambiguous-abstention, determinism,
// and retraction-lifecycle.
//
// Callers such as eshu-cli and community pack CI can validate a standalone
// pack and its companion fixtures offline via Run(ctx, Options{PackPath: ...,
// FixturesPath: ...}) with zero Docker or Eshu core dependencies. Callers such
// as Eshu core can also pass an in-memory Corpus and a RetractionHook to layer
// storage or writer verification on top of the six pure cells.
package conformance
