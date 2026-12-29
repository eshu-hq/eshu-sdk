// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package otel

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/telemetrycontract"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// OTLPProtocol selects the OTLP transport protocol when an OTLP endpoint is set.
type OTLPProtocol string

const (
	// OTLPProtocolGRPC exports over OTLP/gRPC (default when unspecified).
	OTLPProtocolGRPC OTLPProtocol = "grpc"
	// OTLPProtocolHTTP exports over OTLP/HTTP protobuf.
	OTLPProtocolHTTP OTLPProtocol = "http/protobuf"
)

type resolvedOTLP struct {
	endpoint string
	urlPath  string
	protocol OTLPProtocol
	insecure bool
}

func resolveOTLP(endpoint string, protocol OTLPProtocol, insecure bool) (resolvedOTLP, error) {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		ep = strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	}
	if ep == "" {
		return resolvedOTLP{}, nil
	}

	protoRaw := strings.TrimSpace(string(protocol))
	if protoRaw == "" {
		protoRaw = strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_PROTOCOL"))
	}
	var proto OTLPProtocol
	switch strings.ToLower(protoRaw) {
	case "", "grpc":
		proto = OTLPProtocolGRPC
	case "http/protobuf", "http":
		proto = OTLPProtocolHTTP
	default:
		return resolvedOTLP{}, fmt.Errorf("unsupported OTLP protocol %q (want %q or %q)", protoRaw, OTLPProtocolGRPC, OTLPProtocolHTTP)
	}

	insec := insecure || strings.EqualFold(strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_INSECURE")), "true")
	host := ep
	var urlPath string
	if strings.Contains(ep, "://") {
		u, err := url.Parse(ep)
		if err != nil {
			return resolvedOTLP{}, fmt.Errorf("invalid OTLP endpoint %q: %w", ep, err)
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme != "http" && scheme != "https" {
			return resolvedOTLP{}, fmt.Errorf("unsupported OTLP endpoint scheme %q (want http or https)", u.Scheme)
		}
		if strings.TrimSpace(u.Host) == "" {
			return resolvedOTLP{}, fmt.Errorf("invalid OTLP endpoint %q: host is empty", ep)
		}
		host = u.Host
		if scheme == "http" {
			insec = true
		}
		trimmedPath := strings.TrimRight(u.Path, "/")
		if trimmedPath != "" {
			urlPath = trimmedPath
		}
	}

	return resolvedOTLP{
		endpoint: host,
		urlPath:  urlPath,
		protocol: proto,
		insecure: insec,
	}, nil
}

func buildBootstrap(serviceName, serviceNamespace string) (telemetrycontract.Bootstrap, error) {
	b, err := telemetrycontract.NewBootstrap(serviceName)
	if err != nil {
		return telemetrycontract.Bootstrap{}, err
	}
	if ns := strings.TrimSpace(serviceNamespace); ns != "" {
		b.ServiceNamespace = ns
	}
	if err := b.Validate(); err != nil {
		return telemetrycontract.Bootstrap{}, err
	}
	return b, nil
}

func buildResource(b telemetrycontract.Bootstrap, serviceVersion string) *resource.Resource {
	attrs := []attribute.KeyValue{
		attribute.String("service.name", b.ServiceName),
		attribute.String("service.namespace", b.ServiceNamespace),
	}
	if v := strings.TrimSpace(serviceVersion); v != "" {
		attrs = append(attrs, attribute.String("service.version", v))
	}
	// Empty schema URL avoids semconv schema URL conflicts when callers merge
	// resources across SDK versions.
	return resource.NewWithAttributes("", attrs...)
}

func otlpHTTPPath(prefix, defaultSuffix string) string {
	if prefix == "" {
		return ""
	}
	if strings.HasSuffix(prefix, defaultSuffix) {
		return prefix
	}
	return prefix + defaultSuffix
}

func newOTLPTraceExporter(ctx context.Context, cfg resolvedOTLP, shortLivedTimeout time.Duration) (sdktrace.SpanExporter, error) {
	switch cfg.protocol {
	case OTLPProtocolGRPC:
		opts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(cfg.endpoint)}
		if cfg.insecure {
			opts = append(opts, otlptracegrpc.WithInsecure())
		}
		if shortLivedTimeout > 0 {
			opts = append(opts,
				otlptracegrpc.WithTimeout(shortLivedTimeout),
				otlptracegrpc.WithRetry(otlptracegrpc.RetryConfig{Enabled: false}),
			)
		}
		return otlptracegrpc.New(ctx, opts...)
	case OTLPProtocolHTTP:
		opts := []otlptracehttp.Option{otlptracehttp.WithEndpoint(cfg.endpoint)}
		if cfg.insecure {
			opts = append(opts, otlptracehttp.WithInsecure())
		}
		if p := otlpHTTPPath(cfg.urlPath, "/v1/traces"); p != "" {
			opts = append(opts, otlptracehttp.WithURLPath(p))
		}
		if shortLivedTimeout > 0 {
			opts = append(opts,
				otlptracehttp.WithTimeout(shortLivedTimeout),
				otlptracehttp.WithRetry(otlptracehttp.RetryConfig{Enabled: false}),
			)
		}
		return otlptracehttp.New(ctx, opts...)
	default:
		return nil, fmt.Errorf("unsupported OTLP protocol %q", cfg.protocol)
	}
}

func newOTLPMetricExporter(ctx context.Context, cfg resolvedOTLP) (sdkmetric.Exporter, error) {
	switch cfg.protocol {
	case OTLPProtocolGRPC:
		opts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpoint(cfg.endpoint)}
		if cfg.insecure {
			opts = append(opts, otlpmetricgrpc.WithInsecure())
		}
		return otlpmetricgrpc.New(ctx, opts...)
	case OTLPProtocolHTTP:
		opts := []otlpmetrichttp.Option{otlpmetrichttp.WithEndpoint(cfg.endpoint)}
		if cfg.insecure {
			opts = append(opts, otlpmetrichttp.WithInsecure())
		}
		if p := otlpHTTPPath(cfg.urlPath, "/v1/metrics"); p != "" {
			opts = append(opts, otlpmetrichttp.WithURLPath(p))
		}
		return otlpmetrichttp.New(ctx, opts...)
	default:
		return nil, fmt.Errorf("unsupported OTLP protocol %q", cfg.protocol)
	}
}
