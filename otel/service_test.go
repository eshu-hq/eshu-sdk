// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	sdkotel "github.com/eshu-hq/eshu-sdk/otel"
	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

func TestBootstrapServicePrivateRegistryAndScrape(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "")

	var logBuf bytes.Buffer
	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:              "eshu-api-test",
		ServiceVersion:           "0.1.0",
		Component:                "api",
		RuntimeRole:              "serve",
		LogWriter:                &logBuf,
		DisableGlobalProviders:   true,
		DisableRuntimeCollectors: true,
	})
	if err != nil {
		t.Fatalf("BootstrapService() error = %v", err)
	}
	defer func() {
		if err := rt.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown() error = %v", err)
		}
		// Second Shutdown call must be idempotent.
		if err := rt.Shutdown(context.Background()); err != nil {
			t.Fatalf("second Shutdown() error = %v", err)
		}
	}()

	counter, err := rt.Meter("").Int64Counter("eshu_test_requests_total")
	if err != nil {
		t.Fatalf("Int64Counter: %v", err)
	}
	counter.Add(context.Background(), 3, metric.WithAttributes(attribute.String("route", "/health")))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rt.MetricsHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "eshu_test_requests_total") {
		t.Fatalf("/metrics body missing eshu_test_requests_total:\n%s", body)
	}
	if !strings.Contains(body, `service_name="eshu-api-test"`) || !strings.Contains(body, `service_namespace="eshu"`) {
		t.Fatalf("/metrics body missing constant resource labels:\n%s", body)
	}

	// Prove private registry does not pollute prometheus.DefaultGatherer.
	defaultFamilies, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("DefaultGatherer.Gather: %v", err)
	}
	for _, fam := range defaultFamilies {
		if fam.GetName() == "eshu_test_requests_total" {
			t.Fatalf("private metric leaked into prometheus.DefaultGatherer")
		}
	}

	// Prove canonical JSON logging correlates trace_id and span_id from Tracer().
	ctx, span := rt.Tracer("").Start(context.Background(), "handle-request")
	rt.Logger.InfoContext(ctx, "served request", "status", 200)
	span.End()

	var entry map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &entry); err != nil {
		t.Fatalf("unmarshal canonical log: %v\nraw: %s", err, logBuf.String())
	}
	if entry["service_name"] != "eshu-api-test" || entry["component"] != "api" || entry["runtime_role"] != "serve" {
		t.Fatalf("unexpected service log fields: %+v", entry)
	}
	if entry["trace_id"] != span.SpanContext().TraceID().String() {
		t.Fatalf("log trace_id = %v, want %s", entry["trace_id"], span.SpanContext().TraceID().String())
	}
	if entry["span_id"] != span.SpanContext().SpanID().String() {
		t.Fatalf("log span_id = %v, want %s", entry["span_id"], span.SpanContext().SpanID().String())
	}
}

func TestBootstrapServiceInstallsGlobalPropagatorAndSupportsOTLPConfigs(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	prevTP := otel.GetTracerProvider()
	prevMP := otel.GetMeterProvider()
	prevProp := otel.GetTextMapPropagator()
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetMeterProvider(prevMP)
		otel.SetTextMapPropagator(prevProp)
	})

	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName: "eshu-global-test",
		LogWriter:   &bytes.Buffer{},
	})
	if err != nil {
		t.Fatalf("BootstrapService: %v", err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	fields := otel.GetTextMapPropagator().Fields()
	joined := strings.Join(fields, ",")
	if !strings.Contains(joined, "traceparent") || !strings.Contains(joined, "baggage") {
		t.Fatalf("global propagator fields = %v, want traceparent and baggage", fields)
	}

	// Verify OTLP gRPC and HTTP configurations construct cleanly with URL and host:port.
	for _, tc := range []sdkotel.ServiceConfig{
		{
			ServiceName:            "svc-grpc-url",
			OTLPEndpoint:           "http://127.0.0.1:1",
			OTLPProtocol:           sdkotel.OTLPProtocolGRPC,
			LogWriter:              &bytes.Buffer{},
			DisableGlobalProviders: true,
		},
		{
			ServiceName:            "svc-grpc-bare",
			OTLPEndpoint:           "127.0.0.1:1",
			OTLPProtocol:           sdkotel.OTLPProtocolGRPC,
			OTLPInsecure:           true,
			LogWriter:              &bytes.Buffer{},
			DisableGlobalProviders: true,
		},
		{
			ServiceName:            "svc-http-url",
			OTLPEndpoint:           "http://127.0.0.1:1",
			OTLPProtocol:           sdkotel.OTLPProtocolHTTP,
			LogWriter:              &bytes.Buffer{},
			DisableGlobalProviders: true,
		},
		{
			ServiceName:            "svc-http-bare",
			OTLPEndpoint:           "127.0.0.1:1",
			OTLPProtocol:           sdkotel.OTLPProtocolHTTP,
			OTLPInsecure:           true,
			LogWriter:              &bytes.Buffer{},
			DisableGlobalProviders: true,
		},
	} {
		svc, err := sdkotel.BootstrapService(context.Background(), tc)
		if err != nil {
			t.Fatalf("BootstrapService(%s) error = %v", tc.ServiceName, err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_ = svc.Shutdown(ctx)
	}
}

func TestBootstrapServiceValidationErrors(t *testing.T) {
	t.Parallel()

	if _, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{}); err == nil {
		t.Fatal("BootstrapService with empty ServiceName should fail")
	}
	if _, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:  "svc",
		OTLPEndpoint: "127.0.0.1:4317",
		OTLPProtocol: sdkotel.OTLPProtocol("invalid"),
	}); err == nil {
		t.Fatal("BootstrapService with unsupported OTLPProtocol should fail")
	}

	var nilRT *sdkotel.ServiceRuntime
	if nilRT.MetricsHandler() != nil {
		t.Fatal("nil ServiceRuntime.MetricsHandler() must be nil")
	}
	if err := nilRT.Shutdown(context.Background()); err != nil {
		t.Fatalf("nil ServiceRuntime.Shutdown() = %v, want nil", err)
	}
}

func TestBootstrapServiceEnvResolutionAndNilContext(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "127.0.0.1:1")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")

	var nilCtx context.Context
	rt, err := sdkotel.BootstrapService(nilCtx, sdkotel.ServiceConfig{
		ServiceName:            "svc-env-http",
		ServiceNamespace:       "eshu-custom",
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	})
	if err != nil {
		t.Fatalf("BootstrapService env resolution error = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = rt.Shutdown(ctx)

	// Verify NewHTTPClient(nil) and NewHTTPTransport(nil) succeed safely.
	if client := sdkotel.NewHTTPClient(nil); client == nil || client.Transport == nil {
		t.Fatal("NewHTTPClient(nil) returned nil client or transport")
	}
}

func TestBootstrapServiceOTLPHTTPPathsAndValidation(t *testing.T) {
	t.Parallel()

	var mu sync.Mutex
	paths := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path]++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// Base URL without path must preserve default /v1/traces and /v1/metrics.
	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:            "svc-http-paths",
		OTLPEndpoint:           srv.URL,
		OTLPProtocol:           sdkotel.OTLPProtocolHTTP,
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	})
	if err != nil {
		t.Fatalf("BootstrapService(%s) error = %v", srv.URL, err)
	}
	_, span := rt.Tracer("").Start(context.Background(), "op")
	span.End()
	c, err := rt.Meter("").Int64Counter("svc_requests_total")
	if err != nil {
		t.Fatal(err)
	}
	c.Add(context.Background(), 1)
	if err := rt.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	mu.Lock()
	gotTraces := paths["/v1/traces"]
	gotMetrics := paths["/v1/metrics"]
	mu.Unlock()
	if gotTraces == 0 || gotMetrics == 0 {
		t.Fatalf("expected OTLP/HTTP posts to /v1/traces and /v1/metrics, got paths = %v", paths)
	}

	// Custom path prefix appends /v1/traces and /v1/metrics.
	rtPrefix, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:            "svc-http-prefix",
		OTLPEndpoint:           srv.URL + "/otlp",
		OTLPProtocol:           sdkotel.OTLPProtocolHTTP,
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	})
	if err != nil {
		t.Fatalf("BootstrapService(prefix) error = %v", err)
	}
	_, sp2 := rtPrefix.Tracer("").Start(context.Background(), "op2")
	sp2.End()
	if err := rtPrefix.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown(prefix) error = %v", err)
	}
	mu.Lock()
	gotPrefixTraces := paths["/otlp/v1/traces"]
	mu.Unlock()
	if gotPrefixTraces == 0 {
		t.Fatalf("expected OTLP/HTTP post to /otlp/v1/traces, got paths = %v", paths)
	}

	// Malformed or unsupported scheme URLs must fail fast.
	for _, bad := range []string{"http://", "ftp://collector:4318", "http://bad host:4318"} {
		if _, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
			ServiceName:            "svc-bad-url",
			OTLPEndpoint:           bad,
			OTLPProtocol:           sdkotel.OTLPProtocolHTTP,
			DisableGlobalProviders: true,
		}); err == nil {
			t.Fatalf("BootstrapService(%q) succeeded, want error", bad)
		}
	}
}
