// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	sdkotel "github.com/eshu-hq/eshu-sdk/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/trace"
)

func sampleCollectorRequest(tc *collector.TraceContext) collector.Request {
	now := time.Now().UTC()
	return collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		Claim: collector.Claim{
			ComponentID:   "comp-1",
			InstanceID:    "inst-1",
			CollectorKind: "github",
			SourceSystem:  "github",
			Scope:         collector.Scope{ID: "org/repo", Kind: "repository"},
			SourceRunID:   "run-1",
			GenerationID:  "gen-1",
			WorkItemID:    "work-1",
			FencingToken:  "fence-1",
			Attempt:       1,
			Deadline:      now.Add(time.Minute),
			ConfigHandle:  "cfg-1",
		},
		Contract: collector.Contract{
			ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		},
		TraceContext: tc,
	}
}

func TestBootstrapCollectorTraceExtractionAndManualReaderRoundTrip(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("TRACEPARENT", "")
	t.Setenv("TRACESTATE", "")

	const wantTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	const parentSpanID = "00f067aa0ba902b7"
	req := sampleCollectorRequest(&collector.TraceContext{
		Traceparent: "00-" + wantTraceID + "-" + parentSpanID + "-01",
		Tracestate:  "eshu=active",
	})

	var logBuf bytes.Buffer
	ctx, rt, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
		ServiceName:            "eshu-collector-github",
		LogWriter:              &logBuf,
		DisableGlobalProviders: true,
	}, req)
	if err != nil {
		t.Fatalf("BootstrapCollector() error = %v", err)
	}
	defer func() {
		if err := rt.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown() error = %v", err)
		}
	}()

	// Empty snapshot before any metrics are recorded must return (nil, nil).
	emptyTel, err := rt.CollectTelemetry(ctx)
	if err != nil {
		t.Fatalf("CollectTelemetry(empty) error = %v", err)
	}
	if emptyTel != nil {
		t.Fatalf("CollectTelemetry(empty) = %+v, want nil", emptyTel)
	}

	// Verify W3C trace context was extracted from req.TraceContext.
	parentSC := trace.SpanContextFromContext(ctx)
	if !parentSC.IsValid() || parentSC.TraceID().String() != wantTraceID || parentSC.SpanID().String() != parentSpanID {
		t.Fatalf("extracted span context = %+v, want trace=%s span=%s", parentSC, wantTraceID, parentSpanID)
	}
	if parentSC.TraceState().Get("eshu") != "active" {
		t.Fatalf("extracted tracestate = %q, want eshu=active", parentSC.TraceState().String())
	}

	// Start a child span and verify canonical JSON log emits the inherited trace_id.
	childCtx, span := rt.Tracer("").Start(ctx, "collect.scope")
	rt.Logger.InfoContext(childCtx, "collecting scope", "scope", req.Claim.Scope.ID)
	span.End()

	var logEntry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &logEntry); err != nil {
		t.Fatalf("unmarshal log: %v\n%s", err, logBuf.String())
	}
	if logEntry["trace_id"] != wantTraceID {
		t.Fatalf("log trace_id = %v, want %s", logEntry["trace_id"], wantTraceID)
	}
	if logEntry["span_id"] == parentSpanID || logEntry["span_id"] == "" {
		t.Fatalf("expected child span_id distinct from parent, got %v", logEntry["span_id"])
	}

	// Record Int64Counter, Float64Counter, Int64Histogram, and Float64Histogram.
	meter := rt.Meter("")
	iCounter, err := meter.Int64Counter("eshu_collector_facts_total", metric.WithUnit("{fact}"))
	if err != nil {
		t.Fatal(err)
	}
	iCounter.Add(childCtx, 7, metric.WithAttributes(attribute.String("kind", "repository")))

	fCounter, err := meter.Float64Counter("eshu_collector_bytes_total", metric.WithUnit("By"))
	if err != nil {
		t.Fatal(err)
	}
	fCounter.Add(childCtx, 128.5, metric.WithAttributes(attribute.String("direction", "in")))

	iHist, err := meter.Int64Histogram("eshu_collector_batch_size", metric.WithUnit("{item}"))
	if err != nil {
		t.Fatal(err)
	}
	iHist.Record(childCtx, 12, metric.WithAttributes(attribute.String("stage", "fetch")))

	fHist, err := meter.Float64Histogram("eshu_collector_latency_seconds", metric.WithUnit("s"))
	if err != nil {
		t.Fatal(err)
	}
	fHist.Record(childCtx, 0.25, metric.WithAttributes(attribute.String("endpoint", "repos")))
	fHist.Record(childCtx, 0.75, metric.WithAttributes(attribute.String("endpoint", "repos")))

	// Snapshot into collector.Result.Telemetry and validate through collector.Validator!
	tel, err := rt.CollectTelemetry(childCtx)
	if err != nil {
		t.Fatalf("CollectTelemetry() error = %v", err)
	}
	if tel == nil {
		t.Fatal("CollectTelemetry() returned nil")
	}
	if len(tel.Counters) != 2 {
		t.Fatalf("len(Counters) = %d, want 2: %+v", len(tel.Counters), tel.Counters)
	}
	if len(tel.Histograms) != 2 {
		t.Fatalf("len(Histograms) = %d, want 2: %+v", len(tel.Histograms), tel.Histograms)
	}

	res := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		State:           collector.ResultUnchanged,
		Claim:           req.Claim,
		Generation: collector.Generation{
			ID:         req.Claim.GenerationID,
			ObservedAt: time.Now().UTC(),
		},
		Telemetry: tel,
	}
	if _, err := collector.NewValidator(req.Contract).ValidateResult(res); err != nil {
		t.Fatalf("collector.Validator.ValidateResult(res) error = %v", err)
	}

	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("json.Marshal(res): %v", err)
	}
	var decoded collector.Result
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&decoded); err != nil {
		t.Fatalf("strict Decode Result: %v", err)
	}
	if decoded.Telemetry == nil || len(decoded.Telemetry.Counters) != 2 || len(decoded.Telemetry.Histograms) != 2 {
		t.Fatalf("decoded Telemetry = %+v", decoded.Telemetry)
	}
	if decoded.Telemetry.Counters[0].Name != "eshu_collector_bytes_total" || decoded.Telemetry.Counters[0].Value != 128.5 {
		t.Fatalf("unexpected counter[0]: %+v", decoded.Telemetry.Counters[0])
	}
	if decoded.Telemetry.Counters[1].Name != "eshu_collector_facts_total" || decoded.Telemetry.Counters[1].Value != 7 {
		t.Fatalf("unexpected counter[1]: %+v", decoded.Telemetry.Counters[1])
	}
	if decoded.Telemetry.Histograms[1].Name != "eshu_collector_latency_seconds" || decoded.Telemetry.Histograms[1].Count != 2 || decoded.Telemetry.Histograms[1].Sum != 1.0 {
		t.Fatalf("unexpected histogram[1]: %+v", decoded.Telemetry.Histograms[1])
	}
}

func TestBootstrapCollectorFallsBackToEnvTraceparent(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("TRACEPARENT", "00-11111111111111111111111111111111-2222222222222222-01")
	t.Setenv("TRACESTATE", "vendor=env")

	req := sampleCollectorRequest(nil)
	ctx, rt, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
		ServiceName:            "eshu-collector-env",
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	}, req)
	if err != nil {
		t.Fatalf("BootstrapCollector: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() || sc.TraceID().String() != "11111111111111111111111111111111" || sc.SpanID().String() != "2222222222222222" {
		t.Fatalf("env fallback span context = %+v", sc)
	}
	if sc.TraceState().Get("vendor") != "env" {
		t.Fatalf("env fallback tracestate = %q", sc.TraceState().String())
	}
}

func TestBootstrapCollectorBoundedNonFatalOTLPShutdown(t *testing.T) {
	// Start a local TCP blackhole listener that accepts connections and never
	// responds, simulating an unreachable/hung OTLP collector endpoint.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			defer func(c net.Conn) { _ = c.Close() }(conn)
		}
	}()

	for _, proto := range []sdkotel.OTLPProtocol{sdkotel.OTLPProtocolGRPC, sdkotel.OTLPProtocolHTTP} {
		t.Run(string(proto), func(t *testing.T) {
			var logBuf bytes.Buffer
			const budget = 150 * time.Millisecond
			ctx, rt, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
				ServiceName:            "eshu-collector-blackhole",
				LogWriter:              &logBuf,
				OTLPEndpoint:           "http://" + ln.Addr().String(),
				OTLPProtocol:           proto,
				ShutdownTimeout:        budget,
				DisableGlobalProviders: true,
			}, sampleCollectorRequest(nil))
			if err != nil {
				t.Fatalf("BootstrapCollector(%s) error = %v", proto, err)
			}

			_, span := rt.Tracer("").Start(ctx, "do-work")
			span.End()

			start := time.Now()
			shutdownErr := rt.Shutdown(context.Background())
			elapsed := time.Since(start)

			if shutdownErr != nil {
				t.Fatalf("Shutdown(%s) must be non-fatal, got error: %v", proto, shutdownErr)
			}
			if elapsed > 2*time.Second {
				t.Fatalf("Shutdown(%s) took %v, expected bounded wall time near %v", proto, elapsed, budget)
			}
		})
	}
}

func TestBootstrapCollectorValidationErrors(t *testing.T) {
	t.Parallel()

	if _, _, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{}, sampleCollectorRequest(nil)); err == nil {
		t.Fatal("BootstrapCollector with empty ServiceName should fail")
	}
	if _, _, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
		ServiceName:  "col",
		OTLPEndpoint: "127.0.0.1:4317",
		OTLPProtocol: sdkotel.OTLPProtocol("bogus"),
	}, sampleCollectorRequest(nil)); err == nil {
		t.Fatal("BootstrapCollector with unsupported OTLPProtocol should fail")
	}

	var nilRT *sdkotel.CollectorRuntime
	if tel, err := nilRT.CollectTelemetry(context.Background()); err != nil || tel != nil {
		t.Fatalf("nil CollectorRuntime.CollectTelemetry = (%+v, %v), want (nil, nil)", tel, err)
	}
	if err := nilRT.Shutdown(context.Background()); err != nil {
		t.Fatalf("nil CollectorRuntime.Shutdown = %v, want nil", err)
	}
}

func TestCollectTelemetrySkipsNonMonotonicAndRejectsInvalidMetrics(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	ctx, rt, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
		ServiceName:            "eshu-collector-edge",
		ServiceNamespace:       "custom-ns",
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	}, sampleCollectorRequest(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	// Non-monotonic UpDownCounters are skipped (not monotonic counter deltas).
	udInt, err := rt.Meter("custom-meter").Int64UpDownCounter("eshu_collector_inflight")
	if err != nil {
		t.Fatal(err)
	}
	udInt.Add(ctx, 2)
	udFloat, err := rt.Meter("custom-meter").Float64UpDownCounter("eshu_collector_ratio")
	if err != nil {
		t.Fatal(err)
	}
	udFloat.Add(ctx, 0.5)

	tel, err := rt.CollectTelemetry(ctx)
	if err != nil {
		t.Fatalf("CollectTelemetry with only UpDownCounters error = %v", err)
	}
	if tel != nil {
		t.Fatalf("expected nil Telemetry when only non-monotonic counters exist, got %+v", tel)
	}

	// Deterministic ordering across multiple label sets on the same metric.
	c, err := rt.Meter("").Int64Counter("eshu_collector_events_total")
	if err != nil {
		t.Fatal(err)
	}
	c.Add(ctx, 1, metric.WithAttributes(attribute.String("z_key", "2"), attribute.String("a_key", "b")))
	c.Add(ctx, 2, metric.WithAttributes(attribute.String("z_key", "1"), attribute.String("a_key", "a")))
	tel, err = rt.CollectTelemetry(ctx)
	if err != nil {
		t.Fatalf("CollectTelemetry multi-label error = %v", err)
	}
	if len(tel.Counters) != 2 || tel.Counters[0].Labels["a_key"] != "a" || tel.Counters[1].Labels["a_key"] != "b" {
		t.Fatalf("unexpected counter ordering: %+v", tel.Counters)
	}

	// Recording a sensitive label key must fail validation in CollectTelemetry.
	c.Add(ctx, 1, metric.WithAttributes(attribute.String("api_token", "bad")))
	if _, err := rt.CollectTelemetry(ctx); err == nil {
		t.Fatal("CollectTelemetry accepted sensitive label key api_token")
	}
}

func TestConvertResourceMetricsZeroBoundHistogramMarshalsArray(t *testing.T) {
	t.Parallel()

	rm := metricdata.ResourceMetrics{
		ScopeMetrics: []metricdata.ScopeMetrics{{
			Metrics: []metricdata.Metrics{{
				Name: "eshu_zero_bounds_seconds",
				Data: metricdata.Histogram[float64]{
					DataPoints: []metricdata.HistogramDataPoint[float64]{{
						Bounds:       nil,
						BucketCounts: []uint64{2},
						Count:        2,
						Sum:          1.5,
					}},
				},
			}},
		}},
	}
	tel, err := sdkotel.ConvertResourceMetrics(rm)
	if err != nil {
		t.Fatalf("ConvertResourceMetrics() error = %v", err)
	}
	raw, err := json.Marshal(tel)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !strings.Contains(string(raw), `"bounds":[]`) {
		t.Fatalf("expected non-null empty bounds array in JSON, got %s", raw)
	}
}
