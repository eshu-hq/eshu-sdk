// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package runtimecontract is the root of the zero-parser shared runtime
// and query contract module. It holds no code; the contracts live in the
// subpackages, whose paths mirror the Eshu core packages they were ported
// from (go/internal/<path> at the core commit recorded in
// docs/provenance.md):
//
//   - truth, scope (with selection and org/shard), governanceaudit,
//     codeprovenance, buildinfo, tfstatewarning: pure value contracts.
//   - graph and graph/edgetype: the read-side graph leaf (Cypher value
//     types, infra search-key constants, constraint label sets) and the
//     edge-type registry. Graph schema DDL and writers stay in core.
//   - status and its subpackages: the operator status report shapes and
//     the Reader seam. Storage implementations stay in core.
//   - telemetrycontract (with observability and thirdparty): the frozen
//     telemetry name/attribute vocabulary and structured logging helpers.
//     Instruments and provider wiring stay in core.
//
// The module must never depend on Eshu core, on any sibling eshu-sdk
// module, or on parser/collector/reducer/storage code. The dependency
// guard (depguard_test.go and scripts/ci/check-runtimecontract-deps.sh)
// enforces that boundary. Core replaces its own definitions with aliases
// of these packages in the follow-up AC3 change, so every exported name,
// JSON tag, and string value here is copied byte-for-byte from core.
package runtimecontract
