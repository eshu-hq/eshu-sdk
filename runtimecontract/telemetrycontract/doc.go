// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package telemetrycontract holds the frozen Go data-plane telemetry
// vocabulary: namespace, span-name, metric-dimension, and log-key
// constants, their bounded label values, the Attr* helpers and exported
// vocabularies that go with them
// (VulnerabilitySuppressionMutationOutcomes, AttrLanguage, AttrStage,
// AttrSourceTool), the Bootstrap settings, and the structured loggers.
//
// It is the contract leaf of Eshu core's go/internal/telemetry, ported
// at the core commit recorded in docs/provenance.md: core's contract.go
// (split into the contract_*.go and bootstrap.go files here), the whole
// go/internal/telemetry/contract family (flattened into this package,
// z_/zz_/zzz_/zzzz_ filename prefixes kept for history; see
// observability and thirdparty for the two subpackages), and logging.go.
// Every constant name and value is copied byte-for-byte, including the
// frozen InstrumentationScopeName string. Core aliases these names in
// the AC3 follow-up.
//
// This package holds declarations and pure helpers only. It registers
// nothing: it has no func init() and does not append to any ordered
// slice. Instruments, providers, OTEL exporters, and the ordered
// registration slices stay in core's telemetry package, so a standalone
// consumer creates its own tracer/meter with these names and never
// links the OTEL SDK through this module.
package telemetrycontract
