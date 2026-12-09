// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"reflect"
	"testing"

	incidentv1 "github.com/eshu-hq/eshu-sdk/factschema/incident/v1"
)

func TestIncidentExpandedStructsRoundTrip(t *testing.T) {
	t.Parallel()

	t.Run("observed_pagerduty_service", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedPagerDutyService{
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
			Status:                    ptrStr("active"),
			NameFingerprint:           ptrStr("sha256:1111"),
			Name:                      ptrStr("Checkout API"),
			Description:               ptrStr("Handles checkout transactions"),
			EscalationPolicyID:        ptrStr("PESCPOL1"),
			EscalationPolicyName:      ptrStr("Payments Primary"),
			TeamIDs:                   []string{"PTEAM1", "PTEAM2"},
			TeamNames:                 []string{"Payments", "SRE"},
			SanitizedHTMLURL:          ptrStr("https://acme.pagerduty.com/service-directory/PSERVICE1"),
			ServiceType:               ptrStr("business_service"),
			PointOfContact:            ptrStr("Payments Engineering"),
			UpdatedAt:                 ptrStr("2026-12-09T12:00:00Z"),
			EscalationPolicyReference: ptrStr("PESCPOL1"),
		}
		payload, err := EncodeIncidentRoutingObservedPagerDutyService(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedPagerDutyService() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedPagerDutyService(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyService,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedPagerDutyService() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("observed_pagerduty_integration", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedPagerDutyIntegration{
			Provider:           "pagerduty",
			SourceClass:        "observed",
			SourceKind:         "pagerduty_api",
			Outcome:            "observed",
			ResourceClass:      "service_integration",
			ProviderObjectID:   "PINT1",
			ScopeID:            "scope-1",
			DeclaredMatchState: "matched",
			RedactionState:     "redacted",
			IntegrationID:      "PINT1",
			ServiceReference:   ptrStr("PSERVICE1"),
			IntegrationType:    ptrStr("events_api_v2_inbound_integration"),
			VendorReference:    ptrStr("PVEND1"),
			RoutingKeyRedacted: ptrBool(true),
			NameFingerprint:    ptrStr("sha256:2222"),
			Name:               ptrStr("Grafana Alerting"),
			VendorID:           ptrStr("PVEND1"),
			VendorName:         ptrStr("Grafana"),
			ServiceName:        ptrStr("Checkout API"),
			SanitizedSummary:   ptrStr("Grafana Alerting inbound integration"),
		}
		payload, err := EncodeIncidentRoutingObservedPagerDutyIntegration(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedPagerDutyIntegration() error = %v", err)
		}
		got, err := DecodeIncidentRoutingObservedPagerDutyIntegration(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyIntegration,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRoutingObservedPagerDutyIntegration() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})

	t.Run("incident_record", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.IncidentRecord{
			Provider:             "pagerduty",
			ProviderIncidentID:   "PINC123",
			Title:                ptrStr("Checkout 5xx spike"),
			Status:               ptrStr("triggered"),
			ServiceID:            ptrStr("PSERVICE1"),
			ServiceName:          ptrStr("Checkout API"),
			EscalationPolicyID:   ptrStr("PESCPOL1"),
			EscalationPolicyName: ptrStr("Payments Primary"),
			TeamIDs:              []string{"PTEAM1"},
			TeamNames:            []string{"Payments"},
			AlertCount:           ptrInt(3),
			TriggeredByRule:      ptrStr("CheckoutHighErrorRate"),
			SanitizedHTMLURL:     ptrStr("https://acme.pagerduty.com/incidents/PINC123"),
		}
		payload, err := EncodeIncidentRecord(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRecord() error = %v", err)
		}
		got, err := DecodeIncidentRecord(Envelope{
			FactKind:      FactKindIncidentRecord,
			SchemaVersion: "1.0.0",
			Payload:       jsonRoundTripPayloadMap(t, payload),
		})
		if err != nil {
			t.Fatalf("DecodeIncidentRecord() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("round-trip mismatch:\n got = %#v\nwant = %#v", got, want)
		}
	})
}

func TestIncidentNewKindsRoundTripAndRequired(t *testing.T) {
	t.Parallel()

	t.Run("observed_pagerduty_escalation_policy", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedPagerDutyEscalationPolicy{
			Provider:     "pagerduty",
			PolicyID:     "PESCPOL1",
			Name:         ptrStr("Payments Primary"),
			Description:  ptrStr("Primary on-call escalation for payments"),
			NumLoops:     ptrInt(2),
			TeamIDs:      []string{"PTEAM1"},
			TeamNames:    []string{"Payments"},
			ServiceIDs:   []string{"PSERVICE1"},
			ServiceNames: []string{"Checkout API"},
			Rules: []incidentv1.EscalationRule{
				{
					RuleID:                   ptrStr("PRULE1"),
					EscalationDelayInMinutes: ptrInt(15),
					Targets: []incidentv1.EscalationTarget{
						{
							TargetID:   ptrStr("PSCHED1"),
							TargetType: ptrStr("schedule_reference"),
							TargetName: ptrStr("Payments Primary Schedule"),
						},
						{
							TargetID:   ptrStr("PUSER1"),
							TargetType: ptrStr("user_reference"),
							TargetName: ptrStr("Ada Lovelace"),
						},
					},
				},
			},
			SanitizedHTMLURL: ptrStr("https://acme.pagerduty.com/escalation_policies#PESCPOL1"),
			ObservedAt:       ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeIncidentRoutingObservedPagerDutyEscalationPolicy(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedPagerDutyEscalationPolicy() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeIncidentRoutingObservedPagerDutyEscalationPolicy(Envelope{
				FactKind:      FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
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

		delete(payload, "policy_id")
		_, err = DecodeIncidentRoutingObservedPagerDutyEscalationPolicy(Envelope{
			FactKind:      FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		var decodeErr *DecodeError
		if !errors.As(err, &decodeErr) || decodeErr.Field != "policy_id" || decodeErr.Classification != ClassificationInputInvalid {
			t.Fatalf("missing policy_id error = %v, want *DecodeError(field=policy_id, input_invalid)", err)
		}
	})

	t.Run("observed_pagerduty_schedule", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedPagerDutySchedule{
			Provider:            "pagerduty",
			ScheduleID:          "PSCHED1",
			Name:                ptrStr("Payments Primary Schedule"),
			Description:         ptrStr("24x7 weekly rotation"),
			TimeZone:            ptrStr("America/New_York"),
			TeamIDs:             []string{"PTEAM1"},
			TeamNames:           []string{"Payments"},
			EscalationPolicyIDs: []string{"PESCPOL1"},
			CurrentOnCalls: []incidentv1.OnCallEntry{
				{
					UserID:             ptrStr("PUSER1"),
					DisplayName:        ptrStr("Ada Lovelace"),
					EscalationLevel:    ptrInt(1),
					EscalationPolicyID: ptrStr("PESCPOL1"),
					Start:              ptrStr("2026-12-09T00:00:00Z"),
					End:                ptrStr("2026-12-16T00:00:00Z"),
				},
			},
			SanitizedHTMLURL: ptrStr("https://acme.pagerduty.com/schedules#PSCHED1"),
			ObservedAt:       ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeIncidentRoutingObservedPagerDutySchedule(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedPagerDutySchedule() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeIncidentRoutingObservedPagerDutySchedule(Envelope{
				FactKind:      FactKindIncidentRoutingObservedPagerDutySchedule,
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

	t.Run("observed_pagerduty_service_dependency", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.ObservedPagerDutyServiceDependency{
			Provider:              "pagerduty",
			DependencyID:          "PDEP1",
			DependencyType:        ptrStr("technical_service_dependency"),
			DependentServiceID:    "PBIZ1",
			DependentServiceType:  ptrStr("business_service"),
			DependentServiceName:  ptrStr("Checkout Experience"),
			SupportingServiceID:   "PSERVICE1",
			SupportingServiceType: ptrStr("service"),
			SupportingServiceName: ptrStr("Checkout API"),
			ObservedAt:            ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeIncidentRoutingObservedPagerDutyServiceDependency(want)
		if err != nil {
			t.Fatalf("EncodeIncidentRoutingObservedPagerDutyServiceDependency() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeIncidentRoutingObservedPagerDutyServiceDependency(Envelope{
				FactKind:      FactKindIncidentRoutingObservedPagerDutyServiceDependency,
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

	t.Run("incident_alert", func(t *testing.T) {
		t.Parallel()
		want := incidentv1.IncidentAlert{
			Provider:           "pagerduty",
			AlertID:            "PALERT1",
			IncidentID:         "PINC123",
			ServiceID:          ptrStr("PSERVICE1"),
			ServiceName:        ptrStr("Checkout API"),
			Status:             ptrStr("triggered"),
			Severity:           ptrStr("critical"),
			Summary:            ptrStr("CheckoutHighErrorRate firing on prod-payments"),
			AlertKey:           ptrStr("alert-key-sanitized-01"),
			Source:             ptrStr("grafana"),
			IntegrationName:    ptrStr("Grafana Alerting"),
			RuleName:           ptrStr("CheckoutHighErrorRate"),
			SanitizedSourceURL: ptrStr("https://grafana.internal/alerting/grafana/rule-high-error-rate/view"),
			CreatedAt:          ptrStr("2026-12-09T11:58:00Z"),
			ObservedAt:         ptrStr("2026-12-09T12:15:00Z"),
		}
		payload, err := EncodeIncidentAlert(want)
		if err != nil {
			t.Fatalf("EncodeIncidentAlert() error = %v", err)
		}
		for _, mode := range []struct {
			name string
			m    map[string]any
		}{
			{"direct", payload},
			{"jsonb", jsonRoundTripPayloadMap(t, payload)},
		} {
			got, err := DecodeIncidentAlert(Envelope{
				FactKind:      FactKindIncidentAlert,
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
}

func TestIncidentLegacyFingerprintPayloadsRemainCompatible(t *testing.T) {
	t.Parallel()

	legacySvc, err := DecodeIncidentRoutingObservedPagerDutyService(Envelope{
		FactKind:      FactKindIncidentRoutingObservedPagerDutyService,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"provider":             "pagerduty",
			"source_class":         "observed",
			"source_kind":          "pagerduty_api",
			"outcome":              "observed",
			"resource_class":       "service",
			"provider_object_id":   "PSERVICE1",
			"scope_id":             "scope-1",
			"declared_match_state": "not_compared",
			"redaction_state":      "redacted",
			"service_id":           "PSERVICE1",
			"name_fingerprint":     "sha256:legacy-svc",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedPagerDutyService decode error = %v", err)
	}
	if legacySvc.Name != nil || legacySvc.Description != nil || len(legacySvc.TeamNames) != 0 {
		t.Fatalf("legacy ObservedPagerDutyService should leave new fields unset, got %#v", legacySvc)
	}

	legacyInt, err := DecodeIncidentRoutingObservedPagerDutyIntegration(Envelope{
		FactKind:      FactKindIncidentRoutingObservedPagerDutyIntegration,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"provider":             "pagerduty",
			"source_class":         "observed",
			"source_kind":          "pagerduty_api",
			"outcome":              "observed",
			"resource_class":       "service_integration",
			"provider_object_id":   "PINT1",
			"scope_id":             "scope-1",
			"declared_match_state": "not_compared",
			"redaction_state":      "redacted",
			"integration_id":       "PINT1",
			"routing_key_redacted": true,
			"name_fingerprint":     "sha256:legacy-int",
		},
	})
	if err != nil {
		t.Fatalf("legacy ObservedPagerDutyIntegration decode error = %v", err)
	}
	if legacyInt.Name != nil || legacyInt.VendorName != nil || legacyInt.SanitizedSummary != nil {
		t.Fatalf("legacy ObservedPagerDutyIntegration should leave new fields unset, got %#v", legacyInt)
	}

	legacyRec, err := DecodeIncidentRecord(Envelope{
		FactKind:      FactKindIncidentRecord,
		SchemaVersion: "1.0.0",
		Payload: map[string]any{
			"provider":             "pagerduty",
			"provider_incident_id": "PINC1",
		},
	})
	if err != nil {
		t.Fatalf("legacy IncidentRecord decode error = %v", err)
	}
	if legacyRec.ServiceName != nil || legacyRec.AlertCount != nil || legacyRec.TriggeredByRule != nil {
		t.Fatalf("legacy IncidentRecord should leave new fields unset, got %#v", legacyRec)
	}
}

func TestIncidentTypedDecodeDropsForbiddenKeys(t *testing.T) {
	t.Parallel()

	raw := map[string]any{
		"provider":             "pagerduty",
		"source_class":         "observed",
		"source_kind":          "pagerduty_api",
		"outcome":              "observed",
		"resource_class":       "service_integration",
		"provider_object_id":   "PINT1",
		"scope_id":             "scope-1",
		"declared_match_state": "not_compared",
		"redaction_state":      "redacted",
		"integration_id":       "PINT1",
		"integration_key":      "secret-integration-key",
		"routing_key":          "secret-routing-key",
		"phone":                "+1-555-0100",
		"email":                "oncall@example.com",
		"webhook_secret":       "whsec_abc",
		"token":                "pd-token-xyz",
	}
	decoded, err := DecodeIncidentRoutingObservedPagerDutyIntegration(Envelope{
		FactKind:      FactKindIncidentRoutingObservedPagerDutyIntegration,
		SchemaVersion: "1.0.0",
		Payload:       raw,
	})
	if err != nil {
		t.Fatalf("decode error = %v", err)
	}
	reencoded, err := EncodeIncidentRoutingObservedPagerDutyIntegration(decoded)
	if err != nil {
		t.Fatalf("re-encode error = %v", err)
	}
	for _, forbidden := range []string{"integration_key", "routing_key", "phone", "email", "webhook_secret", "token"} {
		if _, present := reencoded[forbidden]; present {
			t.Fatalf("re-encoded ObservedPagerDutyIntegration retained forbidden key %q", forbidden)
		}
	}
}
