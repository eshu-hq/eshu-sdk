// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"math"
	"testing"

	observabilityv1 "github.com/eshu-hq/eshu-sdk/factschema/observability/v1"
)

func assertInputInvalidDecodeErr(t *testing.T, err error, wantFactKind string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want *DecodeError(factKind=%q, classification=%q)", wantFactKind, ClassificationInputInvalid)
	}
	var decodeErr *DecodeError
	if !errors.As(err, &decodeErr) {
		t.Fatalf("error = %T (%v), want *DecodeError", err, err)
	}
	if decodeErr.FactKind != wantFactKind {
		t.Fatalf("DecodeError.FactKind = %q, want %q", decodeErr.FactKind, wantFactKind)
	}
	if decodeErr.Classification != ClassificationInputInvalid {
		t.Fatalf("DecodeError.Classification = %q, want %q", decodeErr.Classification, ClassificationInputInvalid)
	}
}

func TestObservabilityAndIncidentNewKinds_RejectBlankAndNullRequiredFields(t *testing.T) {
	t.Parallel()

	strictKinds := []string{
		FactKindObservabilityContactPoint,
		FactKindObservabilityActiveAlert,
		FactKindObservabilityServiceGraphEdge,
		FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
		FactKindIncidentRoutingObservedPagerDutySchedule,
		FactKindIncidentRoutingObservedPagerDutyServiceDependency,
		FactKindIncidentAlert,
	}

	for _, kind := range strictKinds {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			for _, field := range requiredFieldsForKind(t, kind) {
				for _, tc := range []struct {
					name  string
					value any
				}{
					{"explicit_null", nil},
					{"empty_string", ""},
					{"whitespace_only", "   \t\n  "},
					{"wrong_type_number", 42},
				} {
					t.Run(field+"/"+tc.name, func(t *testing.T) {
						t.Parallel()
						payload := fullPayloadForKind(t, kind)
						payload[field] = tc.value
						err := decodeByKind(t, kind, payload)
						assertInputInvalidDecodeErr(t, err, kind)
					})
				}
			}
		})
	}
}

func TestObservabilityServiceGraphEdge_RejectsNonFiniteAndOutOfRangeNumerics(t *testing.T) {
	t.Parallel()

	base := func() map[string]any {
		return map[string]any{
			"source_instance_id": "tempo:prod",
			"client_service":     "api-gateway",
			"server_service":     "checkout-api",
		}
	}

	cases := []struct {
		name  string
		field string
		value any
	}{
		{"request_rate_nan", "request_rate", math.NaN()},
		{"request_rate_pos_inf", "request_rate", math.Inf(1)},
		{"request_rate_neg_inf", "request_rate", math.Inf(-1)},
		{"request_rate_float32_nan", "request_rate", float32(math.NaN())},
		{"request_rate_float32_inf", "request_rate", float32(math.Inf(1))},
		{"request_rate_negative", "request_rate", -0.1},
		{"error_rate_nan", "error_rate", math.NaN()},
		{"error_rate_negative", "error_rate", -0.01},
		{"p95_latency_ms_inf", "p95_latency_ms", math.Inf(1)},
		{"p95_latency_ms_negative", "p95_latency_ms", -1.0},
		{"request_count_negative", "request_count", int64(-1)},
		{"error_count_negative", "error_count", int64(-1)},
		{"window_seconds_zero", "window_seconds", int64(0)},
		{"window_seconds_negative", "window_seconds", int64(-60)},
		{"request_rate_wrong_type", "request_rate", "fast"},
		{"window_seconds_wrong_type", "window_seconds", "60s"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			payload := base()
			payload[tc.field] = tc.value
			_, err := DecodeObservabilityServiceGraphEdge(Envelope{
				FactKind:      FactKindObservabilityServiceGraphEdge,
				SchemaVersion: "1.0.0",
				Payload:       payload,
			})
			assertInputInvalidDecodeErr(t, err, FactKindObservabilityServiceGraphEdge)
		})
	}

	t.Run("encode_rejects_nan_and_inf", func(t *testing.T) {
		t.Parallel()
		for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			_, err := EncodeObservabilityServiceGraphEdge(observabilityv1.ServiceGraphEdge{
				SourceInstanceID: "tempo:prod",
				ClientService:    "api-gateway",
				ServerService:    "checkout-api",
				RequestRate:      ptrFloat64(v),
			})
			if err == nil {
				t.Fatalf("EncodeObservabilityServiceGraphEdge(RequestRate=%v) error = nil, want non-nil", v)
			}
		}
	})
}

func TestObservabilityAndIncident_RejectsNegativeCountsAndInvalidLevels(t *testing.T) {
	t.Parallel()

	t.Run("observed_dashboard_panel_count_negative", func(t *testing.T) {
		t.Parallel()
		_, err := DecodeObservabilityObservedDashboard(Envelope{
			FactKind:      FactKindObservabilityObservedDashboard,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"source_instance_id":  "grafana:prod",
				"provider_object_uid": "dash-1",
				"panel_count":         -1,
			},
		})
		assertInputInvalidDecodeErr(t, err, FactKindObservabilityObservedDashboard)
	})

	t.Run("observed_rule_active_alert_count_negative", func(t *testing.T) {
		t.Parallel()
		_, err := DecodeObservabilityObservedRule(Envelope{
			FactKind:      FactKindObservabilityObservedRule,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"active_alert_count": -2,
			},
		})
		assertInputInvalidDecodeErr(t, err, FactKindObservabilityObservedRule)
	})

	for _, field := range []string{"volume_bytes", "volume_streams", "volume_entries"} {
		t.Run("observed_log_signal_"+field+"_negative", func(t *testing.T) {
			t.Parallel()
			_, err := DecodeObservabilityObservedLogSignal(Envelope{
				FactKind:      FactKindObservabilityObservedLogSignal,
				SchemaVersion: "1.0.0",
				Payload: map[string]any{
					"source_instance_id":  "loki:prod",
					"provider_object_uid": "log-1",
					field:                 int64(-1),
				},
			})
			assertInputInvalidDecodeErr(t, err, FactKindObservabilityObservedLogSignal)
		})
	}

	t.Run("incident_record_alert_count_negative", func(t *testing.T) {
		t.Parallel()
		_, err := DecodeIncidentRecord(Envelope{
			FactKind:      FactKindIncidentRecord,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"provider":             "pagerduty",
				"provider_incident_id": "PINC1",
				"alert_count":          -1,
			},
		})
		assertInputInvalidDecodeErr(t, err, FactKindIncidentRecord)
	})

	t.Run("escalation_policy_num_loops_negative", func(t *testing.T) {
		t.Parallel()
		_, err := DecodeIncidentRoutingObservedPagerDutyEscalationPolicy(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"provider":  "pagerduty",
				"policy_id": "POL1",
				"num_loops": -1,
			},
		})
		assertInputInvalidDecodeErr(t, err, FactKindIncidentRoutingObservedPagerDutyEscalationPolicy)
	})

	t.Run("escalation_policy_rule_delay_negative", func(t *testing.T) {
		t.Parallel()
		_, err := DecodeIncidentRoutingObservedPagerDutyEscalationPolicy(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"provider":  "pagerduty",
				"policy_id": "POL1",
				"rules": []any{
					map[string]any{"escalation_delay_in_minutes": -5},
				},
			},
		})
		assertInputInvalidDecodeErr(t, err, FactKindIncidentRoutingObservedPagerDutyEscalationPolicy)
	})

	for _, lvl := range []int{0, -1} {
		t.Run("schedule_escalation_level_non_positive", func(t *testing.T) {
			t.Parallel()
			_, err := DecodeIncidentRoutingObservedPagerDutySchedule(Envelope{
				FactKind:      FactKindIncidentRoutingObservedPagerDutySchedule,
				SchemaVersion: "1.0.0",
				Payload: map[string]any{
					"provider":    "pagerduty",
					"schedule_id": "SCHED1",
					"current_on_calls": []any{
						map[string]any{"escalation_level": lvl},
					},
				},
			})
			assertInputInvalidDecodeErr(t, err, FactKindIncidentRoutingObservedPagerDutySchedule)
		})
	}
}

func TestObservabilityAndIncident_RejectsMalformedTimestamps(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		kind    string
		payload map[string]any
	}{
		{
			name: "observed_dashboard_updated_at",
			kind: FactKindObservabilityObservedDashboard,
			payload: map[string]any{
				"source_instance_id":  "grafana:prod",
				"provider_object_uid": "dash-1",
				"updated_at":          "not-a-timestamp",
			},
		},
		{
			name: "observed_rule_updated_at",
			kind: FactKindObservabilityObservedRule,
			payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"updated_at":         "not-a-timestamp",
			},
		},
		{
			name: "observed_rule_last_evaluation_at",
			kind: FactKindObservabilityObservedRule,
			payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"last_evaluation_at": "2026/12/09",
			},
		},
		{
			name: "observed_log_signal_last_seen_at",
			kind: FactKindObservabilityObservedLogSignal,
			payload: map[string]any{
				"source_instance_id":  "loki:prod",
				"provider_object_uid": "log-1",
				"last_seen_at":        "yesterday",
			},
		},
		{
			name: "observed_log_signal_last_evaluation_at",
			kind: FactKindObservabilityObservedLogSignal,
			payload: map[string]any{
				"source_instance_id":  "loki:prod",
				"provider_object_uid": "log-1",
				"last_evaluation_at":  "invalid",
			},
		},
		{
			name: "contact_point_updated_at",
			kind: FactKindObservabilityContactPoint,
			payload: map[string]any{
				"source_instance_id": "grafana:prod",
				"contact_point_uid":  "cp-1",
				"updated_at":         "not-a-timestamp",
			},
		},
		{
			name: "contact_point_observed_at",
			kind: FactKindObservabilityContactPoint,
			payload: map[string]any{
				"source_instance_id": "grafana:prod",
				"contact_point_uid":  "cp-1",
				"observed_at":        "",
			},
		},
		{
			name: "active_alert_active_at",
			kind: FactKindObservabilityActiveAlert,
			payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"alert_uid":          "a-1",
				"active_at":          "not-a-timestamp",
			},
		},
		{
			name: "active_alert_updated_at",
			kind: FactKindObservabilityActiveAlert,
			payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"alert_uid":          "a-1",
				"updated_at":         "not-a-timestamp",
			},
		},
		{
			name: "active_alert_observed_at",
			kind: FactKindObservabilityActiveAlert,
			payload: map[string]any{
				"source_instance_id": "mimir:prod",
				"alert_uid":          "a-1",
				"observed_at":        "not-a-timestamp",
			},
		},
		{
			name: "service_graph_edge_observed_at",
			kind: FactKindObservabilityServiceGraphEdge,
			payload: map[string]any{
				"source_instance_id": "tempo:prod",
				"client_service":     "a",
				"server_service":     "b",
				"observed_at":        "not-a-timestamp",
			},
		},
		{
			name: "escalation_policy_observed_at",
			kind: FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
			payload: map[string]any{
				"provider":    "pagerduty",
				"policy_id":   "POL1",
				"observed_at": "not-a-timestamp",
			},
		},
		{
			name: "schedule_observed_at",
			kind: FactKindIncidentRoutingObservedPagerDutySchedule,
			payload: map[string]any{
				"provider":    "pagerduty",
				"schedule_id": "SCHED1",
				"observed_at": "not-a-timestamp",
			},
		},
		{
			name: "schedule_on_call_start",
			kind: FactKindIncidentRoutingObservedPagerDutySchedule,
			payload: map[string]any{
				"provider":    "pagerduty",
				"schedule_id": "SCHED1",
				"current_on_calls": []any{
					map[string]any{"start": "not-a-timestamp"},
				},
			},
		},
		{
			name: "schedule_on_call_end",
			kind: FactKindIncidentRoutingObservedPagerDutySchedule,
			payload: map[string]any{
				"provider":    "pagerduty",
				"schedule_id": "SCHED1",
				"current_on_calls": []any{
					map[string]any{"end": "not-a-timestamp"},
				},
			},
		},
		{
			name: "service_dependency_observed_at",
			kind: FactKindIncidentRoutingObservedPagerDutyServiceDependency,
			payload: map[string]any{
				"provider":              "pagerduty",
				"dependency_id":         "DEP1",
				"dependent_service_id":  "SVC1",
				"supporting_service_id": "SVC2",
				"observed_at":           "not-a-timestamp",
			},
		},
		{
			name: "incident_alert_created_at",
			kind: FactKindIncidentAlert,
			payload: map[string]any{
				"provider":    "pagerduty",
				"alert_id":    "A1",
				"incident_id": "I1",
				"created_at":  "not-a-timestamp",
			},
		},
		{
			name: "incident_alert_observed_at",
			kind: FactKindIncidentAlert,
			payload: map[string]any{
				"provider":    "pagerduty",
				"alert_id":    "A1",
				"incident_id": "I1",
				"observed_at": "not-a-timestamp",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := decodeByKind(t, tc.kind, tc.payload)
			assertInputInvalidDecodeErr(t, err, tc.kind)
		})
	}

	t.Run("existing_kinds_allow_empty_optional_timestamp_for_backward_compat", func(t *testing.T) {
		t.Parallel()
		if _, err := DecodeObservabilityObservedDashboard(Envelope{
			FactKind:      FactKindObservabilityObservedDashboard,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"source_instance_id":  "grafana:prod",
				"provider_object_uid": "dash-1",
				"updated_at":          "",
			},
		}); err != nil {
			t.Fatalf("empty updated_at on legacy ObservedDashboard error = %v, want nil", err)
		}
	})
}

func TestDecodeStringMap_RejectsExplicitNullValue(t *testing.T) {
	t.Parallel()

	_, err := DecodeObservabilityContactPoint(Envelope{
		FactKind:      FactKindObservabilityContactPoint,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id": "grafana:prod",
			"contact_point_uid":  "cp-1",
			"route_matchers": map[string]any{
				"team": nil,
			},
		},
	})
	assertInputInvalidDecodeErr(t, err, FactKindObservabilityContactPoint)
}

func TestObservabilityLabelValueSet_RejectsBlankName(t *testing.T) {
	t.Parallel()

	_, err := DecodeObservabilityObservedDashboard(Envelope{
		FactKind:      FactKindObservabilityObservedDashboard,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"source_instance_id":  "grafana:prod",
			"provider_object_uid": "dash-1",
			"referenced_labels": []any{
				map[string]any{"name": "   ", "values": []any{"checkout"}},
			},
		},
	})
	assertInputInvalidDecodeErr(t, err, FactKindObservabilityObservedDashboard)
}
