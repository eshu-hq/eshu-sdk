// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"reflect"
	"testing"

	observabilityv1 "github.com/eshu-hq/eshu-sdk/factschema/observability/v1"
)

func ptrStr(v string) *string       { return &v }
func ptrInt(v int) *int             { return &v }
func ptrInt64(v int64) *int64       { return &v }
func ptrFloat64(v float64) *float64 { return &v }
func ptrBool(v bool) *bool          { return &v }

func jsonRoundTripPayloadMap(t *testing.T, in map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("json.Marshal(payload) error = %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("json.Unmarshal(payload) error = %v", err)
	}
	return out
}

func TestObservabilityExpandedStructsRoundTrip(t *testing.T) {
	t.Parallel()

	t.Run("observed_dashboard", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ObservedDashboard{
			SourceInstanceID:  "grafana:prod",
			ProviderObjectUID: "dash-checkout",
			DashboardUID:      ptrStr("dash-checkout"),
			FolderUID:         ptrStr("folder-payments"),
			DatasourceUID:     ptrStr("prom-main"),
			Title:             ptrStr("Checkout Latency"),
			FolderTitle:       ptrStr("Payments"),
			SanitizedURL:      ptrStr("https://grafana.internal/d/dash-checkout/checkout-latency"),
			Tags:              []string{"tier1", "checkout"},
			DatasourceUIDs:    []string{"prom-main", "loki-main"},
			DatasourceNames:   []string{"Prometheus Prod", "Loki Prod"},
			DatasourceTypes:   []string{"prometheus", "loki"},
			PanelCount:        ptrInt(12),
			ReferencedMetrics: []string{"http_request_duration_seconds_bucket", "checkout_orders_total"},
			ReferencedQueries: []string{`sum(rate(checkout_orders_total{service="checkout"}[5m]))`},
			ReferencedLabels: []observabilityv1.LabelValueSet{
				{Name: "namespace", Values: []string{"prod-payments"}},
				{Name: "service", Values: []string{"checkout"}},
			},
			UpdatedAt:      ptrStr("2026-12-09T12:00:00Z"),
			DatasourceType: ptrStr("prometheus"),
			IsDefault:      ptrBool(true),
			Access:         ptrStr("proxy"),
		}
		payload, err := EncodeObservabilityObservedDashboard(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityObservedDashboard() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeObservabilityObservedDashboard(Envelope{
				FactKind:      FactKindObservabilityObservedDashboard,
				SchemaVersion: "1.0.0",
				Payload:       mode.m,
			})
			if err != nil {
				t.Fatalf("%s decode error = %v", mode.name, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s round-trip mismatch:\n got = %#v\nwant = %#v", mode.name, got, want)
			}
		}
	})

	t.Run("observed_rule", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ObservedRule{
			SourceInstanceID: "mimir:prod",
			AlertRuleUID:     ptrStr("rule-high-error-rate"),
			FolderUID:        ptrStr("folder-payments"),
			RuleGroup:        ptrStr("checkout-slo"),
			RuleName:         ptrStr("CheckoutHighErrorRate"),
			Title:            ptrStr("Checkout High Error Rate"),
			GroupName:        ptrStr("checkout-slo"),
			FolderTitle:      ptrStr("Payments"),
			Namespace:        ptrStr("prod-payments"),
			File:             ptrStr("/rules/checkout.yaml"),
			RuleType:         ptrStr("alerting"),
			Expression:       ptrStr(`sum(rate(http_requests_total{service="checkout",code=~"5.."}[5m])) > 0.05`),
			State:            ptrStr("firing"),
			For:              ptrStr("5m"),
			Condition:        ptrStr("C"),
			NoDataState:      ptrStr("NoData"),
			ExecErrState:     ptrStr("Alerting"),
			DatasourceUIDs:   []string{"mimir-main"},
			Labels: map[string]string{
				"severity":  "critical",
				"service":   "checkout",
				"namespace": "prod-payments",
				"team":      "payments",
			},
			Annotations: map[string]string{
				"summary":     "Checkout 5xx error rate exceeds 5%",
				"runbook_url": "https://runbooks.internal/checkout-5xx",
			},
			ReferencedMetrics: []string{"http_requests_total"},
			ReferencedLabels: []observabilityv1.LabelValueSet{
				{Name: "service", Values: []string{"checkout"}},
			},
			SanitizedURL:     ptrStr("https://grafana.internal/alerting/grafana/rule-high-error-rate/view"),
			ActiveAlertCount: ptrInt(2),
			UpdatedAt:        ptrStr("2026-12-09T12:05:00Z"),
			LastEvaluationAt: ptrStr("2026-12-09T12:06:00Z"),
		}
		payload, err := EncodeObservabilityObservedRule(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityObservedRule() error = %v", err)
		}
		got, err := DecodeObservabilityObservedRule(Envelope{
			FactKind:      FactKindObservabilityObservedRule,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeObservabilityObservedRule() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("observed_target", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ObservedTarget{
			SourceInstanceID:   "prometheus:prod",
			ProviderObjectUID:  "target-checkout-0",
			Provider:           ptrStr("prometheus"),
			Job:                ptrStr("checkout-api"),
			SanitizedScrapeURL: ptrStr("https://checkout-api.prod-payments.svc:8080/metrics"),
			ScrapePool:         ptrStr("kubernetes-service-endpoints"),
			Health:             ptrStr("up"),
			Labels: map[string]string{
				"job":       "checkout-api",
				"namespace": "prod-payments",
				"service":   "checkout",
				"cluster":   "prod-us-east-1",
			},
			DiscoveredLabelValues: []observabilityv1.LabelValueSet{
				{Name: "job", Values: []string{"checkout-api", "payments-api"}},
				{Name: "namespace", Values: []string{"prod-payments"}},
			},
		}
		payload, err := EncodeObservabilityObservedTarget(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityObservedTarget() error = %v", err)
		}
		got, err := DecodeObservabilityObservedTarget(Envelope{
			FactKind:      FactKindObservabilityObservedTarget,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeObservabilityObservedTarget() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("observed_log_signal", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ObservedLogSignal{
			SourceInstanceID:  "loki:prod",
			ProviderObjectUID: "log-stream-checkout",
			StreamLabels: map[string]string{
				"cluster":   "prod-us-east-1",
				"namespace": "prod-payments",
				"service":   "checkout",
				"container": "checkout-api",
			},
			DiscoveredLabelValues: []observabilityv1.LabelValueSet{
				{Name: "namespace", Values: []string{"prod-payments"}},
				{Name: "service", Values: []string{"checkout"}},
			},
			VolumeBytes:      ptrInt64(10485760),
			VolumeStreams:    ptrInt64(14),
			VolumeEntries:    ptrInt64(42000),
			LastSeenAt:       ptrStr("2026-12-09T12:10:00Z"),
			LastEvaluationAt: ptrStr("2026-12-09T12:11:00Z"),
		}
		payload, err := EncodeObservabilityObservedLogSignal(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityObservedLogSignal() error = %v", err)
		}
		got, err := DecodeObservabilityObservedLogSignal(Envelope{
			FactKind:      FactKindObservabilityObservedLogSignal,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeObservabilityObservedLogSignal() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("observed_trace_signal", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ObservedTraceSignal{
			SourceInstanceID:      "tempo:prod",
			ProviderObjectUID:     "trace-service-checkout",
			ServiceName:           ptrStr("checkout-api"),
			ServiceNamespace:      ptrStr("payments"),
			DeploymentEnvironment: ptrStr("production"),
			K8sNamespaceName:      ptrStr("prod-payments"),
			K8sDeploymentName:     ptrStr("checkout-api"),
			K8sClusterName:        ptrStr("prod-us-east-1"),
			TagScope:              ptrStr("resource"),
			ResourceTags: map[string]string{
				"service.name":           "checkout-api",
				"deployment.environment": "production",
			},
			DiscoveredTagValues: []observabilityv1.LabelValueSet{
				{Name: "service.name", Values: []string{"checkout-api", "payments-worker"}},
			},
		}
		payload, err := EncodeObservabilityObservedTraceSignal(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityObservedTraceSignal() error = %v", err)
		}
		got, err := DecodeObservabilityObservedTraceSignal(Envelope{
			FactKind:      FactKindObservabilityObservedTraceSignal,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeObservabilityObservedTraceSignal() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("source_instance", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.SourceInstance{
			SourceInstanceID: "grafana:prod:ds-prom",
			Provider:         ptrStr("grafana"),
			Name:             ptrStr("Prometheus Prod"),
			DatasourceType:   ptrStr("prometheus"),
			SanitizedURL:     ptrStr("https://mimir.internal/prometheus"),
			IsDefault:        ptrBool(true),
			Access:           ptrStr("proxy"),
		}
		payload, err := EncodeObservabilitySourceInstance(want)
		if err != nil {
			t.Fatalf("EncodeObservabilitySourceInstance() error = %v", err)
		}
		got, err := DecodeObservabilitySourceInstance(Envelope{
			FactKind:      FactKindObservabilitySourceInstance,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeObservabilitySourceInstance() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})
}
