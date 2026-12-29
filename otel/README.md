# github.com/eshu-hq/eshu-sdk/otel

Canonical OpenTelemetry, Prometheus, W3C trace propagation, `otelhttp`, and
structured JSON logging bootstrap module for Eshu services and short-lived
`--sdk-stdio` collectors (ADR-0006).

## Why a separate module

`runtimecontract` is API-only and `collector` carries only `gopkg.in/yaml.v3`.
Keeping OpenTelemetry SDK, OTLP gRPC/HTTP exporters, `otelhttp`, and
`prometheus/client_golang` in `github.com/eshu-hq/eshu-sdk/otel` lets services
and collectors opt into live telemetry without bloating contract-only consumers.

## Public surface

- **Long-running services:** `BootstrapService(ctx, ServiceConfig)` creates a
  private `prometheus.NewRegistry()` (never polluting `prometheus.DefaultRegisterer`)
  with `service_name` and `service_namespace` constant resource labels, wires
  optional OTLP gRPC or HTTP metric/trace exporters when
  `OTEL_EXPORTER_OTLP_ENDPOINT` (or `ServiceConfig.OTLPEndpoint`) is set,
  installs the global W3C `TraceContext` + `Baggage` propagator, and returns
  `ServiceRuntime` (`Logger`, `MetricsHandler()`, `Meter(...)`, `Tracer(...)`,
  idempotent `Shutdown(ctx)`).
- **Short-lived `--sdk-stdio` collectors:** `BootstrapCollector(ctx, CollectorConfig, req)`
  extracts W3C `traceparent`/`tracestate` from `req.TraceContext` (falling back
  to `TRACEPARENT`/`TRACESTATE` env vars), attaches an in-process
  `sdkmetric.ManualReader` with `CollectTelemetry(ctx)` converting metric
  snapshots into validated `*collector.Telemetry` deltas for
  `collector.Result.Telemetry` (or `stream.Terminal.Telemetry`), wires optional
  OTLP trace export with bounded non-fatal shutdown (default `500ms`), and
  emits canonical JSON logs to `stderr`.
- **HTTP & W3C helpers:** `NewPropagator`, `WrapHTTPHandler`,
  `NewHTTPTransport`, `NewHTTPClient`, `InjectTraceContext`,
  `ExtractTraceContext`, `ExtractTraceContextFromEnv`, and
  `ConvertResourceMetrics`.

## Verification

```sh
cd otel
GOWORK=off go test -race -count=1 ./...
GOWORK=off go vet ./...
GOWORK=off golangci-lint run ./...
```

See [docs/reference/telemetry.md](../docs/reference/telemetry.md) for the full
operator and developer reference, and
[docs/guides/wire-up-a-collector.md](../docs/guides/wire-up-a-collector.md) for
a complete stdio collector example.
