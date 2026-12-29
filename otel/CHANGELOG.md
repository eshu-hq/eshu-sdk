# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/otel` module path. It starts
an independent version line; there is no prior tag for this path.

## [0.1.0] - 2026-12-29

### Added

- `BootstrapService` and `ServiceRuntime` for long-running Eshu services:
  private-registry Prometheus `/metrics` handler with `service_name` and
  `service_namespace` constant labels, optional OTLP gRPC/HTTP metrics and
  traces when `OTEL_EXPORTER_OTLP_ENDPOINT` is configured (zero-overhead no-op
  when unset), global W3C `TraceContext` + `Baggage` propagation, and canonical
  `telemetrycontract.NewLoggerWithWriter` logging.
- `BootstrapCollector` and `CollectorRuntime` for short-lived `--sdk-stdio`
  collectors: W3C `traceparent`/`tracestate` extraction from
  `collector.Request.TraceContext` (falling back to `TRACEPARENT`/`TRACESTATE`),
  in-process `sdkmetric.ManualReader` with `CollectTelemetry` and
  `ConvertResourceMetrics` converting monotonic counters and explicit-bucket
  histograms into validated `*collector.Telemetry` deltas, optional OTLP span
  export with bounded non-fatal shutdown (`DefaultCollectorShutdownTimeout` =
  `500ms`), and canonical JSON logging on `stderr`.
- HTTP and W3C trace propagation helpers: `NewPropagator`, `WrapHTTPHandler`,
  `NewHTTPTransport`, `NewHTTPClient`, `InjectTraceContext`,
  `ExtractTraceContext`, and `ExtractTraceContextFromEnv`.
- Production and test dependency guards (`depguard_test.go`,
  `boundary_test.go`, `scripts/ci/check-otel-deps.sh`, and seeded RED/GREEN
  `scripts/ci/test-otel-depguard.sh`) enforcing isolation from Eshu core,
  companion services, database/graph clients, parsers, and unrelated sibling
  SDK modules.
