// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package docfacts owns the shared documentation-fact building blocks for
// collectors that emit the documentation_document and
// documentation_section fact kinds: typed payloads, deterministic stable
// IDs, payload encoding through the factschema encoders, and a
// collector-neutral fact envelope.
//
// The envelope's wire-facing fields line up one-to-one with
// collector.Fact, but this package deliberately does not import the
// collector module: each collector keeps a small local
// SDKFactFromEnvelope adapter (about 30 lines) that projects Envelope onto
// its own SDK wire type and drops the host-owned fields. Keeping the
// adapter local preserves the factschema module's independence from the
// collector module, which the dependency-guard test enforces.
package docfacts
