// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// NewPropagator returns Eshu's standard composite W3C TraceContext + Baggage
// text-map propagator.
func NewPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

// WrapHTTPHandler wraps an HTTP server handler with otelhttp instrumentation
// using Eshu's W3C TraceContext + Baggage propagator unless overridden in opts.
func WrapHTTPHandler(handler http.Handler, operation string, opts ...otelhttp.Option) http.Handler {
	allOpts := make([]otelhttp.Option, 0, len(opts)+1)
	allOpts = append(allOpts, otelhttp.WithPropagators(NewPropagator()))
	allOpts = append(allOpts, opts...)
	return otelhttp.NewHandler(handler, operation, allOpts...)
}

// NewHTTPTransport wraps an outbound HTTP RoundTripper with otelhttp
// instrumentation using Eshu's W3C TraceContext + Baggage propagator unless
// overridden in opts. If base is nil, http.DefaultTransport is used.
func NewHTTPTransport(base http.RoundTripper, opts ...otelhttp.Option) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	allOpts := make([]otelhttp.Option, 0, len(opts)+1)
	allOpts = append(allOpts, otelhttp.WithPropagators(NewPropagator()))
	allOpts = append(allOpts, opts...)
	return otelhttp.NewTransport(base, allOpts...)
}

// NewHTTPClient returns a shallow copy of base (or a new http.Client if base
// is nil) whose Transport is instrumented with NewHTTPTransport.
func NewHTTPClient(base *http.Client, opts ...otelhttp.Option) *http.Client {
	client := &http.Client{}
	if base != nil {
		*client = *base
	}
	client.Transport = NewHTTPTransport(client.Transport, opts...)
	return client
}

// InjectTraceContext serializes the active span context from ctx into a
// collector.TraceContext using W3C Trace Context headers. It returns nil when
// ctx carries no valid span context.
func InjectTraceContext(ctx context.Context) *collector.TraceContext {
	if ctx == nil || !trace.SpanContextFromContext(ctx).IsValid() {
		return nil
	}
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	tp := strings.TrimSpace(carrier.Get("traceparent"))
	if tp == "" {
		return nil
	}
	return &collector.TraceContext{
		Traceparent: tp,
		Tracestate:  strings.TrimSpace(carrier.Get("tracestate")),
	}
}

// ExtractTraceContext extracts a W3C trace context into ctx from tc when
// tc carries a non-empty Traceparent, falling back to the TRACEPARENT and
// TRACESTATE environment variables otherwise.
func ExtractTraceContext(ctx context.Context, tc *collector.TraceContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	var tp, ts string
	if tc != nil {
		tp = strings.TrimSpace(tc.Traceparent)
		ts = strings.TrimSpace(tc.Tracestate)
	}
	if tp == "" {
		return ExtractTraceContextFromEnv(ctx)
	}
	return extractW3C(ctx, tp, ts)
}

// ExtractTraceContextFromEnv extracts W3C trace context from the TRACEPARENT
// and TRACESTATE environment variables into ctx when TRACEPARENT is set.
func ExtractTraceContextFromEnv(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	tp := strings.TrimSpace(os.Getenv("TRACEPARENT"))
	if tp == "" {
		return ctx
	}
	ts := strings.TrimSpace(os.Getenv("TRACESTATE"))
	return extractW3C(ctx, tp, ts)
}

func extractW3C(ctx context.Context, traceparent, tracestate string) context.Context {
	carrier := propagation.MapCarrier{
		"traceparent": traceparent,
	}
	if tracestate != "" {
		carrier["tracestate"] = tracestate
	}
	return propagation.TraceContext{}.Extract(ctx, carrier)
}
