// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/telemetrycontract"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// DefaultCollectorShutdownTimeout bounds OTLP trace flush on collector exit so
// an unreachable or slow OTLP endpoint never stalls or fails a short-lived
// --sdk-stdio collector invocation.
const DefaultCollectorShutdownTimeout = 500 * time.Millisecond

// CollectorConfig configures BootstrapCollector for a short-lived --sdk-stdio
// collector process.
type CollectorConfig struct {
	// ServiceName is required (for example "eshu-collector-github").
	ServiceName string
	// ServiceNamespace defaults to telemetrycontract.DefaultServiceNamespace ("eshu").
	ServiceNamespace string
	// ServiceVersion optionally populates the service.version resource attribute.
	ServiceVersion string
	// Component identifies the structured log component (defaults to "collector").
	Component string
	// RuntimeRole identifies the structured log runtime_role (defaults to "collector").
	RuntimeRole string
	// LogWriter directs canonical JSON logs (defaults to os.Stderr; never use
	// os.Stdout because stdout carries the collector wire protocol).
	LogWriter io.Writer
	// OTLPEndpoint overrides OTEL_EXPORTER_OTLP_ENDPOINT when non-empty.
	OTLPEndpoint string
	// OTLPProtocol overrides OTEL_EXPORTER_OTLP_PROTOCOL ("grpc" or "http/protobuf").
	OTLPProtocol OTLPProtocol
	// OTLPInsecure disables TLS for bare host:port OTLP endpoints when true.
	OTLPInsecure bool
	// ShutdownTimeout bounds OTLP trace flush during Shutdown. Defaults to
	// DefaultCollectorShutdownTimeout (500ms). Shutdown is always non-fatal.
	ShutdownTimeout time.Duration
	// DisableGlobalProviders skips setting global otel.SetTracerProvider,
	// otel.SetMeterProvider, and otel.SetTextMapPropagator (useful in tests).
	DisableGlobalProviders bool
}

// CollectorRuntime holds the in-process ManualReader meter provider, optional
// OTLP tracer provider, and canonical stderr logger for one short-lived
// --sdk-stdio collector invocation.
type CollectorRuntime struct {
	Bootstrap      telemetrycontract.Bootstrap
	Logger         *slog.Logger
	TracerProvider *sdktrace.TracerProvider
	MeterProvider  *sdkmetric.MeterProvider
	ManualReader   *sdkmetric.ManualReader
	Propagator     propagation.TextMapPropagator

	shutdownTimeout time.Duration
	shutdownOnce    sync.Once
	shutdownFn      func(context.Context)
}

// BootstrapCollector initializes canonical telemetry for a short-lived
// --sdk-stdio collector. It extracts W3C trace context from req.TraceContext
// (falling back to TRACEPARENT/TRACESTATE environment variables), registers an
// in-process sdkmetric.ManualReader for collector.Result.Telemetry snapshotting,
// configures optional OTLP span export with bounded non-fatal shutdown, and
// writes canonical JSON logs to stderr (or cfg.LogWriter).
func BootstrapCollector(ctx context.Context, cfg CollectorConfig, req collector.Request) (context.Context, *CollectorRuntime, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	b, err := buildBootstrap(cfg.ServiceName, cfg.ServiceNamespace)
	if err != nil {
		return ctx, nil, fmt.Errorf("invalid collector bootstrap config: %w", err)
	}
	otlpCfg, err := resolveOTLP(cfg.OTLPEndpoint, cfg.OTLPProtocol, cfg.OTLPInsecure)
	if err != nil {
		return ctx, nil, err
	}

	timeout := cfg.ShutdownTimeout
	if timeout <= 0 {
		timeout = DefaultCollectorShutdownTimeout
	}

	component := strings.TrimSpace(cfg.Component)
	if component == "" {
		component = "collector"
	}
	runtimeRole := strings.TrimSpace(cfg.RuntimeRole)
	if runtimeRole == "" {
		runtimeRole = "collector"
	}
	writer := cfg.LogWriter
	if writer == nil {
		writer = os.Stderr
	}
	logger := telemetrycontract.NewLoggerWithWriter(b, component, runtimeRole, writer)
	tracedCtx := ExtractTraceContext(ctx, req.TraceContext)

	res := buildResource(b, cfg.ServiceVersion)

	tpOpts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res)}
	if otlpCfg.endpoint != "" {
		traceExp, err := newOTLPTraceExporter(tracedCtx, otlpCfg, timeout)
		if err != nil {
			logger.WarnContext(tracedCtx, "disabling OTLP trace export after initialization error", slog.Any("error", err))
		} else {
			tpOpts = append(tpOpts, sdktrace.WithBatcher(traceExp, sdktrace.WithExportTimeout(timeout)))
		}
	}
	tp := sdktrace.NewTracerProvider(tpOpts...)

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(reader),
	)

	prop := NewPropagator()
	if !cfg.DisableGlobalProviders {
		otel.SetTextMapPropagator(prop)
		otel.SetTracerProvider(tp)
		otel.SetMeterProvider(mp)
	}

	rt := &CollectorRuntime{
		Bootstrap:       b,
		Logger:          logger,
		TracerProvider:  tp,
		MeterProvider:   mp,
		ManualReader:    reader,
		Propagator:      prop,
		shutdownTimeout: timeout,
		shutdownFn: func(sctx context.Context) {
			if sctx == nil {
				sctx = context.Background()
			}
			flushCtx, cancel := context.WithTimeout(sctx, timeout)
			defer cancel()

			// Bound wall-clock wait even if an underlying transport ignores
			// context cancellation during close. Only the caller goroutine
			// writes to logger so non-synchronized io.Writer destinations stay
			// race-free after Shutdown returns.
			errCh := make(chan error, 1)
			go func() {
				var errs []error
				if err := tp.Shutdown(flushCtx); err != nil {
					errs = append(errs, fmt.Errorf("trace provider shutdown: %w", err))
				}
				if err := mp.Shutdown(flushCtx); err != nil {
					errs = append(errs, fmt.Errorf("meter provider shutdown: %w", err))
				}
				errCh <- errors.Join(errs...)
			}()

			select {
			case err := <-errCh:
				if err != nil {
					logger.WarnContext(tracedCtx, "non-fatal collector telemetry shutdown error", slog.Any("error", err))
				}
			case <-flushCtx.Done():
				logger.WarnContext(tracedCtx, "collector telemetry shutdown timed out", slog.Duration("timeout", timeout))
			}
		},
	}

	return tracedCtx, rt, nil
}

// Meter returns a named OTEL Meter backed by the collector's ManualReader.
func (r *CollectorRuntime) Meter(name string, opts ...metric.MeterOption) metric.Meter {
	if strings.TrimSpace(name) == "" {
		name = r.Bootstrap.MeterName
	}
	return r.MeterProvider.Meter(name, opts...)
}

// Tracer returns a named OTEL Tracer from the collector's TracerProvider.
func (r *CollectorRuntime) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	if strings.TrimSpace(name) == "" {
		name = r.Bootstrap.TracerName
	}
	return r.TracerProvider.Tracer(name, opts...)
}

// CollectTelemetry reads the in-process ManualReader snapshot and converts it
// into a bounded, validated *collector.Telemetry delta ready for assignment to
// collector.Result.Telemetry (or stream.Terminal.Telemetry). It returns (nil, nil)
// when no counter or histogram series were recorded.
func (r *CollectorRuntime) CollectTelemetry(ctx context.Context) (*collector.Telemetry, error) {
	if r == nil || r.ManualReader == nil {
		return nil, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var rm metricdata.ResourceMetrics
	if err := r.ManualReader.Collect(ctx, &rm); err != nil {
		return nil, fmt.Errorf("collect manual reader metrics: %w", err)
	}
	return ConvertResourceMetrics(rm)
}

// Shutdown flushes telemetry within the configured bounded timeout and never
// returns a fatal error so exporter failures cannot fail a collector exit.
func (r *CollectorRuntime) Shutdown(ctx context.Context) error {
	if r == nil || r.shutdownFn == nil {
		return nil
	}
	r.shutdownOnce.Do(func() {
		r.shutdownFn(ctx)
	})
	return nil
}

// ConvertResourceMetrics converts an OTEL ManualReader ResourceMetrics snapshot
// into a bounded, validated *collector.Telemetry delta containing monotonic
// counters and explicit-bucket histograms in deterministic order. It returns
// (nil, nil) when no supported metric series are present.
func ConvertResourceMetrics(rm metricdata.ResourceMetrics) (*collector.Telemetry, error) {
	var out collector.Telemetry
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			switch data := m.Data.(type) {
			case metricdata.Sum[int64]:
				if !data.IsMonotonic {
					continue
				}
				for _, dp := range data.DataPoints {
					out.Counters = append(out.Counters, collector.CounterDelta{
						Name:   m.Name,
						Unit:   m.Unit,
						Labels: attributesToLabels(dp.Attributes),
						Value:  float64(dp.Value),
					})
				}
			case metricdata.Sum[float64]:
				if !data.IsMonotonic {
					continue
				}
				for _, dp := range data.DataPoints {
					out.Counters = append(out.Counters, collector.CounterDelta{
						Name:   m.Name,
						Unit:   m.Unit,
						Labels: attributesToLabels(dp.Attributes),
						Value:  dp.Value,
					})
				}
			case metricdata.Histogram[int64]:
				for _, dp := range data.DataPoints {
					out.Histograms = append(out.Histograms, collector.HistogramDelta{
						Name:         m.Name,
						Unit:         m.Unit,
						Labels:       attributesToLabels(dp.Attributes),
						Bounds:       nonNilFloat64Slice(dp.Bounds),
						BucketCounts: slices.Clone(dp.BucketCounts),
						Count:        dp.Count,
						Sum:          float64(dp.Sum),
					})
				}
			case metricdata.Histogram[float64]:
				for _, dp := range data.DataPoints {
					out.Histograms = append(out.Histograms, collector.HistogramDelta{
						Name:         m.Name,
						Unit:         m.Unit,
						Labels:       attributesToLabels(dp.Attributes),
						Bounds:       nonNilFloat64Slice(dp.Bounds),
						BucketCounts: slices.Clone(dp.BucketCounts),
						Count:        dp.Count,
						Sum:          dp.Sum,
					})
				}
			}
		}
	}

	if len(out.Counters) == 0 && len(out.Histograms) == 0 {
		return nil, nil
	}

	sort.Slice(out.Counters, func(i, j int) bool {
		return seriesSortKey(out.Counters[i].Name, out.Counters[i].Labels) <
			seriesSortKey(out.Counters[j].Name, out.Counters[j].Labels)
	})
	sort.Slice(out.Histograms, func(i, j int) bool {
		return seriesSortKey(out.Histograms[i].Name, out.Histograms[i].Labels) <
			seriesSortKey(out.Histograms[j].Name, out.Histograms[j].Labels)
	})

	if err := out.Validate(); err != nil {
		return nil, fmt.Errorf("validate collected telemetry: %w", err)
	}
	return &out, nil
}

func nonNilFloat64Slice(in []float64) []float64 {
	if len(in) == 0 {
		return []float64{}
	}
	return slices.Clone(in)
}

func attributesToLabels(set attribute.Set) map[string]string {
	if set.Len() == 0 {
		return nil
	}
	labels := make(map[string]string, set.Len())
	iter := set.Iter()
	for iter.Next() {
		kv := iter.Attribute()
		labels[string(kv.Key)] = kv.Value.String()
	}
	return labels
}

func seriesSortKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	for _, k := range keys {
		b.WriteByte('\x00')
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(labels[k])
	}
	return b.String()
}
