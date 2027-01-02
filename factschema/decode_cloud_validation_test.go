// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"errors"
	"testing"

	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
)

func TestCloudDecoders_RejectBlankAndWhitespaceRequiredFields(t *testing.T) {
	t.Parallel()

	cases := []struct {
		kind   string
		fields []string
	}{
		{FactKindCloudResource, []string{"provider", "account_id", "resource_id", "resource_type"}},
		{FactKindCloudRelationship, []string{"provider", "relationship_type", "source_resource_id", "target_resource_id"}},
		{FactKindCloudDNSRecord, []string{"provider", "zone_id", "record_type"}},
		{FactKindCloudTagObservation, []string{"provider", "resource_id", "resource_type"}},
		{FactKindCloudWarning, []string{"provider", "warning_kind", "outcome"}},
	}

	for _, tc := range cases {
		for _, field := range tc.fields {
			for _, bad := range []struct {
				label string
				val   string
			}{
				{"empty", ""},
				{"whitespace", "   \t\n "},
			} {
				t.Run(tc.kind+"/"+field+"/"+bad.label, func(t *testing.T) {
					t.Parallel()
					payload := fullPayloadForKind(t, tc.kind)
					payload[field] = bad.val
					err := decodeByKind(t, tc.kind, payload)
					var decodeErr *DecodeError
					if !errors.As(err, &decodeErr) {
						t.Fatalf("decode %s with %s=%q: error = %v, want *DecodeError", tc.kind, field, bad.val, err)
					}
					if decodeErr.Classification != ClassificationInputInvalid || decodeErr.Field != field {
						t.Fatalf("decode %s with %s=%q: got (class=%q, field=%q), want (input_invalid, %q)", tc.kind, field, bad.val, decodeErr.Classification, decodeErr.Field, field)
					}
				})
			}
		}
	}
}

func TestCloudAttributes_CannotForgeOmittedOptionalNamedFields(t *testing.T) {
	t.Parallel()

	t.Run("resource", func(t *testing.T) {
		t.Parallel()
		res := cloudv1.Resource{
			Provider:     "aws",
			AccountID:    "123456789012",
			ResourceID:   "i-123",
			ResourceType: "aws_instance",
			Region:       nil, // omitted optional named field
			Attributes: map[string]any{
				"region":        "spoofed-region",
				"arn":           "spoofed-arn",
				"instance_type": "m6i.large",
			},
		}
		payload, err := EncodeCloudResource(res)
		if err != nil {
			t.Fatalf("EncodeCloudResource() error = %v", err)
		}
		if _, forged := payload["region"]; forged {
			t.Fatalf("EncodeCloudResource forged omitted optional field region: %v", payload["region"])
		}
		if _, forged := payload["arn"]; forged {
			t.Fatalf("EncodeCloudResource forged omitted optional field arn: %v", payload["arn"])
		}
		if payload["instance_type"] != "m6i.large" {
			t.Fatalf("EncodeCloudResource dropped non-colliding attribute: %v", payload)
		}

		raw, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("json.Marshal(Resource) error = %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("json.Unmarshal error = %v", err)
		}
		if _, forged := m["region"]; forged {
			t.Fatalf("Resource.MarshalJSON forged omitted optional field region: %v", m["region"])
		}
		if _, forged := m["arn"]; forged {
			t.Fatalf("Resource.MarshalJSON forged omitted optional field arn: %v", m["arn"])
		}
		if m["instance_type"] != "m6i.large" {
			t.Fatalf("Resource.MarshalJSON dropped non-colliding attribute: %v", m)
		}
	})

	t.Run("relationship", func(t *testing.T) {
		t.Parallel()
		rel := cloudv1.Relationship{
			Provider:         "azure",
			RelationshipType: "VM_USES_DISK",
			SourceResourceID: "/subscriptions/s/vm/1",
			TargetResourceID: "/subscriptions/s/disk/1",
			Region:           nil, // omitted optional named field
			SupportState:     nil, // omitted optional named field
			Attributes: map[string]any{
				"region":        "spoofed-region",
				"support_state": "spoofed",
				"provider":      "spoofed-provider",
				"caching":       "ReadWrite",
			},
		}
		payload, err := EncodeCloudRelationship(rel)
		if err != nil {
			t.Fatalf("EncodeCloudRelationship() error = %v", err)
		}
		if _, forged := payload["region"]; forged {
			t.Fatalf("EncodeCloudRelationship forged omitted optional field region: %v", payload["region"])
		}
		if _, forged := payload["support_state"]; forged {
			t.Fatalf("EncodeCloudRelationship forged omitted optional field support_state: %v", payload["support_state"])
		}
		if payload["provider"] != "azure" {
			t.Fatalf("EncodeCloudRelationship overwrote provider: %v", payload["provider"])
		}
		if payload["caching"] != "ReadWrite" {
			t.Fatalf("EncodeCloudRelationship dropped non-colliding attribute: %v", payload)
		}

		raw, err := json.Marshal(rel)
		if err != nil {
			t.Fatalf("json.Marshal(Relationship) error = %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("json.Unmarshal error = %v", err)
		}
		if _, forged := m["region"]; forged {
			t.Fatalf("Relationship.MarshalJSON forged omitted optional field region: %v", m["region"])
		}
		if _, forged := m["support_state"]; forged {
			t.Fatalf("Relationship.MarshalJSON forged omitted optional field support_state: %v", m["support_state"])
		}
		if m["provider"] != "azure" {
			t.Fatalf("Relationship.MarshalJSON overwrote provider: %v", m["provider"])
		}
		if m["caching"] != "ReadWrite" {
			t.Fatalf("Relationship.MarshalJSON dropped non-colliding attribute: %v", m)
		}
	})
}
