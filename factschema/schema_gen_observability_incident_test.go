// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/factschema/fixturepack"
	incidentv1 "github.com/eshu-hq/eshu-sdk/factschema/incident/v1"
	"github.com/eshu-hq/eshu-sdk/factschema/internal/schemagen"
	observabilityv1 "github.com/eshu-hq/eshu-sdk/factschema/observability/v1"
)

var observabilityIncidentNewSchemaCases = []struct {
	kind         string
	file         string
	generate     func() ([]byte, error)
	wantRequired []string
}{
	{
		kind:         FactKindObservabilityContactPoint,
		file:         "observability.contact_point.v1.schema.json",
		generate:     schemagen.ObservabilityContactPointSchema,
		wantRequired: []string{"contact_point_uid", "source_instance_id"},
	},
	{
		kind:         FactKindObservabilityActiveAlert,
		file:         "observability.active_alert.v1.schema.json",
		generate:     schemagen.ObservabilityActiveAlertSchema,
		wantRequired: []string{"alert_uid", "source_instance_id"},
	},
	{
		kind:         FactKindObservabilityServiceGraphEdge,
		file:         "observability.service_graph_edge.v1.schema.json",
		generate:     schemagen.ObservabilityServiceGraphEdgeSchema,
		wantRequired: []string{"client_service", "server_service", "source_instance_id"},
	},
	{
		kind:         FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
		file:         "incident_routing.observed_pagerduty_escalation_policy.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedPagerDutyEscalationPolicySchema,
		wantRequired: []string{"policy_id", "provider"},
	},
	{
		kind:         FactKindIncidentRoutingObservedPagerDutySchedule,
		file:         "incident_routing.observed_pagerduty_schedule.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedPagerDutyScheduleSchema,
		wantRequired: []string{"provider", "schedule_id"},
	},
	{
		kind:         FactKindIncidentRoutingObservedPagerDutyServiceDependency,
		file:         "incident_routing.observed_pagerduty_service_dependency.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedPagerDutyServiceDependencySchema,
		wantRequired: []string{"dependency_id", "dependent_service_id", "provider", "supporting_service_id"},
	},
	{
		kind:         FactKindIncidentAlert,
		file:         "incident.alert.v1.schema.json",
		generate:     schemagen.IncidentAlertSchema,
		wantRequired: []string{"alert_id", "incident_id", "provider"},
	},
	{
		kind:         FactKindIncidentRoutingObservedService,
		file:         "incident_routing.observed_service.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedServiceSchema,
		wantRequired: []string{"declared_match_state", "outcome", "provider", "provider_object_id", "redaction_state", "resource_class", "scope_id", "service_id", "source_class", "source_kind"},
	},
	{
		kind:         FactKindIncidentRoutingObservedIntegration,
		file:         "incident_routing.observed_integration.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedIntegrationSchema,
		wantRequired: []string{"declared_match_state", "integration_id", "outcome", "provider", "provider_object_id", "redaction_state", "resource_class", "scope_id", "source_class", "source_kind"},
	},
	{
		kind:         FactKindIncidentRoutingObservedEscalationPolicy,
		file:         "incident_routing.observed_escalation_policy.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedEscalationPolicySchema,
		wantRequired: []string{"policy_id", "provider"},
	},
	{
		kind:         FactKindIncidentRoutingObservedSchedule,
		file:         "incident_routing.observed_schedule.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedScheduleSchema,
		wantRequired: []string{"provider", "schedule_id"},
	},
	{
		kind:         FactKindIncidentRoutingObservedServiceDependency,
		file:         "incident_routing.observed_service_dependency.v1.schema.json",
		generate:     schemagen.IncidentRoutingObservedServiceDependencySchema,
		wantRequired: []string{"dependency_id", "dependent_service_id", "provider", "supporting_service_id"},
	},
}

func readSchemaJSONDoc(t *testing.T, file string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("schema", file))
	if err != nil {
		t.Fatalf("os.ReadFile(schema/%s) error = %v", file, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json.Unmarshal(schema/%s) error = %v", file, err)
	}
	return doc
}

func TestObservabilityIncidentNewSchemasHaveNoDrift(t *testing.T) {
	t.Parallel()
	for _, tc := range observabilityIncidentNewSchemaCases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			got, err := tc.generate()
			if err != nil {
				t.Fatalf("generate %s error = %v", tc.file, err)
			}
			want, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v", tc.file, err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("generated %s drifted from committed artifact; run `go generate ./...` in factschema", tc.file)
			}
		})
	}
}

func TestObservabilityIncidentNewSchemasMatchCollectorPayloadShape(t *testing.T) {
	t.Parallel()
	for _, tc := range observabilityIncidentNewSchemaCases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			schema := readSchemaJSONDoc(t, tc.file)
			if open, _ := schema["additionalProperties"].(bool); !open {
				t.Fatalf("schema/%s top-level additionalProperties = %v, want true", tc.file, schema["additionalProperties"])
			}

			required := map[string]struct{}{}
			var requiredNames []string
			if rawRequired, ok := schema["required"].([]any); ok {
				for _, r := range rawRequired {
					if name, isString := r.(string); isString {
						required[name] = struct{}{}
						requiredNames = append(requiredNames, name)
					}
				}
			}
			sort.Strings(requiredNames)
			if !reflect.DeepEqual(requiredNames, tc.wantRequired) {
				t.Fatalf("schema/%s required = %v, want %v", tc.file, requiredNames, tc.wantRequired)
			}

			props, ok := schema["properties"].(map[string]any)
			if !ok {
				t.Fatalf("schema/%s has no properties object", tc.file)
			}
			for name, rawProp := range props {
				if _, isRequired := required[name]; isRequired {
					continue
				}
				prop, ok := rawProp.(map[string]any)
				if !ok {
					continue
				}
				if !typeAcceptsNull(prop["type"]) {
					t.Fatalf("schema/%s optional property %q type = %v, want it to accept null", tc.file, name, prop["type"])
				}
			}
		})
	}
}

func TestObservabilityIncidentNewSchemaBytesMatchFixturePackAndCanonical(t *testing.T) {
	t.Parallel()
	for _, tc := range observabilityIncidentNewSchemaCases {
		t.Run(tc.kind, func(t *testing.T) {
			t.Parallel()
			got, ok := SchemaBytes(tc.kind)
			if !ok {
				t.Fatalf("SchemaBytes(%q) ok = false, want true", tc.kind)
			}
			packed, ok := fixturepack.SchemaFor(tc.kind)
			if !ok {
				t.Fatalf("fixturepack.SchemaFor(%q) ok = false, want true", tc.kind)
			}
			if !bytes.Equal(got, packed) {
				t.Fatalf("SchemaBytes(%q) differs from fixturepack.SchemaFor(%q)", tc.kind, tc.kind)
			}
			canonical, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v", tc.file, err)
			}
			if !bytes.Equal(got, canonical) {
				t.Fatalf("SchemaBytes(%q) differs from canonical schema/%s", tc.kind, tc.file)
			}
		})
	}
}

func isForbiddenObservabilityIncidentKey(name string) bool {
	lower := strings.ToLower(name)
	// Existing boolean redaction marker on ObservedPagerDutyIntegration is not a
	// credential value; every other routing_key or integration_key name is banned.
	if lower == "routing_key_redacted" {
		return false
	}
	forbiddenExact := map[string]struct{}{
		"integration_key":     {},
		"routing_key":         {},
		"log_body":            {},
		"raw_log":             {},
		"raw_span":            {},
		"raw_body":            {},
		"raw_payload":         {},
		"phone":               {},
		"sms":                 {},
		"email":               {},
		"password":            {},
		"token":               {},
		"webhook_secret":      {},
		"basic_auth_password": {},
		"headers":             {},
	}
	if _, bad := forbiddenExact[lower]; bad {
		return true
	}
	forbiddenSubstrings := []string{
		"integration_key",
		"routing_key",
		"log_body",
		"raw_log",
		"raw_span",
		"raw_body",
		"raw_payload",
		"phone",
		"sms",
		"email",
		"password",
		"token",
		"secret",
		"credential",
		"api_key",
		"private_key",
		"authorization",
		"auth_header",
	}
	for _, bad := range forbiddenSubstrings {
		if strings.Contains(lower, bad) {
			return true
		}
	}
	return false
}

func forbiddenSchemaProperties(node map[string]any, path string) []string {
	var found []string
	if props, ok := node["properties"].(map[string]any); ok {
		for name, rawProp := range props {
			if isForbiddenObservabilityIncidentKey(name) {
				found = append(found, path+name)
			}
			if propMap, ok := rawProp.(map[string]any); ok {
				found = append(found, forbiddenSchemaProperties(propMap, path+name+".")...)
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		found = append(found, forbiddenSchemaProperties(items, path+"[].")...)
	}
	sort.Strings(found)
	return found
}

func forbiddenStructFields(typ reflect.Type, path string) []string {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return nil
	}
	var found []string
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue
		}
		jsonName, _, skip := parseJSONTag(field.Tag.Get("json"), field.Name)
		if skip {
			continue
		}
		if isForbiddenObservabilityIncidentKey(jsonName) || isForbiddenObservabilityIncidentKey(field.Name) {
			found = append(found, path+jsonName)
		}
		found = append(found, forbiddenStructFields(field.Type, path+jsonName+".")...)
	}
	sort.Strings(found)
	return found
}

func TestObservabilityAndIncidentSchemasCarryNoForbiddenFields(t *testing.T) {
	t.Parallel()

	t.Run("seeded_red", func(t *testing.T) {
		t.Parallel()
		seeded := map[string]any{
			"properties": map[string]any{
				"integration_key":     map[string]any{"type": "string"},
				"routing_key":         map[string]any{"type": "string"},
				"log_body":            map[string]any{"type": "string"},
				"raw_log":             map[string]any{"type": "string"},
				"phone":               map[string]any{"type": "string"},
				"email":               map[string]any{"type": "string"},
				"password":            map[string]any{"type": "string"},
				"token":               map[string]any{"type": "string"},
				"webhook_secret":      map[string]any{"type": "string"},
				"basic_auth_password": map[string]any{"type": "string"},
				"nested": map[string]any{
					"items": map[string]any{
						"properties": map[string]any{
							"user_email": map[string]any{"type": "string"},
							"user_sms":   map[string]any{"type": "string"},
						},
					},
				},
			},
		}
		got := forbiddenSchemaProperties(seeded, "")
		want := []string{
			"basic_auth_password",
			"email",
			"integration_key",
			"log_body",
			"nested.[].user_email",
			"nested.[].user_sms",
			"password",
			"phone",
			"raw_log",
			"routing_key",
			"token",
			"webhook_secret",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("seeded forbidden properties = %v, want %v", got, want)
		}
	})

	schemaFiles := []string{
		"observability.observed_dashboard.v1.schema.json",
		"observability.observed_rule.v1.schema.json",
		"observability.observed_target.v1.schema.json",
		"observability.observed_log_signal.v1.schema.json",
		"observability.observed_trace_signal.v1.schema.json",
		"observability.source_instance.v1.schema.json",
		"observability.contact_point.v1.schema.json",
		"observability.active_alert.v1.schema.json",
		"observability.service_graph_edge.v1.schema.json",
		"incident.record.v1.schema.json",
		"incident.alert.v1.schema.json",
		"incident_routing.observed_pagerduty_service.v1.schema.json",
		"incident_routing.observed_pagerduty_integration.v1.schema.json",
		"incident_routing.observed_pagerduty_escalation_policy.v1.schema.json",
		"incident_routing.observed_pagerduty_schedule.v1.schema.json",
		"incident_routing.observed_pagerduty_service_dependency.v1.schema.json",
		"incident_routing.observed_service.v1.schema.json",
		"incident_routing.observed_integration.v1.schema.json",
		"incident_routing.observed_escalation_policy.v1.schema.json",
		"incident_routing.observed_schedule.v1.schema.json",
		"incident_routing.observed_service_dependency.v1.schema.json",
	}
	for _, file := range schemaFiles {
		t.Run("schema/"+file, func(t *testing.T) {
			t.Parallel()
			if found := forbiddenSchemaProperties(readSchemaJSONDoc(t, file), ""); len(found) > 0 {
				t.Fatalf("schema/%s declares forbidden fields %v", file, found)
			}
		})
	}

	structTypes := []reflect.Type{
		reflect.TypeOf(observabilityv1.ObservedDashboard{}),
		reflect.TypeOf(observabilityv1.ObservedRule{}),
		reflect.TypeOf(observabilityv1.ObservedTarget{}),
		reflect.TypeOf(observabilityv1.ObservedLogSignal{}),
		reflect.TypeOf(observabilityv1.ObservedTraceSignal{}),
		reflect.TypeOf(observabilityv1.SourceInstance{}),
		reflect.TypeOf(observabilityv1.ContactPoint{}),
		reflect.TypeOf(observabilityv1.ActiveAlert{}),
		reflect.TypeOf(observabilityv1.ServiceGraphEdge{}),
		reflect.TypeOf(incidentv1.IncidentRecord{}),
		reflect.TypeOf(incidentv1.IncidentAlert{}),
		reflect.TypeOf(incidentv1.ObservedPagerDutyService{}),
		reflect.TypeOf(incidentv1.ObservedPagerDutyIntegration{}),
		reflect.TypeOf(incidentv1.ObservedPagerDutyEscalationPolicy{}),
		reflect.TypeOf(incidentv1.ObservedPagerDutySchedule{}),
		reflect.TypeOf(incidentv1.ObservedPagerDutyServiceDependency{}),
		reflect.TypeOf(incidentv1.ObservedService{}),
		reflect.TypeOf(incidentv1.ObservedIntegration{}),
		reflect.TypeOf(incidentv1.ObservedEscalationPolicy{}),
		reflect.TypeOf(incidentv1.ObservedSchedule{}),
		reflect.TypeOf(incidentv1.ObservedServiceDependency{}),
	}
	for _, typ := range structTypes {
		t.Run("struct/"+typ.Name(), func(t *testing.T) {
			t.Parallel()
			if found := forbiddenStructFields(typ, ""); len(found) > 0 {
				t.Fatalf("struct %s declares forbidden fields %v", typ.Name(), found)
			}
		})
	}
}
