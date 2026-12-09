// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"reflect"
	"testing"

	observabilityv1 "github.com/eshu-hq/eshu-sdk/factschema/observability/v1"
)

func TestObservabilityNewKindsRoundTripAndRequired(t *testing.T) {
	t.Parallel()

	t.Run("contact_point", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ContactPoint{
			SourceInstanceID: "grafana:prod",
			ContactPointUID:  "cp-pagerduty-payments",
			Provider:         ptrStr("grafana"),
			Name:             ptrStr("Payments PagerDuty"),
			IntegrationType:  ptrStr("pagerduty"),
			TargetIdentifier: ptrStr("payments-oncall-service"),
			RouteMatchers:    map[string]string{"team": "payments", "severity": "critical"},
			Routes: []observabilityv1.NotificationRoute{
				{
					Matchers: []string{"team=payments", "severity=~critical|high"},
					GroupBy:  []string{"alertname", "service"},
					Continue: ptrBool(true),
					Receiver: ptrStr("Payments PagerDuty"),
				},
			},
			IsDefault:             ptrBool(false),
			DisableResolveMessage: ptrBool(false),
			UpdatedAt:             ptrStr("2026-12-09T12:00:00Z"),
			ObservedAt:            ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeObservabilityContactPoint(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityContactPoint() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeObservabilityContactPoint(Envelope{
				FactKind:      FactKindObservabilityContactPoint,
				SchemaVersion: "1.0.0",
				Payload:       mode.m,
			})
			if err != nil {
				t.Fatalf("%s DecodeObservabilityContactPoint() error = %v", mode.name, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s round-trip mismatch:\n got = %#v\nwant = %#v", mode.name, got, want)
			}
		}

		delete(payload, "contact_point_uid")
		_, err = DecodeObservabilityContactPoint(Envelope{
			FactKind:      FactKindObservabilityContactPoint,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		var decodeErr *DecodeError
		if !errors.As(err, &decodeErr) || decodeErr.Field != "contact_point_uid" || decodeErr.Classification != ClassificationInputInvalid {
			t.Fatalf("missing contact_point_uid error = %v, want *DecodeError(field=contact_point_uid, input_invalid)", err)
		}
	})

	t.Run("active_alert", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ActiveAlert{
			SourceInstanceID:      "mimir:prod",
			AlertUID:              "alert-fp-abc123",
			Provider:              ptrStr("mimir"),
			Fingerprint:           ptrStr("abc123def456"),
			RuleUID:               ptrStr("rule-high-error-rate"),
			RuleName:              ptrStr("CheckoutHighErrorRate"),
			GroupName:             ptrStr("checkout-slo"),
			State:                 ptrStr("firing"),
			Severity:              ptrStr("critical"),
			Labels:                map[string]string{"service": "checkout", "severity": "critical"},
			Annotations:           map[string]string{"summary": "High 5xx rate", "runbook_url": "https://runbooks.internal/checkout"},
			ActiveAt:              ptrStr("2026-12-09T11:55:00Z"),
			UpdatedAt:             ptrStr("2026-12-09T12:10:00Z"),
			SanitizedGeneratorURL: ptrStr("https://mimir.internal/graph"),
			Value:                 ptrStr("0.082"),
			ObservedAt:            ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeObservabilityActiveAlert(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityActiveAlert() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeObservabilityActiveAlert(Envelope{
				FactKind:      FactKindObservabilityActiveAlert,
				SchemaVersion: "1.0.0",
				Payload:       mode.m,
			})
			if err != nil {
				t.Fatalf("%s DecodeObservabilityActiveAlert() error = %v", mode.name, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s round-trip mismatch:\n got = %#v\nwant = %#v", mode.name, got, want)
			}
		}
	})

	t.Run("service_graph_edge", func(t *testing.T) {
		t.Parallel()
		want := observabilityv1.ServiceGraphEdge{
			SourceInstanceID: "tempo:prod",
			ClientService:    "api-gateway",
			ServerService:    "checkout-api",
			Provider:         ptrStr("tempo"),
			ClientNamespace:  ptrStr("prod-edge"),
			ServerNamespace:  ptrStr("prod-payments"),
			ConnectionType:   ptrStr("http"),
			RequestRate:      ptrFloat64(125.5),
			ErrorRate:        ptrFloat64(0.002),
			RequestCount:     ptrInt64(7530),
			ErrorCount:       ptrInt64(15),
			P95LatencyMs:     ptrFloat64(42.8),
			WindowSeconds:    ptrInt64(60),
			ObservedAt:       ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeObservabilityServiceGraphEdge(want)
		if err != nil {
			t.Fatalf("EncodeObservabilityServiceGraphEdge() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeObservabilityServiceGraphEdge(Envelope{
				FactKind:      FactKindObservabilityServiceGraphEdge,
				SchemaVersion: "1.0.0",
				Payload:       mode.m,
			})
			if err != nil {
				t.Fatalf("%s DecodeObservabilityServiceGraphEdge() error = %v", mode.name, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s round-trip mismatch:\n got = %#v\nwant = %#v", mode.name, got, want)
			}
		}
	})
}

func TestObservabilityLegacyFingerprintPayloadsRemainCompatible(t *testing.T) {
	t.Parallel()

	legacyDash, err := DecodeObservabilityObservedDashboard(Envelope{
		FactKind:      FactKindObservabilityObservedDashboard,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":            "grafana:prod",
			"provider_object_uid":           "dash-1",
			"resource_identity_fingerprint": "sha256:aaaa",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedDashboard decode error = %v", err)
	}
	if legacyDash.Title != nil || legacyDash.PanelCount != nil || len(legacyDash.Tags) != 0 {
		t.Fatalf("legacy ObservedDashboard should leave new fields unset, got %#v", legacyDash)
	}

	legacyRule, err := DecodeObservabilityObservedRule(Envelope{
		FactKind:      FactKindObservabilityObservedRule,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":          "grafana:prod",
			"alert_rule_uid":              "rule-1",
			"alert_rule_name_fingerprint": "sha256:bbbb",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedRule decode error = %v", err)
	}
	if legacyRule.Expression != nil || legacyRule.ActiveAlertCount != nil || legacyRule.Labels != nil {
		t.Fatalf("legacy ObservedRule should leave new fields unset, got %#v", legacyRule)
	}

	legacyTarget, err := DecodeObservabilityObservedTarget(Envelope{
		FactKind:      FactKindObservabilityObservedTarget,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":            "prometheus:prod",
			"provider_object_uid":           "target-1",
			"selector_identity_fingerprint": "sha256:cccc",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedTarget decode error = %v", err)
	}
	if legacyTarget.Job != nil || legacyTarget.Labels != nil {
		t.Fatalf("legacy ObservedTarget should leave new fields unset, got %#v", legacyTarget)
	}

	legacyLog, err := DecodeObservabilityObservedLogSignal(Envelope{
		FactKind:      FactKindObservabilityObservedLogSignal,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":         "loki:prod",
			"provider_object_uid":        "log-1",
			"label_identity_fingerprint": "sha256:dddd",
			"series_fingerprint":         "sha256:eeee",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedLogSignal decode error = %v", err)
	}
	if legacyLog.StreamLabels != nil || legacyLog.VolumeBytes != nil {
		t.Fatalf("legacy ObservedLogSignal should leave new fields unset, got %#v", legacyLog)
	}

	legacyTrace, err := DecodeObservabilityObservedTraceSignal(Envelope{
		FactKind:      FactKindObservabilityObservedTraceSignal,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":             "tempo:prod",
			"provider_object_uid":            "trace-1",
			"trace_tag_identity_fingerprint": "sha256:ffff",
			"tag_name":                       "service.name",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedTraceSignal decode error = %v", err)
	}
	if legacyTrace.ServiceName != nil || legacyTrace.ResourceTags != nil {
		t.Fatalf("legacy ObservedTraceSignal should leave new fields unset, got %#v", legacyTrace)
	}
}

func TestObservabilityTypedDecodeDropsForbiddenKeys(t *testing.T) {
	t.Parallel()

	raw := map[string]any{
		"source_instance_id":  "loki:prod",
		"provider_object_uid": "log-1",
		"log_body":            "sensitive user log line",
		"raw_log":             "password=supersecret",
		"token":               "glsa_secret",
		"password":            "hunter2",
		"basic_auth_password": "secret",
		"webhook_secret":      "whsec_123",
	}
	decoded, err := DecodeObservabilityObservedLogSignal(Envelope{
		FactKind:      FactKindObservabilityObservedLogSignal,
		SchemaVersion: "1.0.0",
		Payload:       raw,
	})
	if err != nil {
		t.Fatalf("decode error = %v", err)
	}
	reencoded, err := EncodeObservabilityObservedLogSignal(decoded)
	if err != nil {
		t.Fatalf("re-encode error = %v", err)
	}
	for _, forbidden := range []string{"log_body", "raw_log", "token", "password", "basic_auth_password", "webhook_secret"} {
		if _, present := reencoded[forbidden]; present {
			t.Fatalf("re-encoded ObservedLogSignal retained forbidden key %q", forbidden)
		}
	}
}
