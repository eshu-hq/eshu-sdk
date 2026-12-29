# Telemetry reference (`eshu-sdk/otel`)

`github.com/eshu-hq/eshu-sdk/otel` provides the canonical OpenTelemetry,
Prometheus, W3C trace propagation, `otelhttp`, and structured JSON logging
bootstrap for Eshu services and short-lived `--sdk-stdio` collectors (ADR-0006).

`runtimecontract/telemetrycontract` stays OpenTelemetry API-only, and
`collector` stays dependency-free of OpenTelemetry and Prometheus. Services and
collectors opt into live exporters by importing `github.com/eshu-hq/eshu-sdk/otel`.

## Long-running services (`BootstrapService`)

Use `otel.BootstrapService(ctx, cfg)` in HTTP, gRPC, or worker daemons:

```go
rt, err := sdkotel.BootstrapService(ctx, sdkotel.ServiceConfig{
    ServiceName:    "eshu-api",
    ServiceVersion: version,
    Component:      "api",
    RuntimeRole:    "serve",
})
if err != nil {
    return err
}
defer rt.Shutdown(shutdownCtx)

mux.Handle("/metrics", rt.MetricsHandler())
```

What `BootstrapService` configures:

- **Private Prometheus registry:** allocates a fresh `prometheus.NewRegistry()`
  (never mutating `prometheus.DefaultRegisterer`), registers Go and process
  collectors unless `DisableRuntimeCollectors` is true, and attaches
  `service_name` and `service_namespace` as constant Prometheus labels on OTEL
  metrics so Grafana dashboards filter reliably.
- **Optional OTLP export:** enabled only when `ServiceConfig.OTLPEndpoint` or
  `OTEL_EXPORTER_OTLP_ENDPOINT` is non-empty. Supports `grpc` (default) and
  `http/protobuf` via `ServiceConfig.OTLPProtocol` or
  `OTEL_EXPORTER_OTLP_PROTOCOL`, plus `ServiceConfig.OTLPInsecure` or
  `OTEL_EXPORTER_OTLP_INSECURE=true` for bare `host:port` endpoints. When unset,
  no OTLP exporters or periodic export goroutines are started.
- **Global W3C propagation:** installs `propagation.TraceContext{}` +
  `propagation.Baggage{}` via `otel.SetTextMapPropagator` alongside global
  `TracerProvider` and `MeterProvider` (opt out in isolated tests with
  `DisableGlobalProviders: true`).
- **HTTP instrumentation:** wrap inbound servers with `otel.WrapHTTPHandler`
  and outbound clients with `otel.NewHTTPTransport` / `otel.NewHTTPClient`.
- **Canonical JSON logging:** returns `rt.Logger` configured via
  `telemetrycontract.NewLoggerWithWriter` on `os.Stderr` (or `cfg.LogWriter`).

## Short-lived `--sdk-stdio` collectors (`BootstrapCollector`)

Short-lived collector subprocesses cannot host a scrape port and must not stall
on unreachable OTLP endpoints. Use `otel.BootstrapCollector(ctx, cfg, req)`:

```go
ctx, rt, err := sdkotel.BootstrapCollector(ctx, sdkotel.CollectorConfig{
    ServiceName: "eshu-collector-example",
}, req)
if err != nil {
    return collector.Result{}, err
}
defer rt.Shutdown(context.Background())

// ... record metrics on rt.Meter("") and spans on rt.Tracer("") ...
tel, err := rt.CollectTelemetry(ctx)
if err != nil {
    return collector.Result{}, err
}
res.Telemetry = tel
```

What `BootstrapCollector` configures:

- **W3C trace extraction:** extracts parent `traceparent`/`tracestate` from
  `req.TraceContext`, falling back to `TRACEPARENT` and `TRACESTATE` environment
  variables. Hosts invoking collectors populate `req.TraceContext` with
  `otel.InjectTraceContext(ctx)`.
- **In-process metric relay (`ManualReader`):** `rt.Meter(...)` records into an
  in-process `sdkmetric.ManualReader`. Calling `rt.CollectTelemetry(ctx)` (or
  `otel.ConvertResourceMetrics(rm)`) converts monotonic counters (`Int64Counter`,
  `Float64Counter`) and explicit-bucket histograms (`Int64Histogram`,
  `Float64Histogram`) into a deterministically ordered, validated
  `*collector.Telemetry` delta snapshot ready for `collector.Result.Telemetry`
  (v1alpha1–v1alpha3) or `stream.Terminal.Telemetry` (v1alpha4).
- **Bounded non-fatal OTLP trace shutdown:** when `OTEL_EXPORTER_OTLP_ENDPOINT`
  is set, child spans export over OTLP with retry disabled and a bounded
  `ShutdownTimeout` (default `DefaultCollectorShutdownTimeout` = `500ms`).
  `rt.Shutdown(ctx)` logs any flush timeout or transport error to `stderr` at
  `WARN` level and returns `nil` so telemetry issues never fail a collection run.
- **Canonical `stderr` logging:** `rt.Logger` writes canonical JSON to
  `os.Stderr` (never `os.Stdout`, which owns the collector wire protocol).

## Wire contract bounds (`collector.TraceContext` and `collector.Telemetry`)

Both fields are additive (`omitempty`) across `v1alpha1`–`v1alpha4`. Hosts and
collectors enforce strict fail-closed bounds via `Request.Validate`,
`Telemetry.Validate`, `Validator.ValidateResult`, and `stream.Terminal.Validate`:

| Bound | Constant | Limit |
| --- | --- | --- |
| Total counter + histogram series per result | `collector.MaxTelemetrySeries` | `256` |
| Labels per series | `collector.MaxTelemetryLabels` | `12` |
| Metric name length (`^[a-z][a-z0-9_.]*[a-z0-9]$`, no `..`) | `collector.MaxTelemetryMetricNameLen` | `128` bytes |
| Label key length (`^[a-z]([a-z0-9_.]*[a-z0-9])?$`, non-sensitive) | `collector.MaxTelemetryLabelKeyLen` | `64` bytes |
| Label value length (no ASCII control chars) | `collector.MaxTelemetryLabelValueLen` | `128` bytes |
| Unit length (printable non-whitespace ASCII) | `collector.MaxTelemetryUnitLen` | `32` bytes |
| Explicit histogram upper bounds | `collector.MaxTelemetryHistogramBuckets` | `64` |
| W3C `tracestate` length | `collector.MaxTracestateLen` | `512` bytes |

Additional invariants:

- Counter deltas must be finite and `>= 0`; NaN/Inf and negative deltas fail
  with `collector.ErrInvalidTelemetry`.
- Histogram `Bounds` must be finite and strictly increasing; `len(BucketCounts)`
  must equal `len(Bounds) + 1`; `Sum` must be finite; `Count` must equal the
  overflow-checked sum of `BucketCounts`.
- Label keys matching `collector.IsSensitiveKeyName` (such as `token`, `secret`,
  `password`, `api_key`, `authorization`) fail closed.
- Duplicate `(name, labels)` series within `Counters` or `Histograms` fail closed.

## Canonical JSON logging (`telemetrycontract.TraceHandler`)

`telemetrycontract.NewLogger` and `NewLoggerWithWriter` emit canonical JSON log
lines with top-level `timestamp`, `severity_text`, `message`, `service_name`,
`service_namespace`, `component`, and `runtime_role`. When `ctx` carries a valid
OTEL span context, `TraceHandler` injects `trace_id`, `span_id`, and
`severity_number` at the **top level** of the JSON object even when `WithGroup`
is used, and clones attribute slices in `WithAttrs` so sibling child loggers
never alias state.

## Environment variables

| Variable | Effect |
| --- | --- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Enables OTLP export when non-empty (overridden by `OTLPEndpoint`). |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | `grpc` (default) or `http/protobuf` (overridden by `OTLPProtocol`). |
| `OTEL_EXPORTER_OTLP_INSECURE` | Set `true` for plaintext bare `host:port` endpoints (overridden by `OTLPInsecure`). |
| `TRACEPARENT` / `TRACESTATE` | Fallback W3C trace context for `BootstrapCollector` when `req.TraceContext` is absent. |
