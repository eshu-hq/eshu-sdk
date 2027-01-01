// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package manifest defines the rule-pack-manifest/v1 document shape, strict
// YAML decoder, and structural helpers used to wire declarative rule packs
// into a host reducer.
//
// A pack document says what to correlate; a manifest says where each pack runs
// (domain, worker lane, readiness gate), which graph labels and edge types it
// is granted to emit, how edge endpoints bind to labels and identity keys, and
// which digest the operator pinned.
//
// Manifest.Validate checks only host-independent structure. Host policy, such
// as which packs may adopt legacy owners, which labels are eligible stub
// labels, identity-key registries, and graph property-name grammar, stays with
// the host that compiles the manifest.
package manifest
