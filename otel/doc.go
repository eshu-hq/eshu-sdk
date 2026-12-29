// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package otel provides canonical OpenTelemetry, Prometheus, W3C trace
// propagation, HTTP instrumentation, and structured JSON logging bootstrap
// helpers for Eshu services and short-lived stdio collectors.
//
// Long-running services call BootstrapService to obtain a private-registry
// Prometheus /metrics handler, optional OTLP gRPC or HTTP metric and trace
// export (no-op when OTEL_EXPORTER_OTLP_ENDPOINT is unset), global W3C
// TraceContext + Baggage propagation, and a canonical
// telemetrycontract.NewLogger.
//
// Short-lived --sdk-stdio collectors call BootstrapCollector to extract W3C
// trace context from collector.Request.TraceContext (or TRACEPARENT/TRACESTATE
// environment variables), record in-process metrics via sdkmetric.ManualReader
// for serialization into collector.Result.Telemetry, export optional OTLP
// spans with a bounded non-fatal shutdown timeout (default 500ms), and emit
// canonical JSON logs to stderr.
//
// This module intentionally isolates OpenTelemetry SDK, exporter, and
// Prometheus client dependencies so runtimecontract and collector remain lean.
package otel
