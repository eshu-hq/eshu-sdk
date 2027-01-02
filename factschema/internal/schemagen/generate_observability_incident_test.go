// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schemagen

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestObservabilityAndIncidentNewSchemaGeneratorsAreOpenAndDeterministic(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		wantID   string
		generate func() ([]byte, error)
	}{
		{"observability.contact_point", ObservabilityContactPointSchemaID, ObservabilityContactPointSchema},
		{"observability.active_alert", ObservabilityActiveAlertSchemaID, ObservabilityActiveAlertSchema},
		{"observability.service_graph_edge", ObservabilityServiceGraphEdgeSchemaID, ObservabilityServiceGraphEdgeSchema},
		{"incident_routing.observed_pagerduty_escalation_policy", IncidentRoutingObservedPagerDutyEscalationPolicySchemaID, IncidentRoutingObservedPagerDutyEscalationPolicySchema},
		{"incident_routing.observed_pagerduty_schedule", IncidentRoutingObservedPagerDutyScheduleSchemaID, IncidentRoutingObservedPagerDutyScheduleSchema},
		{"incident_routing.observed_pagerduty_service_dependency", IncidentRoutingObservedPagerDutyServiceDependencySchemaID, IncidentRoutingObservedPagerDutyServiceDependencySchema},
		{"incident.alert", IncidentAlertSchemaID, IncidentAlertSchema},
		{"incident_routing.observed_service", IncidentRoutingObservedServiceSchemaID, IncidentRoutingObservedServiceSchema},
		{"incident_routing.observed_integration", IncidentRoutingObservedIntegrationSchemaID, IncidentRoutingObservedIntegrationSchema},
		{"incident_routing.observed_escalation_policy", IncidentRoutingObservedEscalationPolicySchemaID, IncidentRoutingObservedEscalationPolicySchema},
		{"incident_routing.observed_schedule", IncidentRoutingObservedScheduleSchemaID, IncidentRoutingObservedScheduleSchema},
		{"incident_routing.observed_service_dependency", IncidentRoutingObservedServiceDependencySchemaID, IncidentRoutingObservedServiceDependencySchema},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			first, err := tc.generate()
			if err != nil {
				t.Fatalf("%s schema generate error = %v", tc.name, err)
			}
			second, err := tc.generate()
			if err != nil {
				t.Fatalf("%s second generate error = %v", tc.name, err)
			}
			if !bytes.Equal(first, second) {
				t.Fatalf("%s schema generator output is not deterministic", tc.name)
			}

			var doc map[string]any
			if err := json.Unmarshal(first, &doc); err != nil {
				t.Fatalf("%s invalid JSON: %v", tc.name, err)
			}
			if gotID, _ := doc["$id"].(string); gotID != tc.wantID {
				t.Fatalf("$id = %q, want %q", gotID, tc.wantID)
			}
			if addProps, ok := doc["additionalProperties"].(bool); !ok || !addProps {
				t.Fatalf("additionalProperties = %v, want true", doc["additionalProperties"])
			}
		})
	}
}
