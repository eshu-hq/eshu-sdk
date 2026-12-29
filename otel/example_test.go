// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel_test

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	sdkotel "github.com/eshu-hq/eshu-sdk/otel"
	"go.opentelemetry.io/otel/trace"
)

func ExampleBootstrapService() {
	var logBuf bytes.Buffer
	rt, err := sdkotel.BootstrapService(context.Background(), sdkotel.ServiceConfig{
		ServiceName:              "eshu-example-api",
		LogWriter:                &logBuf,
		DisableGlobalProviders:   true,
		DisableRuntimeCollectors: true,
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	fmt.Println(rt.Bootstrap.ServiceName, rt.MetricsHandler() != nil)
	// Output: eshu-example-api true
}

func ExampleBootstrapCollector() {
	req := collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		TraceContext: &collector.TraceContext{
			Traceparent: "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		},
	}

	var logBuf bytes.Buffer
	ctx, rt, err := sdkotel.BootstrapCollector(context.Background(), sdkotel.CollectorConfig{
		ServiceName:            "eshu-collector-example",
		LogWriter:              &logBuf,
		ShutdownTimeout:        200 * time.Millisecond,
		DisableGlobalProviders: true,
	}, req)
	if err != nil {
		panic(err)
	}
	defer func() { _ = rt.Shutdown(context.Background()) }()

	counter, err := rt.Meter("").Int64Counter("eshu_example_facts_total")
	if err != nil {
		panic(err)
	}
	counter.Add(ctx, 2)

	tel, err := rt.CollectTelemetry(ctx)
	if err != nil {
		panic(err)
	}
	sc := trace.SpanContextFromContext(ctx)
	fmt.Println(sc.TraceID().String(), tel.Counters[0].Name, tel.Counters[0].Value)
	// Output: 4bf92f3577b34da6a3ce929d0e0e4736 eshu_example_facts_total 2
}
