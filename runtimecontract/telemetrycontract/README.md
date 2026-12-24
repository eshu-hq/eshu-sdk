# Telemetry Contract

`telemetrycontract` is the contract leaf of Eshu core's
`go/internal/telemetry`: the per-family span name, metric-dimension,
and log-key declarations (admission decisions, Azure relationships,
bootstrap ingestion, CI/CD, collector runs, graph reads, Kubernetes,
language query, package registry, query spans, scanner worker,
security alerts, semantic extraction, service catalog, supply chain,
vulnerability intelligence, incident context, observability coverage,
secrets/IAM, work-item evidence, generation lifecycle, changed-since
reads, and more), plus the `observability/` (Grafana, Loki,
Prometheus/Mimir, Tempo) and `thirdparty/` (Jira, PagerDuty, Vault)
families, the `Bootstrap` settings, and the trace-correlated JSON
loggers from `logging.go`.

Declarations only: string constants, bounded label values, and the
`Attr*` helpers each family needs. No `func init()`, no registration,
no OTEL SDK — the only external dependency is the OpenTelemetry API
(`attribute`, `trace`). `Instruments`, providers, exporters, and the
ordered registration order stay in core's `telemetry` package; core
aliases every name here in the AC3 follow-up, so constant names and
values (including the frozen
`InstrumentationScopeName = "eshu/go/internal/telemetry"`) must never
drift from core. File names keep the `z_`/`zz_`/`zzz_`/`zzzz_`
prefixes their core `contract/` counterparts had, for history and
mechanical diffing; they no longer control any order here.
