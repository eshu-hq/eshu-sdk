// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"reflect"
	"testing"

	incidentv1 "github.com/eshu-hq/eshu-sdk/factschema/incident/v1"
)

func irPtrStr(s string) *string { return &s }
func irPtrBool(b bool) *bool    { return &b }
func irPtrInt(n int) *int       { return &n }

func TestIncidentRoutingVendorNeutral_RoundTripParity(t *testing.T) {
	t.Parallel()

	t.Run("observed_service", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedService{
			Provider:                  "pagerduty",
			SourceClass:               "observed",
			SourceKind:                "pagerduty_api",
			Outcome:                   "observed",
			ResourceClass:             "service",
			ProviderObjectID:          "PSERVICE1",
			ScopeID:                   "scope-1",
			DeclaredMatchState:        "matched",
			RedactionState:            "none",
			ServiceID:                 "PSERVICE1",
			Status:                    irPtrStr("active"),
			AlertCreation:             irPtrStr("create_alerts_and_incidents"),
			EscalationPolicyReference: irPtrStr("PESCPOL1"),
			TeamReferences:            []string{"PTEAM1"},
			NameFingerprint:           irPtrStr("fp:svc:checkout"),
			CreatedAt:                 irPtrStr("2026-01-01T00:00:00Z"),
			UpdatedAt:                 irPtrStr("2026-12-30T00:00:00Z"),
			Disabled:                  irPtrBool(false),
			Deleted:                   irPtrBool(false),
			ManuallyCreated:           irPtrBool(false),
			DriftCandidateReason:      irPtrStr("none"),
			SourceURL:                 irPtrStr("https://api.pagerduty.com/services/PSERVICE1"),
			CollectorInstanceID:       irPtrStr("collector-pd-1"),
			Name:                      irPtrStr("Checkout API"),
			Description:               irPtrStr("Handles checkout requests"),
			EscalationPolicyID:        irPtrStr("PESCPOL1"),
			EscalationPolicyName:      irPtrStr("Payments Primary"),
			TeamIDs:                   []string{"PTEAM1"},
			TeamNames:                 []string{"Payments"},
			SanitizedHTMLURL:          irPtrStr("https://acme.pagerduty.com/service-directory/PSERVICE1"),
			ServiceType:               irPtrStr("service"),
			PointOfContact:            irPtrStr("Payments Lead"),
		}
		payload, err := EncodeIncidentRoutingObservedService(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedService() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedService(Envelope{
			FactKind:      FactKindIncidentRoutingObservedService,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedService() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeIncidentRoutingObservedService() =\n%#v\nwant\n%#v", got, want)
		}
		// Wire parity: legacy PagerDuty decoder also accepts the exact same payload.
		if _, err := DecodeIncidentRoutingObservedPagerDutyService(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyService,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		}); err != nil {
			t.Fatalf("legacy DecodeIncidentRoutingObservedPagerDutyService() rejected vendor-neutral payload: %v", err)
		}
	})

	t.Run("observed_integration", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedIntegration{
			Provider:             "opsgenie",
			SourceClass:          "observed",
			SourceKind:           "opsgenie_api",
			Outcome:              "observed",
			ResourceClass:        "service_integration",
			ProviderObjectID:     "INT1",
			ScopeID:              "scope-1",
			DeclaredMatchState:   "not_compared",
			RedactionState:       "redacted",
			IntegrationID:        "INT1",
			ServiceReference:     irPtrStr("SVC1"),
			IntegrationType:      irPtrStr("webhook"),
			VendorReference:      irPtrStr("VEND1"),
			RoutingKeyRedacted:   irPtrBool(true),
			NameFingerprint:      irPtrStr("fp:int:grafana"),
			CreatedAt:            irPtrStr("2026-01-01T00:00:00Z"),
			UpdatedAt:            irPtrStr("2026-12-30T00:00:00Z"),
			Disabled:             irPtrBool(false),
			Deleted:              irPtrBool(false),
			ManuallyCreated:      irPtrBool(true),
			DriftCandidateReason: irPtrStr("manual"),
			SourceURL:            irPtrStr("https://api.opsgenie.com/v2/integrations/INT1"),
			CollectorInstanceID:  irPtrStr("collector-og-1"),
			Name:                 irPtrStr("Grafana Alerts"),
			VendorID:             irPtrStr("VEND1"),
			VendorName:           irPtrStr("Grafana"),
			ServiceName:          irPtrStr("Checkout API"),
			SanitizedSummary:     irPtrStr("Inbound Grafana alert webhook"),
		}
		payload, err := EncodeIncidentRoutingObservedIntegration(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedIntegration() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedIntegration(Envelope{
			FactKind:      FactKindIncidentRoutingObservedIntegration,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedIntegration() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeIncidentRoutingObservedIntegration() =\n%#v\nwant\n%#v", got, want)
		}
		if _, err := DecodeIncidentRoutingObservedPagerDutyIntegration(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyIntegration,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		}); err != nil {
			t.Fatalf("legacy DecodeIncidentRoutingObservedPagerDutyIntegration() rejected vendor-neutral payload: %v", err)
		}
	})

	t.Run("observed_escalation_policy", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedEscalationPolicy{
			Provider:     "pagerduty",
			PolicyID:     "PESCPOL1",
			Name:         irPtrStr("Payments Primary"),
			Description:  irPtrStr("Primary escalation policy"),
			NumLoops:     irPtrInt(2),
			TeamIDs:      []string{"PTEAM1"},
			TeamNames:    []string{"Payments"},
			ServiceIDs:   []string{"PSERVICE1"},
			ServiceNames: []string{"Checkout API"},
			Rules: []incidentv1.EscalationRule{
				{
					RuleID:                   irPtrStr("PRULE1"),
					EscalationDelayInMinutes: irPtrInt(15),
					Targets: []incidentv1.EscalationTarget{
						{
							TargetID:   irPtrStr("PSCHED1"),
							TargetType: irPtrStr("schedule_reference"),
							TargetName: irPtrStr("Payments Primary Schedule"),
						},
					},
				},
			},
			SanitizedHTMLURL:    irPtrStr("https://acme.pagerduty.com/escalation_policies#PESCPOL1"),
			ObservedAt:          irPtrStr("2026-12-30T12:15:00Z"),
			CollectorInstanceID: irPtrStr("collector-pd-1"),
		}
		payload, err := EncodeIncidentRoutingObservedEscalationPolicy(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedEscalationPolicy() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedEscalationPolicy(Envelope{
			FactKind:      FactKindIncidentRoutingObservedEscalationPolicy,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedEscalationPolicy() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeIncidentRoutingObservedEscalationPolicy() =\n%#v\nwant\n%#v", got, want)
		}
	})

	t.Run("observed_schedule", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedSchedule{
			Provider:            "pagerduty",
			ScheduleID:          "PSCHED1",
			Name:                irPtrStr("Payments Primary Schedule"),
			Description:         irPtrStr("24x7 primary rotation"),
			TimeZone:            irPtrStr("UTC"),
			TeamIDs:             []string{"PTEAM1"},
			TeamNames:           []string{"Payments"},
			EscalationPolicyIDs: []string{"PESCPOL1"},
			CurrentOnCalls: []incidentv1.OnCallEntry{
				{
					UserID:             irPtrStr("PUSER1"),
					DisplayName:        irPtrStr("Alex Rivera"),
					EscalationLevel:    irPtrInt(1),
					EscalationPolicyID: irPtrStr("PESCPOL1"),
					Start:              irPtrStr("2026-12-30T00:00:00Z"),
					End:                irPtrStr("2026-12-31T00:00:00Z"),
				},
			},
			SanitizedHTMLURL:    irPtrStr("https://acme.pagerduty.com/schedules#PSCHED1"),
			ObservedAt:          irPtrStr("2026-12-30T12:15:00Z"),
			CollectorInstanceID: irPtrStr("collector-pd-1"),
		}
		payload, err := EncodeIncidentRoutingObservedSchedule(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedSchedule() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedSchedule(Envelope{
			FactKind:      FactKindIncidentRoutingObservedSchedule,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedSchedule() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeIncidentRoutingObservedSchedule() =\n%#v\nwant\n%#v", got, want)
		}
	})

	t.Run("observed_service_dependency", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedServiceDependency{
			Provider:              "pagerduty",
			DependencyID:          "PDEP1",
			DependencyType:        irPtrStr("business_service_dependency"),
			DependentServiceID:    "PBIZ1",
			DependentServiceType:  irPtrStr("business_service"),
			DependentServiceName:  irPtrStr("Checkout Experience"),
			SupportingServiceID:   "PSERVICE1",
			SupportingServiceType: irPtrStr("service"),
			SupportingServiceName: irPtrStr("Checkout API"),
			ObservedAt:            irPtrStr("2026-12-30T12:15:00Z"),
			CollectorInstanceID:   irPtrStr("collector-pd-1"),
		}
		payload, err := EncodeIncidentRoutingObservedServiceDependency(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedServiceDependency() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedServiceDependency(Envelope{
			FactKind:      FactKindIncidentRoutingObservedServiceDependency,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedServiceDependency() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeIncidentRoutingObservedServiceDependency() =\n%#v\nwant\n%#v", got, want)
		}
	})
}

func TestIncidentRoutingVendorNeutral_ValidationRejectsInvalidPayloads(t *testing.T) {
	t.Parallel()

	strictKinds := []string{
		FactKindIncidentRoutingObservedEscalationPolicy,
		FactKindIncidentRoutingObservedSchedule,
		FactKindIncidentRoutingObservedServiceDependency,
	}
	for _, kind := range strictKinds {
		t.Run("blank_required/"+kind, func(t *testing.T) {
			t.Parallel()
			for _, field := range requiredFieldsForKind(t, kind) {
				for _, val := range []any{nil, "", "   "} {
					payload := fullPayloadForKind(t, kind)
					payload[field] = val
					err := decodeByKind(t, kind, payload)
					assertInputInvalidDecodeErr(t, err, kind)
				}
			}
		})
	}

	cases := []struct {
		name    string
		kind    string
		payload map[string]any
	}{
		{
			name: "escalation_policy_negative_num_loops",
			kind: FactKindIncidentRoutingObservedEscalationPolicy,
			payload: map[string]any{
				"provider":  "pagerduty",
				"policy_id": "POL1",
				"num_loops": -1,
			},
		},
		{
			name: "escalation_policy_negative_rule_delay",
			kind: FactKindIncidentRoutingObservedEscalationPolicy,
			payload: map[string]any{
				"provider":  "pagerduty",
				"policy_id": "POL1",
				"rules":     []any{map[string]any{"escalation_delay_in_minutes": -5}},
			},
		},
		{
			name: "escalation_policy_invalid_observed_at",
			kind: FactKindIncidentRoutingObservedEscalationPolicy,
			payload: map[string]any{
				"provider":    "pagerduty",
				"policy_id":   "POL1",
				"observed_at": "not-rfc3339",
			},
		},
		{
			name: "schedule_zero_escalation_level",
			kind: FactKindIncidentRoutingObservedSchedule,
			payload: map[string]any{
				"provider":         "pagerduty",
				"schedule_id":      "SCHED1",
				"current_on_calls": []any{map[string]any{"escalation_level": 0}},
			},
		},
		{
			name: "schedule_invalid_on_call_start",
			kind: FactKindIncidentRoutingObservedSchedule,
			payload: map[string]any{
				"provider":         "pagerduty",
				"schedule_id":      "SCHED1",
				"current_on_calls": []any{map[string]any{"start": "invalid"}},
			},
		},
		{
			name: "schedule_invalid_on_call_end",
			kind: FactKindIncidentRoutingObservedSchedule,
			payload: map[string]any{
				"provider":         "pagerduty",
				"schedule_id":      "SCHED1",
				"current_on_calls": []any{map[string]any{"end": "invalid"}},
			},
		},
		{
			name: "service_dependency_invalid_observed_at",
			kind: FactKindIncidentRoutingObservedServiceDependency,
			payload: map[string]any{
				"provider":              "pagerduty",
				"dependency_id":         "DEP1",
				"dependent_service_id":  "SVC1",
				"supporting_service_id": "SVC2",
				"observed_at":           "invalid",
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

	for _, kind := range []string{
		FactKindIncidentRoutingObservedService,
		FactKindIncidentRoutingObservedIntegration,
		FactKindIncidentRoutingObservedEscalationPolicy,
		FactKindIncidentRoutingObservedSchedule,
		FactKindIncidentRoutingObservedServiceDependency,
	} {
		t.Run("unsupported_major/"+kind, func(t *testing.T) {
			t.Parallel()
			err := decodeEnvelopeByKind(t, Envelope{
				FactKind:      kind,
				SchemaVersion: "2.0.0",
				Payload:       fullPayloadForKind(t, kind),
			})
			if !errors.Is(err, ErrUnsupportedSchemaMajor) {
				t.Fatalf("decode %s v2.0.0 error = %v, want ErrUnsupportedSchemaMajor", kind, err)
			}
		})
	}
}
