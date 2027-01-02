// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
)

func cloudPtrStr(s string) *string { return &s }
func cloudPtrBool(b bool) *bool    { return &b }
func cloudPtrInt32(n int32) *int32 { return &n }
func cloudPtrInt64(n int64) *int64 { return &n }

func TestCloudResource_RoundTripAndWithoutAttributesRemainder(t *testing.T) {
	t.Parallel()

	want := cloudv1.Resource{
		Provider:             "aws",
		AccountID:            "123456789012",
		ResourceID:           "i-0123456789abcdef0",
		ResourceType:         "aws_instance",
		Region:               cloudPtrStr("us-east-1"),
		NormalizedResourceID: cloudPtrStr("arn:aws:ec2:us-east-1:123456789012:instance/i-0123456789abcdef0"),
		ARN:                  cloudPtrStr("arn:aws:ec2:us-east-1:123456789012:instance/i-0123456789abcdef0"),
		Name:                 cloudPtrStr("checkout-web-01"),
		State:                cloudPtrStr("running"),
		ServiceKind:          cloudPtrStr("ec2"),
		Tags:                 map[string]string{"env": "prod", "team": "checkout"},
		CorrelationAnchors:   []string{"checkout-web-01", "10.0.0.12"},
		CollectorInstanceID:  cloudPtrStr("collector-aws-1"),
		ProviderTime:         cloudPtrStr("2026-12-30T12:00:00Z"),
		Attributes: map[string]any{
			"instance_type": "m6i.large",
			"vpc_id":        "vpc-12345",
			"nested":        map[string]any{"ebs_optimized": true},
		},
	}

	payload, err := EncodeCloudResource(want)
	if err != nil {
		t.Fatalf("EncodeCloudResource() error = %v", err)
	}
	if payload["instance_type"] != "m6i.large" {
		t.Fatalf("encoded payload missing flattened Attributes key: %v", payload)
	}

	env := Envelope{FactKind: FactKindCloudResource, SchemaVersion: "1.0.0", Payload: payload}
	got, err := DecodeCloudResource(env)
	if err != nil {
		t.Fatalf("DecodeCloudResource() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeCloudResource() =\n%#v\nwant\n%#v", got, want)
	}

	// WithoutAttributesRemainder decodes every named field identically while
	// leaving Attributes nil.
	namedOnly, err := DecodeCloudResource(env, WithoutAttributesRemainder())
	if err != nil {
		t.Fatalf("DecodeCloudResource(WithoutAttributesRemainder()) error = %v", err)
	}
	if namedOnly.Attributes != nil {
		t.Fatalf("WithoutAttributesRemainder() Attributes = %v, want nil", namedOnly.Attributes)
	}
	wantNamedOnly := want
	wantNamedOnly.Attributes = nil
	if !reflect.DeepEqual(namedOnly, wantNamedOnly) {
		t.Fatalf("WithoutAttributesRemainder() named fields =\n%#v\nwant\n%#v", namedOnly, wantNamedOnly)
	}

	// JSON MarshalJSON / UnmarshalJSON parity.
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(Resource) error = %v", err)
	}
	var jsonDecoded cloudv1.Resource
	if err := json.Unmarshal(raw, &jsonDecoded); err != nil {
		t.Fatalf("json.Unmarshal(Resource) error = %v", err)
	}
	if !reflect.DeepEqual(jsonDecoded, want) {
		t.Fatalf("JSON round-trip Resource =\n%#v\nwant\n%#v", jsonDecoded, want)
	}

	// Named fields win over same-named keys in Attributes on both Encode and MarshalJSON.
	withCollision := want
	withCollision.Attributes = map[string]any{
		"provider":      "spoofed",
		"instance_type": "m6i.large",
	}
	collidedPayload, err := EncodeCloudResource(withCollision)
	if err != nil {
		t.Fatalf("EncodeCloudResource(collision) error = %v", err)
	}
	if collidedPayload["provider"] != "aws" {
		t.Fatalf("colliding Attributes key overwrote provider: got %v, want aws", collidedPayload["provider"])
	}
	collidedRaw, err := json.Marshal(withCollision)
	if err != nil {
		t.Fatalf("json.Marshal(collision) error = %v", err)
	}
	var collidedJSON map[string]any
	if err := json.Unmarshal(collidedRaw, &collidedJSON); err != nil {
		t.Fatalf("json.Unmarshal(collision) error = %v", err)
	}
	if collidedJSON["provider"] != "aws" {
		t.Fatalf("MarshalJSON allowed colliding Attributes key to overwrite provider: %v", collidedJSON["provider"])
	}
}

func TestCloudRelationship_RoundTripAndWithoutAttributesRemainder(t *testing.T) {
	t.Parallel()

	want := cloudv1.Relationship{
		Provider:                   "azure",
		RelationshipType:           "VM_USES_DISK",
		SourceResourceID:           "/subscriptions/sub-1/resourceGroups/rg-1/providers/Microsoft.Compute/virtualMachines/vm-1",
		TargetResourceID:           "/subscriptions/sub-1/resourceGroups/rg-1/providers/Microsoft.Compute/disks/disk-1",
		AccountID:                  cloudPtrStr("sub-1"),
		Region:                     cloudPtrStr("eastus"),
		ServiceKind:                cloudPtrStr("microsoft.compute"),
		SourceNormalizedResourceID: cloudPtrStr("/subscriptions/sub-1/resourcegroups/rg-1/providers/microsoft.compute/virtualmachines/vm-1"),
		TargetNormalizedResourceID: cloudPtrStr("/subscriptions/sub-1/resourcegroups/rg-1/providers/microsoft.compute/disks/disk-1"),
		SourceResourceType:         cloudPtrStr("microsoft.compute/virtualmachines"),
		TargetResourceType:         cloudPtrStr("microsoft.compute/disks"),
		SupportState:               cloudPtrStr("supported"),
		CollectorInstanceID:        cloudPtrStr("collector-azure-1"),
		Attributes: map[string]any{
			"attachment_lun": float64(0),
			"caching":        "ReadWrite",
		},
	}

	payload, err := EncodeCloudRelationship(want)
	if err != nil {
		t.Fatalf("EncodeCloudRelationship() error = %v", err)
	}
	env := Envelope{FactKind: FactKindCloudRelationship, SchemaVersion: "1.0.0", Payload: payload}

	got, err := DecodeCloudRelationship(env)
	if err != nil {
		t.Fatalf("DecodeCloudRelationship() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeCloudRelationship() =\n%#v\nwant\n%#v", got, want)
	}

	namedOnly, err := DecodeCloudRelationship(env, WithoutAttributesRemainder())
	if err != nil {
		t.Fatalf("DecodeCloudRelationship(WithoutAttributesRemainder()) error = %v", err)
	}
	if namedOnly.Attributes != nil {
		t.Fatalf("WithoutAttributesRemainder() Attributes = %v, want nil", namedOnly.Attributes)
	}
	wantNamedOnly := want
	wantNamedOnly.Attributes = nil
	if !reflect.DeepEqual(namedOnly, wantNamedOnly) {
		t.Fatalf("WithoutAttributesRemainder() named fields =\n%#v\nwant\n%#v", namedOnly, wantNamedOnly)
	}

	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(Relationship) error = %v", err)
	}
	var jsonDecoded cloudv1.Relationship
	if err := json.Unmarshal(raw, &jsonDecoded); err != nil {
		t.Fatalf("json.Unmarshal(Relationship) error = %v", err)
	}
	if !reflect.DeepEqual(jsonDecoded, want) {
		t.Fatalf("JSON round-trip Relationship =\n%#v\nwant\n%#v", jsonDecoded, want)
	}
}

func TestCloudDNSRecord_RoundTripAndNameOrFingerprintValidation(t *testing.T) {
	t.Parallel()

	t.Run("full_round_trip", func(t *testing.T) {
		t.Parallel()
		want := cloudv1.DNSRecord{
			Provider:               "cloudflare",
			ZoneID:                 "zone-123",
			RecordType:             "MX",
			AccountID:              cloudPtrStr("acct-123"),
			Region:                 cloudPtrStr("global"),
			RecordID:               cloudPtrStr("rec-456"),
			ZoneName:               cloudPtrStr("example.com"),
			ZoneNormalizedID:       cloudPtrStr("cloudflare:zone:zone-123"),
			ZonePrivate:            cloudPtrBool(false),
			RecordName:             cloudPtrStr("mail.example.com"),
			NormalizedRecordName:   cloudPtrStr("mail.example.com"),
			RecordNameFingerprint:  cloudPtrStr("fp:dns:mail.example.com"),
			Targets:                []string{"mx1.example.com"},
			TargetFingerprints:     []string{"fp:target:mx1.example.com"},
			TargetCount:            cloudPtrInt64(1),
			TargetTruncated:        cloudPtrBool(false),
			TargetRedacted:         cloudPtrBool(false),
			TTLSeconds:             cloudPtrInt64(3600),
			Priority:               cloudPtrInt32(10),
			Proxied:                cloudPtrBool(false),
			Proxiable:              cloudPtrBool(false),
			SetIdentifier:          cloudPtrStr("primary"),
			HasAliasTarget:         cloudPtrBool(false),
			AliasTarget:            map[string]any{"dns_name": "lb.example.com"},
			RoutingPolicy:          map[string]any{"failover": "PRIMARY"},
			CorrelationAnchors:     []string{"mail.example.com"},
			Tags:                   []string{"email"},
			Comment:                cloudPtrStr("primary mx"),
			ProviderTime:           cloudPtrStr("2026-12-30T12:00:00Z"),
			RedactionPolicyVersion: cloudPtrStr("1.0.0"),
			CollectorInstanceID:    cloudPtrStr("collector-cf-1"),
		}

		payload, err := EncodeCloudDNSRecord(want)
		if err != nil {
			t.Fatalf("EncodeCloudDNSRecord() error = %v", err)
		}
		got, err := DecodeCloudDNSRecord(Envelope{
			FactKind:      FactKindCloudDNSRecord,
			SchemaVersion: "1.0.0",
			Payload:       payload,
		})
		if err != nil {
			t.Fatalf("DecodeCloudDNSRecord() error = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecodeCloudDNSRecord() =\n%#v\nwant\n%#v", got, want)
		}
	})

	t.Run("record_name_only_succeeds", func(t *testing.T) {
		t.Parallel()
		got, err := DecodeCloudDNSRecord(Envelope{
			FactKind:      FactKindCloudDNSRecord,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"provider":    "aws",
				"zone_id":     "Z123",
				"record_type": "A",
				"record_name": "api.example.com.",
			},
		})
		if err != nil {
			t.Fatalf("DecodeCloudDNSRecord(record_name only) error = %v", err)
		}
		if got.RecordName == nil || *got.RecordName != "api.example.com." {
			t.Fatalf("RecordName = %v, want api.example.com.", got.RecordName)
		}
		if got.RecordNameFingerprint != nil {
			t.Fatalf("RecordNameFingerprint = %v, want nil", got.RecordNameFingerprint)
		}
	})

	t.Run("record_name_fingerprint_only_succeeds", func(t *testing.T) {
		t.Parallel()
		got, err := DecodeCloudDNSRecord(Envelope{
			FactKind:      FactKindCloudDNSRecord,
			SchemaVersion: "1.0.0",
			Payload: map[string]any{
				"provider":                "azure",
				"zone_id":                 "/subscriptions/sub-1/resourceGroups/rg/providers/Microsoft.Network/dnszones/example.com",
				"record_type":             "CNAME",
				"record_name_fingerprint": "fp:dns:abc123",
			},
		})
		if err != nil {
			t.Fatalf("DecodeCloudDNSRecord(fingerprint only) error = %v", err)
		}
		if got.RecordNameFingerprint == nil || *got.RecordNameFingerprint != "fp:dns:abc123" {
			t.Fatalf("RecordNameFingerprint = %v, want fp:dns:abc123", got.RecordNameFingerprint)
		}
		if got.RecordName != nil {
			t.Fatalf("RecordName = %v, want nil", got.RecordName)
		}
	})

	for _, tc := range []struct {
		name    string
		payload map[string]any
	}{
		{
			name: "neither_present",
			payload: map[string]any{
				"provider":    "aws",
				"zone_id":     "Z123",
				"record_type": "A",
			},
		},
		{
			name: "both_empty_strings",
			payload: map[string]any{
				"provider":                "aws",
				"zone_id":                 "Z123",
				"record_type":             "A",
				"record_name":             "",
				"record_name_fingerprint": "",
			},
		},
		{
			name: "both_whitespace_only",
			payload: map[string]any{
				"provider":                "gcp",
				"zone_id":                 "//dns.googleapis.com/projects/p/managedZones/z",
				"record_type":             "TXT",
				"record_name":             "   \t ",
				"record_name_fingerprint": " \n ",
			},
		},
		{
			name: "both_explicit_null",
			payload: map[string]any{
				"provider":                "azure",
				"zone_id":                 "zone-1",
				"record_type":             "AAAA",
				"record_name":             nil,
				"record_name_fingerprint": nil,
			},
		},
	} {
		t.Run("fails_closed/"+tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := DecodeCloudDNSRecord(Envelope{
				FactKind:      FactKindCloudDNSRecord,
				SchemaVersion: "1.0.0",
				Payload:       tc.payload,
			})
			if err == nil {
				t.Fatalf("DecodeCloudDNSRecord(%s) error = nil, want *DecodeError", tc.name)
			}
			var decodeErr *DecodeError
			if !errors.As(err, &decodeErr) {
				t.Fatalf("DecodeCloudDNSRecord(%s) error = %T, want *DecodeError", tc.name, err)
			}
			if decodeErr.FactKind != FactKindCloudDNSRecord {
				t.Fatalf("FactKind = %q, want %q", decodeErr.FactKind, FactKindCloudDNSRecord)
			}
			if decodeErr.Classification != ClassificationInputInvalid {
				t.Fatalf("Classification = %q, want %q", decodeErr.Classification, ClassificationInputInvalid)
			}
			if decodeErr.Field != "record_name" {
				t.Fatalf("Field = %q, want %q", decodeErr.Field, "record_name")
			}
			var zero cloudv1.DNSRecord
			if !reflect.DeepEqual(got, zero) {
				t.Fatalf("returned non-zero DNSRecord on error: %#v", got)
			}
		})
	}
}

func TestCloudTagObservation_RoundTripAndRequiredFingerprints(t *testing.T) {
	t.Parallel()

	want := cloudv1.TagObservation{
		Provider:               "gcp",
		ResourceID:             "//compute.googleapis.com/projects/demo/zones/us-central1-a/instances/vm-1",
		ResourceType:           "compute.googleapis.com/Instance",
		TagValueFingerprints:   map[string]string{"env": "fp:env:prod", "cost_center": "fp:cc:42"},
		AccountID:              cloudPtrStr("demo"),
		Region:                 cloudPtrStr("us-central1-a"),
		NormalizedResourceID:   cloudPtrStr("//compute.googleapis.com/projects/demo/zones/us-central1-a/instances/vm-1"),
		ResourceGroup:          cloudPtrStr("rg-core"),
		ServiceKind:            cloudPtrStr("compute"),
		ResourceName:           cloudPtrStr("vm-1"),
		TagKeys:                []string{"env", "cost_center"},
		TagCount:               cloudPtrInt64(2),
		TagTruncated:           cloudPtrBool(false),
		SourceKind:             cloudPtrStr("effective"),
		TagInheritanceState:    map[string]string{"env": "direct", "cost_center": "inherited"},
		ProviderTime:           cloudPtrStr("2026-12-30T12:00:00Z"),
		RedactionPolicyVersion: cloudPtrStr("1.0.0"),
	}

	payload, err := EncodeCloudTagObservation(want)
	if err != nil {
		t.Fatalf("EncodeCloudTagObservation() error = %v", err)
	}
	got, err := DecodeCloudTagObservation(Envelope{
		FactKind:      FactKindCloudTagObservation,
		SchemaVersion: "1.0.0",
		Payload:       payload,
	})
	if err != nil {
		t.Fatalf("DecodeCloudTagObservation() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeCloudTagObservation() =\n%#v\nwant\n%#v", got, want)
	}

	// Missing tag_value_fingerprints must dead-letter naming that field.
	delete(payload, "tag_value_fingerprints")
	failed, err := DecodeCloudTagObservation(Envelope{
		FactKind:      FactKindCloudTagObservation,
		SchemaVersion: "1.0.0",
		Payload:       payload,
	})
	var decodeErr *DecodeError
	if !errors.As(err, &decodeErr) || decodeErr.Field != "tag_value_fingerprints" || decodeErr.Classification != ClassificationInputInvalid {
		t.Fatalf("missing tag_value_fingerprints error = %v, want *DecodeError(Field=tag_value_fingerprints)", err)
	}
	var zero cloudv1.TagObservation
	if !reflect.DeepEqual(failed, zero) {
		t.Fatalf("returned non-zero TagObservation on error: %#v", failed)
	}
}

func TestCloudWarning_RoundTripAndNamedAttributes(t *testing.T) {
	t.Parallel()

	want := cloudv1.Warning{
		Provider:            "aws",
		WarningKind:         "access_denied",
		Outcome:             "partial",
		AccountID:           cloudPtrStr("123456789012"),
		Region:              cloudPtrStr("us-west-2"),
		ZoneID:              cloudPtrStr("Z123"),
		ServiceKind:         cloudPtrStr("rds"),
		ErrorClass:          cloudPtrStr("AccessDeniedException"),
		Endpoint:            cloudPtrStr("rds:DescribeDBInstances"),
		HTTPStatus:          cloudPtrInt32(403),
		Message:             cloudPtrStr("missing rds:DescribeDBInstances permission"),
		Retryable:           cloudPtrBool(false),
		HiddenCount:         cloudPtrInt64(5),
		CollectorInstanceID: cloudPtrStr("collector-aws-1"),
		Attributes:          map[string]any{"operation": "DescribeDBInstances"},
	}

	payload, err := EncodeCloudWarning(want)
	if err != nil {
		t.Fatalf("EncodeCloudWarning() error = %v", err)
	}
	got, err := DecodeCloudWarning(Envelope{
		FactKind:      FactKindCloudWarning,
		SchemaVersion: "1.0.0",
		Payload:       payload,
	})
	if err != nil {
		t.Fatalf("DecodeCloudWarning() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeCloudWarning() =\n%#v\nwant\n%#v", got, want)
	}
}

func TestCloudKinds_UnsupportedSchemaMajor(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{
		FactKindCloudResource,
		FactKindCloudRelationship,
		FactKindCloudDNSRecord,
		FactKindCloudTagObservation,
		FactKindCloudWarning,
	} {
		t.Run(kind, func(t *testing.T) {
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
