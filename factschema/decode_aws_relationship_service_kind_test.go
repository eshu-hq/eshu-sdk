// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	awsv1 "github.com/eshu-hq/eshu-sdk/factschema/aws/v1"
)

func awsRelationshipServiceKindPayload() map[string]any {
	return map[string]any{
		"account_id":         "111111111111",
		"region":             "us-east-1",
		"service_kind":       "cloudwatch",
		"relationship_type":  "cloudwatch_alarm_observes_metric",
		"source_resource_id": "arn:aws:cloudwatch:us-east-1:111111111111:alarm:cpu",
		"target_resource_id": "i-0123456789abcdef0",
		"attributes": map[string]any{
			"dimensions": []any{
				map[string]any{"name": "InstanceId", "value": "i-0123456789abcdef0"},
			},
		},
	}
}

func decodeAWSRelationshipForServiceKindTest(payload map[string]any) (awsv1.Relationship, error) {
	return DecodeAWSRelationship(Envelope{
		FactKind: FactKindAWSRelationship, SchemaVersion: "1.0.0", Payload: payload,
	})
}

func viaJSONForServiceKindTest(t *testing.T, payload map[string]any) awsv1.Relationship {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("json.Marshal(payload) error = %v", err)
	}
	var viaJSON awsv1.Relationship
	if err := json.Unmarshal(raw, &viaJSON); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	return viaJSON
}

func requireServiceKind(t *testing.T, got *string, want string) {
	t.Helper()
	if got == nil {
		t.Fatalf("ServiceKind = nil, want %q", want)
	}
	if *got != want {
		t.Fatalf("ServiceKind = %q, want %q", *got, want)
	}
}

// TestDecodeAWSRelationship_ServiceKindIsNamedOptionalField pins issue #125
// under the settled optional ruling: service_kind is a named, OPTIONAL
// *string field of aws_relationship (matching awsv1.Resource.ServiceKind),
// not an Attributes pass-through key and not a required v1 field. Adding it
// as required would violate Contract System v1 §5 for a v1 kind, so a payload
// without the key (or with an explicit null) still decodes, with ServiceKind
// nil. Core transient carry-forward keys aws_relationship rows on the
// top-level service_kind when present, so the schema declares the key it
// already relies on.
func TestDecodeAWSRelationship_ServiceKindIsNamedOptionalField(t *testing.T) {
	t.Parallel()

	t.Run("decodes_into_named_field_not_attributes", func(t *testing.T) {
		t.Parallel()
		decoded, err := decodeAWSRelationshipForServiceKindTest(awsRelationshipServiceKindPayload())
		if err != nil {
			t.Fatalf("DecodeAWSRelationship() error = %v, want nil", err)
		}
		requireServiceKind(t, decoded.ServiceKind, "cloudwatch")
		if _, leaked := decoded.Attributes["service_kind"]; leaked {
			t.Fatal("service_kind leaked into Attributes; it must be a named field")
		}

		viaJSON := viaJSONForServiceKindTest(t, awsRelationshipServiceKindPayload())
		if !reflect.DeepEqual(decoded, viaJSON) {
			t.Fatalf("decode seam / JSON parity: decoded = %+v, viaJSON = %+v", decoded, viaJSON)
		}
	})

	t.Run("missing_service_kind_decodes_with_nil", func(t *testing.T) {
		t.Parallel()
		payload := awsRelationshipServiceKindPayload()
		delete(payload, "service_kind")
		decoded, err := decodeAWSRelationshipForServiceKindTest(payload)
		if err != nil {
			t.Fatalf("DecodeAWSRelationship() error = %v, want nil for optional field", err)
		}
		if decoded.ServiceKind != nil {
			t.Fatalf("ServiceKind = %q, want nil when absent", *decoded.ServiceKind)
		}
		if _, leaked := decoded.Attributes["service_kind"]; leaked {
			t.Fatal("service_kind leaked into Attributes")
		}

		viaJSONPayload := awsRelationshipServiceKindPayload()
		delete(viaJSONPayload, "service_kind")
		viaJSON := viaJSONForServiceKindTest(t, viaJSONPayload)
		if !reflect.DeepEqual(decoded, viaJSON) {
			t.Fatalf("missing service_kind parity: decoded = %+v, viaJSON = %+v", decoded, viaJSON)
		}
	})

	t.Run("null_service_kind_decodes_with_nil", func(t *testing.T) {
		t.Parallel()
		payload := awsRelationshipServiceKindPayload()
		payload["service_kind"] = nil
		decoded, err := decodeAWSRelationshipForServiceKindTest(payload)
		if err != nil {
			t.Fatalf("DecodeAWSRelationship() error = %v, want nil for explicit null", err)
		}
		if decoded.ServiceKind != nil {
			t.Fatalf("ServiceKind = %q, want nil for explicit null", *decoded.ServiceKind)
		}
		if _, leaked := decoded.Attributes["service_kind"]; leaked {
			t.Fatal("service_kind leaked into Attributes")
		}
	})

	t.Run("present_but_empty_service_kind_decodes_as_observed_empty", func(t *testing.T) {
		t.Parallel()
		payload := awsRelationshipServiceKindPayload()
		payload["service_kind"] = ""
		decoded, err := decodeAWSRelationshipForServiceKindTest(payload)
		if err != nil {
			t.Fatalf("DecodeAWSRelationship() error = %v, want nil for present-but-empty", err)
		}
		// A non-nil pointer to "" is an observed empty value, distinct from
		// the nil an absent or null key produces.
		requireServiceKind(t, decoded.ServiceKind, "")
	})

	for _, tc := range []struct {
		name  string
		value any
	}{
		{name: "wrong_type_number_dead_letters", value: 42},
		{name: "wrong_type_bool_dead_letters", value: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			payload := awsRelationshipServiceKindPayload()
			payload["service_kind"] = tc.value
			_, err := decodeAWSRelationshipForServiceKindTest(payload)
			assertServiceKindInputInvalid(t, err)
		})
	}

	t.Run("schema_declares_service_kind_optional_nullable_string", func(t *testing.T) {
		t.Parallel()
		raw, err := os.ReadFile("schema/aws_relationship.v1.schema.json")
		if err != nil {
			t.Fatalf("read schema: %v", err)
		}
		var schema struct {
			Properties map[string]struct {
				Type json.RawMessage `json:"type"`
			} `json:"properties"`
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("unmarshal schema: %v", err)
		}
		prop, ok := schema.Properties["service_kind"]
		if !ok {
			t.Fatal("schema properties missing service_kind")
		}
		// An optional *string generates the same nullable-string shape as
		// aws_resource.service_kind: type ["string", "null"].
		var types []string
		if err := json.Unmarshal(prop.Type, &types); err != nil {
			t.Fatalf("service_kind type = %s, want [\"string\", \"null\"]", prop.Type)
		}
		if !reflect.DeepEqual(types, []string{"string", "null"}) {
			t.Fatalf("service_kind type = %v, want [string null]", types)
		}
		for _, required := range schema.Required {
			if required == "service_kind" {
				t.Fatalf("service_kind must NOT be required in v1; required = %v", schema.Required)
			}
		}
	})
}

func assertServiceKindInputInvalid(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("DecodeAWSRelationship() error = nil, want *DecodeError for service_kind")
	}
	var decodeErr *DecodeError
	if !errors.As(err, &decodeErr) {
		t.Fatalf("error = %T, want *DecodeError", err)
	}
	if decodeErr.Classification != ClassificationInputInvalid {
		t.Fatalf("classification = %q, want %q", decodeErr.Classification, ClassificationInputInvalid)
	}
}

func serviceKindTestRelationship() awsv1.Relationship {
	return awsv1.Relationship{
		AccountID:        "111111111111",
		Region:           "us-east-1",
		ServiceKind:      stringPtr("cloudwatch"),
		RelationshipType: "cloudwatch_alarm_observes_metric",
		SourceResourceID: "arn:aws:cloudwatch:us-east-1:111111111111:alarm:cpu",
		TargetResourceID: "i-0123456789abcdef0",
		Attributes: map[string]any{
			"attributes": map[string]any{"dimensions": []any{}},
		},
	}
}

// TestEncodeAWSRelationship_ServiceKindWireCompatibility proves the named
// field encodes to the same top-level wire key the legacy Attributes
// pass-through produced, and round-trips through both the decode seam and
// the struct's custom JSON methods with full DeepEqual parity. Named fields
// win over a stale Attributes["service_kind"] copy, and the key is emitted
// exactly once on both encode paths.
func TestEncodeAWSRelationship_ServiceKindWireCompatibility(t *testing.T) {
	t.Parallel()

	original := serviceKindTestRelationship()

	payload, err := EncodeAWSRelationship(original)
	if err != nil {
		t.Fatalf("EncodeAWSRelationship() error = %v, want nil", err)
	}
	// The legacy wire shape: the same keys the old Attributes flattening
	// emitted, with service_kind at the top level as a plain string.
	wantPayload := map[string]any{
		"account_id":         "111111111111",
		"region":             "us-east-1",
		"service_kind":       "cloudwatch",
		"relationship_type":  "cloudwatch_alarm_observes_metric",
		"source_resource_id": "arn:aws:cloudwatch:us-east-1:111111111111:alarm:cpu",
		"target_resource_id": "i-0123456789abcdef0",
		"attributes":         map[string]any{"dimensions": []any{}},
	}
	if !reflect.DeepEqual(payload, wantPayload) {
		t.Fatalf("EncodeAWSRelationship() = %#v, want legacy wire shape %#v", payload, wantPayload)
	}

	decoded, err := decodeAWSRelationshipForServiceKindTest(payload)
	if err != nil {
		t.Fatalf("DecodeAWSRelationship() error = %v, want nil", err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("round trip = %+v, want %+v", decoded, original)
	}

	// JSON path must agree with the decode seam (custom Marshal/Unmarshal),
	// emitting the key exactly once.
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if count := strings.Count(string(raw), `"service_kind"`); count != 1 {
		t.Fatalf("MarshalJSON emitted service_kind %d times, want 1; raw = %s", count, raw)
	}
	var viaJSONMap map[string]any
	if err := json.Unmarshal(raw, &viaJSONMap); err != nil {
		t.Fatalf("json.Unmarshal to map error = %v", err)
	}
	if viaJSONMap["service_kind"] != "cloudwatch" {
		t.Fatalf("MarshalJSON service_kind = %v, want cloudwatch; raw = %s", viaJSONMap["service_kind"], raw)
	}
	var viaJSON awsv1.Relationship
	if err := json.Unmarshal(raw, &viaJSON); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	requireServiceKind(t, viaJSON.ServiceKind, "cloudwatch")
	if _, leaked := viaJSON.Attributes["service_kind"]; leaked {
		t.Fatal("UnmarshalJSON leaked service_kind into Attributes")
	}
	if !reflect.DeepEqual(decoded, viaJSON) {
		t.Fatalf("decode seam / JSON parity: decoded = %+v, viaJSON = %+v", decoded, viaJSON)
	}

	// Named field wins over a stale Attributes copy on BOTH encode paths.
	stale := serviceKindTestRelationship()
	stale.Attributes = map[string]any{"service_kind": "stale"}
	stalePayload, err := EncodeAWSRelationship(stale)
	if err != nil {
		t.Fatalf("EncodeAWSRelationship(stale) error = %v", err)
	}
	if stalePayload["service_kind"] != "cloudwatch" {
		t.Fatalf("named ServiceKind must win on Encode; payload service_kind = %v", stalePayload["service_kind"])
	}
	staleRaw, err := json.Marshal(stale)
	if err != nil {
		t.Fatalf("json.Marshal(stale) error = %v", err)
	}
	if count := strings.Count(string(staleRaw), `"service_kind"`); count != 1 {
		t.Fatalf("MarshalJSON(stale) emitted service_kind %d times, want 1; raw = %s", count, staleRaw)
	}
	var staleMap map[string]any
	if err := json.Unmarshal(staleRaw, &staleMap); err != nil {
		t.Fatalf("json.Unmarshal(stale) to map error = %v", err)
	}
	if staleMap["service_kind"] != "cloudwatch" {
		t.Fatalf("named ServiceKind must win on Marshal; service_kind = %v", staleMap["service_kind"])
	}

	// A non-nil pointer to "" is observed: both paths emit the empty string
	// (addStringPtr writes *value for any non-nil pointer, and encoding/json
	// omitempty omits only a nil *string, never a pointer to "").
	empty := serviceKindTestRelationship()
	empty.ServiceKind = stringPtr("")
	empty.Attributes = map[string]any{"service_kind": "stale"}
	emptyPayload, err := EncodeAWSRelationship(empty)
	if err != nil {
		t.Fatalf("EncodeAWSRelationship(empty) error = %v", err)
	}
	if value, ok := emptyPayload["service_kind"]; !ok || value != "" {
		t.Fatalf("Encode empty ServiceKind = %v (present=%v), want present empty string", value, ok)
	}
	emptyRaw, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("json.Marshal(empty) error = %v", err)
	}
	var emptyMap map[string]any
	if err := json.Unmarshal(emptyRaw, &emptyMap); err != nil {
		t.Fatalf("json.Unmarshal(empty) to map error = %v", err)
	}
	if value, ok := emptyMap["service_kind"]; !ok || value != "" {
		t.Fatalf("Marshal empty ServiceKind = %v (present=%v), want present empty string; raw = %s", value, ok, emptyRaw)
	}
}

// TestAWSRelationship_LegacyAttributesServiceKindPromotion is the regression
// test for legacy callers that still set Attributes["service_kind"] with a
// nil named field: both EncodeAWSRelationship and Relationship.MarshalJSON
// must promote a non-empty string value to the top-level wire key so the
// wire bytes match what the pre-#125 Attributes flattening produced, and
// decoding that payload lands the value on the named field. An empty string
// or a non-string Attributes value is never promoted.
func TestAWSRelationship_LegacyAttributesServiceKindPromotion(t *testing.T) {
	t.Parallel()

	legacyBase := func(attributes map[string]any) awsv1.Relationship {
		return awsv1.Relationship{
			AccountID:        "111111111111",
			Region:           "us-east-1",
			RelationshipType: "attached_to",
			SourceResourceID: "eni-0abc",
			TargetResourceID: "i-0def",
			Attributes:       attributes,
		}
	}

	t.Run("legacy_caller_wire_bytes_preserved_on_both_paths", func(t *testing.T) {
		t.Parallel()
		legacy := legacyBase(map[string]any{
			"service_kind": "ec2",
			"attributes":   map[string]any{"attachment_id": "eni-attach-1"},
		})

		payload, err := EncodeAWSRelationship(legacy)
		if err != nil {
			t.Fatalf("EncodeAWSRelationship(legacy) error = %v, want nil", err)
		}
		wantPayload := map[string]any{
			"account_id":         "111111111111",
			"region":             "us-east-1",
			"service_kind":       "ec2",
			"relationship_type":  "attached_to",
			"source_resource_id": "eni-0abc",
			"target_resource_id": "i-0def",
			"attributes":         map[string]any{"attachment_id": "eni-attach-1"},
		}
		if !reflect.DeepEqual(payload, wantPayload) {
			t.Fatalf("EncodeAWSRelationship(legacy) = %#v, want %#v", payload, wantPayload)
		}

		raw, err := json.Marshal(legacy)
		if err != nil {
			t.Fatalf("json.Marshal(legacy) error = %v", err)
		}
		if count := strings.Count(string(raw), `"service_kind"`); count != 1 {
			t.Fatalf("MarshalJSON(legacy) emitted service_kind %d times, want 1; raw = %s", count, raw)
		}
		encodedRaw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("json.Marshal(encoded payload) error = %v", err)
		}
		if string(encodedRaw) != string(raw) {
			t.Fatalf("wire bytes differ: Encode path = %s, Marshal path = %s", encodedRaw, raw)
		}

		decoded, err := decodeAWSRelationshipForServiceKindTest(payload)
		if err != nil {
			t.Fatalf("DecodeAWSRelationship(promoted) error = %v, want nil", err)
		}
		requireServiceKind(t, decoded.ServiceKind, "ec2")
		if _, leaked := decoded.Attributes["service_kind"]; leaked {
			t.Fatal("promoted service_kind leaked into Attributes on decode")
		}

		var viaJSON awsv1.Relationship
		if err := json.Unmarshal(raw, &viaJSON); err != nil {
			t.Fatalf("json.Unmarshal(promoted) error = %v", err)
		}
		if !reflect.DeepEqual(decoded, viaJSON) {
			t.Fatalf("promoted parity: decoded = %+v, viaJSON = %+v", decoded, viaJSON)
		}
	})

	for _, tc := range []struct {
		name  string
		value any
	}{
		{name: "empty_string_attributes_value_not_promoted", value: ""},
		{name: "number_attributes_value_not_promoted", value: 42},
		{name: "bool_attributes_value_not_promoted", value: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			legacy := legacyBase(map[string]any{"service_kind": tc.value})

			payload, err := EncodeAWSRelationship(legacy)
			if err != nil {
				t.Fatalf("EncodeAWSRelationship() error = %v, want nil", err)
			}
			if value, ok := payload["service_kind"]; ok {
				t.Fatalf("Encode promoted %v, want service_kind omitted; payload = %#v", value, payload)
			}

			raw, err := json.Marshal(legacy)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if strings.Contains(string(raw), `"service_kind"`) {
				t.Fatalf("MarshalJSON promoted %v, want service_kind omitted; raw = %s", tc.value, raw)
			}
		})
	}
}
