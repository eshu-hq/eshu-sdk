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
//   - auth and auth/session: request-scoped auth context, permission-catalog
//     gates, sign-in policy/audit-append/login admission ports, MFA recovery
//     code generation, and browser-session cookie/timeout contracts. Keyring,
//     database, and route-policy wiring stay in core.
//   - querycontract (with fields, pagination, and rowvalue): shared query
//     wire envelopes, truth/freshness/profile vocabularies, capability
//     registry, bounded graph-read error mapping, repository-access
//     authorization, collector-list readiness, GraphQuery/ContentStore read
//     ports, sparse field projection, cursor pagination, and row decoding.
//     Query HTTP handlers and storage/graph drivers stay in core.
//
// The module must never depend on Eshu core, on any sibling eshu-sdk
// module, or on parser/collector/reducer/storage code. The dependency
// guard (depguard_test.go and scripts/ci/check-runtimecontract-deps.sh)
// enforces that boundary. Core replaces its own definitions with aliases
// of these packages in the follow-up AC3 change, so every exported name,
// JSON tag, and string value here is copied byte-for-byte from core.
package runtimecontract
