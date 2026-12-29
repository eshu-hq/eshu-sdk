// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/telemetrycontract"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	otelprom "go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var serviceResourceLabelKeys = []attribute.Key{
	attribute.Key("service.name"),
	attribute.Key("service.namespace"),
}

// ServiceConfig configures BootstrapService for a long-running Eshu service.
type ServiceConfig struct {
	// ServiceName is required (for example "eshu-api" or "eshu-mcp").
	ServiceName string
	// ServiceNamespace defaults to telemetrycontract.DefaultServiceNamespace ("eshu").
	ServiceNamespace string
	// ServiceVersion optionally populates the service.version resource attribute.
	ServiceVersion string
	// Component identifies the structured log component (defaults to ServiceName).
	Component string
	// RuntimeRole identifies the structured log runtime_role (defaults to Component).
	RuntimeRole string
	// LogWriter directs canonical JSON logs (defaults to os.Stderr).
	LogWriter io.Writer
	// OTLPEndpoint overrides OTEL_EXPORTER_OTLP_ENDPOINT when non-empty.
	// When both are empty, OTLP exporters are omitted (zero-overhead default).
	OTLPEndpoint string
	// OTLPProtocol overrides OTEL_EXPORTER_OTLP_PROTOCOL ("grpc" or "http/protobuf").
	OTLPProtocol OTLPProtocol
	// OTLPInsecure disables TLS for bare host:port OTLP endpoints when true
	// (or when OTEL_EXPORTER_OTLP_INSECURE=true).
	OTLPInsecure bool
	// DisableGlobalProviders skips setting global otel.SetTracerProvider,
	// otel.SetMeterProvider, and otel.SetTextMapPropagator (useful in tests).
	DisableGlobalProviders bool
	// DisableRuntimeCollectors omits Go and process collectors from the private
	// Prometheus registry when true.
	DisableRuntimeCollectors bool
}

// ServiceRuntime holds the initialized OTEL SDK providers, private Prometheus
// registry and HTTP handler, canonical JSON logger, and shutdown hook for a
// long-running Eshu service.
type ServiceRuntime struct {
	Bootstrap      telemetrycontract.Bootstrap
	Logger         *slog.Logger
	TracerProvider *sdktrace.TracerProvider
	MeterProvider  *sdkmetric.MeterProvider
	Registry       *prometheus.Registry
	Propagator     propagation.TextMapPropagator

	metricsHandler http.Handler
	shutdownOnce   sync.Once
	shutdownErr    error
	shutdownFn     func(context.Context) error
}

// BootstrapService initializes OpenTelemetry metrics and traces, a private
// Prometheus /metrics registry, global W3C TraceContext + Baggage propagation,
// and a canonical JSON logger for a long-running Eshu service.
func BootstrapService(ctx context.Context, cfg ServiceConfig) (*ServiceRuntime, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	b, err := buildBootstrap(cfg.ServiceName, cfg.ServiceNamespace)
	if err != nil {
		return nil, fmt.Errorf("invalid service bootstrap config: %w", err)
	}
	otlpCfg, err := resolveOTLP(cfg.OTLPEndpoint, cfg.OTLPProtocol, cfg.OTLPInsecure)
	if err != nil {
		return nil, err
	}

	component := strings.TrimSpace(cfg.Component)
	if component == "" {
		component = b.ServiceName
	}
	runtimeRole := strings.TrimSpace(cfg.RuntimeRole)
	if runtimeRole == "" {
		runtimeRole = component
	}
	writer := cfg.LogWriter
	if writer == nil {
		writer = os.Stderr
	}
	logger := telemetrycontract.NewLoggerWithWriter(b, component, runtimeRole, writer)

	res := buildResource(b, cfg.ServiceVersion)

	tpOpts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res)}
	if otlpCfg.endpoint != "" {
		traceExp, err := newOTLPTraceExporter(ctx, otlpCfg, 0)
		if err != nil {
			return nil, fmt.Errorf("create OTLP trace exporter: %w", err)
		}
		tpOpts = append(tpOpts, sdktrace.WithBatcher(traceExp))
	}
	tp := sdktrace.NewTracerProvider(tpOpts...)

	reg := prometheus.NewRegistry()
	if !cfg.DisableRuntimeCollectors {
		reg.MustRegister(
			collectors.NewGoCollector(),
			collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		)
	}
	promExp, err := otelprom.New(
		otelprom.WithRegisterer(reg),
		otelprom.WithResourceAsConstantLabels(
			attribute.NewAllowKeysFilter(serviceResourceLabelKeys...),
		),
	)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, fmt.Errorf("create Prometheus exporter: %w", err)
	}

	mpOpts := []sdkmetric.Option{
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(promExp),
	}
	if otlpCfg.endpoint != "" {
		metricExp, err := newOTLPMetricExporter(ctx, otlpCfg)
		if err != nil {
			_ = tp.Shutdown(ctx)
			return nil, fmt.Errorf("create OTLP metric exporter: %w", err)
		}
		mpOpts = append(mpOpts, sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)))
	}
	mp := sdkmetric.NewMeterProvider(mpOpts...)

	prop := NewPropagator()
	if !cfg.DisableGlobalProviders {
		otel.SetTextMapPropagator(prop)
		otel.SetTracerProvider(tp)
		otel.SetMeterProvider(mp)
	}

	rt := &ServiceRuntime{
		Bootstrap:      b,
		Logger:         logger,
		TracerProvider: tp,
		MeterProvider:  mp,
		Registry:       reg,
		Propagator:     prop,
		metricsHandler: promhttp.HandlerFor(reg, promhttp.HandlerOpts{}),
		shutdownFn: func(sctx context.Context) error {
			if sctx == nil {
				sctx = context.Background()
			}
			var errs []error
			if err := tp.Shutdown(sctx); err != nil {
				errs = append(errs, fmt.Errorf("trace provider shutdown: %w", err))
			}
			if err := mp.Shutdown(sctx); err != nil {
				errs = append(errs, fmt.Errorf("meter provider shutdown: %w", err))
			}
			return errors.Join(errs...)
		},
	}
	return rt, nil
}

// MetricsHandler returns the HTTP handler serving Prometheus exposition format
// from this service's private registry (never prometheus.DefaultRegisterer).
func (r *ServiceRuntime) MetricsHandler() http.Handler {
	if r == nil {
		return nil
	}
	return r.metricsHandler
}

// Meter returns a named OTEL Meter from the service's MeterProvider.
func (r *ServiceRuntime) Meter(name string, opts ...metric.MeterOption) metric.Meter {
	if strings.TrimSpace(name) == "" {
		name = r.Bootstrap.MeterName
	}
	return r.MeterProvider.Meter(name, opts...)
}

// Tracer returns a named OTEL Tracer from the service's TracerProvider.
func (r *ServiceRuntime) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	if strings.TrimSpace(name) == "" {
		name = r.Bootstrap.TracerName
	}
	return r.TracerProvider.Tracer(name, opts...)
}

// Shutdown flushes and closes the TracerProvider and MeterProvider. It is
// idempotent and safe to call multiple times.
func (r *ServiceRuntime) Shutdown(ctx context.Context) error {
	if r == nil || r.shutdownFn == nil {
		return nil
	}
	r.shutdownOnce.Do(func() {
		r.shutdownErr = r.shutdownFn(ctx)
	})
	return r.shutdownErr
}
