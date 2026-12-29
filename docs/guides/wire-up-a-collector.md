# Wire up a collector

An out-of-tree collector receives one `collector.Request` JSON document on
`stdin` and writes one `collector.Result` JSON document to `stdout`. It builds
its wire result with `github.com/eshu-hq/eshu-sdk/collector`, encodes typed
fact payloads with `github.com/eshu-hq/eshu-sdk/factschema`, and bootstraps
canonical `stderr` JSON logging, W3C trace propagation, and bounded metric
relay with `github.com/eshu-hq/eshu-sdk/otel`. Eshu core reads the same wire
contracts on its side of the boundary. The flow is illustrated in
[Diagrams](../diagrams/README.md#how-a-call-moves).

## 1. Initialize your module and pin SDK versions

Requires Go `1.26.12` or newer. Pin exact GA module tags (see
[Getting started](../getting-started/README.md) and the
[compatibility policy](../compatibility.md) for the latest published tags;
`collector@v0.5.0` and `otel@v0.1.0` are the target Wave 0A release tags):

```sh
mkdir my-collector && cd my-collector
go mod init example.com/my-collector
go get github.com/eshu-hq/eshu-sdk/collector@v0.5.0
go get github.com/eshu-hq/eshu-sdk/factschema@v0.3.0
go get github.com/eshu-hq/eshu-sdk/otel@v0.1.0
```

## 2. Write a minimal stdio collector with canonical telemetry (`main.go`)

The example below uses `collector/command.Run` to decode a bounded
`collector.Request` from `stdin`, bootstraps canonical logging, W3C trace
extraction, and in-process metric collection via `otel.BootstrapCollector`,
encodes a typed `service_catalog.entity` payload with
`factschema.EncodeServiceCatalogEntity`, attaches both `Status` and bounded
`Telemetry` deltas, validates the result against `req.Contract`, and writes the
JSON `collector.Result` to `stdout`. All diagnostic logs go to `stderr` in
canonical JSON — never write unstructured text to `stderr` or anything other
than the wire JSON to `stdout`:

```go
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/command"
	"github.com/eshu-hq/eshu-sdk/factschema"
	servicecatalogv1 "github.com/eshu-hq/eshu-sdk/factschema/servicecatalog/v1"
	sdkotel "github.com/eshu-hq/eshu-sdk/otel"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/telemetrycontract"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

func main() {
	b, _ := telemetrycontract.NewBootstrap("eshu-collector-example")
	bootLogger := telemetrycontract.NewLogger(b, "collector", "collector")

	opts := command.Options{
		SupportedProtocols: []string{
			collector.ProtocolVersionV1Alpha1,
			collector.ProtocolVersionV1Alpha3,
		},
		MaxRequestBytes: 1 << 20, // 1 MiB
		MaxResultBytes:  4 << 20, // 4 MiB
	}
	if err := command.Run(context.Background(), os.Stdin, os.Stdout, collect, opts); err != nil {
		bootLogger.Error("collector invocation failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func collect(ctx context.Context, req collector.Request) (collector.Result, error) {
	started := time.Now()
	ctx, rt, err := sdkotel.BootstrapCollector(ctx, sdkotel.CollectorConfig{
		ServiceName: "eshu-collector-example",
	}, req)
	if err != nil {
		return collector.Result{}, fmt.Errorf("bootstrap telemetry: %w", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	ctx, span := rt.Tracer("").Start(ctx, "collector.collect")
	defer span.End()

	if err := ctx.Err(); err != nil {
		return collector.Result{}, err
	}

	observedAt := time.Now().UTC()
	provider := "backstage"
	entityType := "component"
	displayName := "Checkout Service"

	payload, err := factschema.EncodeServiceCatalogEntity(servicecatalogv1.Entity{
		EntityRef:   "component:default/checkout",
		Provider:    &provider,
		EntityType:  &entityType,
		DisplayName: &displayName,
	})
	if err != nil {
		return collector.Result{}, fmt.Errorf("encode entity payload: %w", err)
	}

	factsEmitted, err := rt.Meter("").Int64Counter("eshu_collector_facts_emitted_total", metric.WithUnit("{fact}"))
	if err != nil {
		return collector.Result{}, fmt.Errorf("create counter: %w", err)
	}
	factsEmitted.Add(ctx, 1, metric.WithAttributes(attribute.String("kind", factschema.FactKindServiceCatalogEntity)))

	tel, err := rt.CollectTelemetry(ctx)
	if err != nil {
		return collector.Result{}, fmt.Errorf("collect telemetry: %w", err)
	}

	stableKey := "service_catalog:backstage:component:default/checkout"
	res := collector.Result{
		ProtocolVersion: req.ProtocolVersion,
		State:           collector.ResultComplete,
		Claim:           req.Claim,
		Generation: collector.Generation{
			ID:         req.Claim.GenerationID,
			ObservedAt: observedAt,
		},
		Facts: []collector.Fact{{
			Kind:             factschema.FactKindServiceCatalogEntity,
			SchemaVersion:    "1.0.0",
			StableKey:        stableKey,
			SourceConfidence: collector.SourceConfidenceObserved,
			ObservedAt:       observedAt,
			SourceRef: collector.SourceRef{
				SourceSystem: req.Claim.SourceSystem,
				ScopeID:      req.Claim.Scope.ID,
				GenerationID: req.Claim.GenerationID,
				FactKey:      stableKey,
				URI:          "backstage://default/component/checkout",
				RecordID:     "component:default/checkout",
			},
			Payload: payload,
		}},
		Statuses: []collector.Status{{
			Class:           collector.StatusComplete,
			FactCount:       1,
			SourceLatencyMS: int(time.Since(started).Milliseconds()),
		}},
		Telemetry: tel,
	}

	if _, err := collector.NewValidator(req.Contract).ValidateResult(res); err != nil {
		return collector.Result{}, fmt.Errorf("validate result: %w", err)
	}
	rt.Logger.InfoContext(ctx, "collection completed", slog.Int("fact_count", len(res.Facts)))
	return res, nil
}
```

Build and verify it compiles cleanly:

```sh
go build -o my-collector .
```

## 3. Key rules the host enforces

- **Fail-closed validation:** `collector.NewValidator(req.Contract).ValidateResult(res)`
  rejects undeclared fact kinds, `SourceConfidenceUnknown`, blank stable keys,
  mismatched `SourceRef` scope/generation/fact-key tuples, credential-bearing
  URIs, unredacted secret-looking payload keys, and malformed or unbounded
  `Result.Telemetry` snapshots.
- **Status and Telemetry relay:** Always emit a bounded `collector.Status`
  record (`StatusComplete`, `StatusWarning`, or `StatusFailure` with
  `FailureClass` and `RetryAfterSeconds` for retryable failures) alongside
  `Result.Telemetry` from `rt.CollectTelemetry(ctx)` (or on `stream.Terminal`
  for `v1alpha4` streaming collectors). Keep metric labels closed and
  low-cardinality (at most `collector.MaxTelemetryLabels` per series and
  `collector.MaxTelemetrySeries` per result); sensitive label names fail closed.
- **Non-fatal OTLP shutdown:** `rt.Shutdown(context.Background())` flushes
  optional OTLP child spans within `DefaultCollectorShutdownTimeout` (`500ms`)
  and never returns an error so unreachable telemetry endpoints cannot fail a
  collection run.
- **Redaction markers:** When a source record contains sensitive values (such as
  PII or tokens) that must still correlate deterministically, replace them with
  `collector/marker.String` using a nonzero `marker.Key` and record each field
  in `Fact.Redactions`.
- **Pagination for large results (`collector-sdk/v1alpha3`):** If your fact
  batch can exceed the host's stdout budget, compute the per-page limit with
  `collector.PageBoundForStdout(stdoutLimit)`, measure facts with
  `collector.FactWireBytes`, split with `collector.SplitFacts(facts, bound)`,
  and return `Result.Page` (`More: true`, non-blank `Cursor`, zero-based
  `PageIndex`). The host resumes with `req.Continuation.Cursor`.
- **Generated entrypoints:** Instead of writing `main.go` by hand, you can also
  generate a conforming stdio entrypoint from a manifest using
  `collector/entrypoints` or `collector/cmd/collector-entrypoints-gen`.

## Read next

- [Telemetry reference](../reference/telemetry.md) — `BootstrapService`, `BootstrapCollector`, W3C trace propagation, and `collector.Telemetry` bounds.
- [Command behavior](../command.md) — exact request/result swap, byte limits, and deadline handling with a core host.
- [Entrypoint generation](../entrypoints.md) — rendering a stdio command from a provider handler.
- [Conformance grants](../conformance-grants.md) — trusted core fact context for reserved fact kinds.
- [collector README](../../collector/README.md) — the full contract surface, validation rules, and pagination details.
