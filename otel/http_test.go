// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sdkotel "github.com/eshu-hq/eshu-sdk/otel"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/baggage"
	"go.opentelemetry.io/otel/trace"
)

func TestInjectAndExtractTraceContextRoundTrip(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("TRACEPARENT", "")
	t.Setenv("TRACESTATE", "")

	if got := sdkotel.InjectTraceContext(context.Background()); got != nil {
		t.Fatalf("InjectTraceContext without active span = %+v, want nil", got)
	}

	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:            "eshu-host",
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	ctx, span := rt.Tracer("").Start(context.Background(), "invoke-collector")
	defer span.End()

	tc := sdkotel.InjectTraceContext(ctx)
	if tc == nil {
		t.Fatal("InjectTraceContext returned nil for active span")
	}
	if err := tc.Validate(); err != nil {
		t.Fatalf("injected TraceContext failed Validate: %v", err)
	}

	extracted := sdkotel.ExtractTraceContext(context.Background(), tc)
	gotSC := trace.SpanContextFromContext(extracted)
	wantSC := span.SpanContext()
	if gotSC.TraceID() != wantSC.TraceID() || gotSC.SpanID() != wantSC.SpanID() {
		t.Fatalf("extracted span context = %+v, want trace=%s span=%s", gotSC, wantSC.TraceID(), wantSC.SpanID())
	}
}

func TestHTTPHelpersPropagateTraceContextAndBaggage(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:            "eshu-http-test",
		LogWriter:              &bytes.Buffer{},
		DisableGlobalProviders: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	var serverTraceID, serverBaggage string
	handler := sdkotel.WrapHTTPHandler(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			serverTraceID = trace.SpanContextFromContext(r.Context()).TraceID().String()
			serverBaggage = baggage.FromContext(r.Context()).Member("tenant").Value()
			w.WriteHeader(http.StatusOK)
		}),
		"GET /ping",
		otelhttp.WithTracerProvider(rt.TracerProvider),
		otelhttp.WithMeterProvider(rt.MeterProvider),
	)

	srv := httptest.NewServer(handler)
	defer srv.Close()

	client := sdkotel.NewHTTPClient(
		srv.Client(),
		otelhttp.WithTracerProvider(rt.TracerProvider),
		otelhttp.WithMeterProvider(rt.MeterProvider),
	)

	member, err := baggage.NewMember("tenant", "acme")
	if err != nil {
		t.Fatal(err)
	}
	bag, err := baggage.New(member)
	if err != nil {
		t.Fatal(err)
	}
	ctx := baggage.ContextWithBaggage(context.Background(), bag)
	ctx, span := rt.Tracer("").Start(ctx, "client-call")
	defer span.End()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/ping", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("client.Do: %v", err)
	}
	_ = resp.Body.Close()

	if serverTraceID != span.SpanContext().TraceID().String() {
		t.Fatalf("server trace_id = %q, want %q", serverTraceID, span.SpanContext().TraceID().String())
	}
	if serverBaggage != "acme" {
		t.Fatalf("server baggage tenant = %q, want acme", serverBaggage)
	}
}
