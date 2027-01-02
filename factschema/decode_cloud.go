// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"strings"

	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
)

// DecodeCloudResource decodes env.Payload into the latest cloudv1.Resource
// struct for the "cloud.resource" fact kind, dispatching on env.SchemaVersion
// major per Contract System v1 §3.2. Callers receive either the decoded struct
// or a classified *DecodeError; they must never substitute a zero-value struct
// on error.
//
// opts accepts DecodeOption values; passing none preserves the default decode.
// A named-field-only caller that never reads Resource.Attributes may pass
// WithoutAttributesRemainder() to skip rebuilding the remainder map.
func DecodeCloudResource(env Envelope, opts ...DecodeOption) (cloudv1.Resource, error) {
	decoded, err := decodeLatestMajor[cloudv1.Resource](FactKindCloudResource, env, opts...)
	if err != nil {
		return cloudv1.Resource{}, err
	}
	if err := validateCloudResource(decoded); err != nil {
		return cloudv1.Resource{}, err
	}
	return decoded, nil
}

// EncodeCloudResource marshals a cloudv1.Resource into the map[string]any
// payload shape an Envelope carries, flattening non-colliding Attributes keys
// to top level. It is the inverse of DecodeCloudResource for schema-version-1
// payloads.
func EncodeCloudResource(resource cloudv1.Resource) (map[string]any, error) {
	payload, err := encodeDirectPayload(resource)
	if err != nil {
		return nil, err
	}
	mergeUnknownPayloadKeys(payload, resource.Attributes, cloudResourcePayloadKeys)
	return payload, nil
}

// DecodeCloudRelationship decodes env.Payload into the latest
// cloudv1.Relationship struct for the "cloud.relationship" fact kind. See
// DecodeCloudResource for the dispatch, error, and DecodeOption contract.
func DecodeCloudRelationship(env Envelope, opts ...DecodeOption) (cloudv1.Relationship, error) {
	decoded, err := decodeLatestMajor[cloudv1.Relationship](FactKindCloudRelationship, env, opts...)
	if err != nil {
		return cloudv1.Relationship{}, err
	}
	if err := validateCloudRelationship(decoded); err != nil {
		return cloudv1.Relationship{}, err
	}
	return decoded, nil
}

// EncodeCloudRelationship marshals a cloudv1.Relationship into the
// map[string]any payload shape an Envelope carries, flattening non-colliding
// Attributes keys to top level. It is the inverse of DecodeCloudRelationship
// for schema-version-1 payloads.
func EncodeCloudRelationship(relationship cloudv1.Relationship) (map[string]any, error) {
	payload, err := encodeDirectPayload(relationship)
	if err != nil {
		return nil, err
	}
	mergeUnknownPayloadKeys(payload, relationship.Attributes, cloudRelationshipPayloadKeys)
	return payload, nil
}

// DecodeCloudDNSRecord decodes env.Payload into the latest cloudv1.DNSRecord
// struct for the "cloud.dns_record" fact kind. In addition to required-field
// validation on provider, zone_id, and record_type, it validates that at least
// one of record_name or record_name_fingerprint is present and non-empty so
// DNS record identity never collapses.
func DecodeCloudDNSRecord(env Envelope) (cloudv1.DNSRecord, error) {
	decoded, err := decodeLatestMajor[cloudv1.DNSRecord](FactKindCloudDNSRecord, env)
	if err != nil {
		return cloudv1.DNSRecord{}, err
	}
	if err := validateCloudDNSRecord(decoded); err != nil {
		return cloudv1.DNSRecord{}, err
	}
	return decoded, nil
}

// EncodeCloudDNSRecord marshals a cloudv1.DNSRecord into the map[string]any
// payload shape an Envelope carries. It is the inverse of DecodeCloudDNSRecord
// for schema-version-1 payloads.
func EncodeCloudDNSRecord(record cloudv1.DNSRecord) (map[string]any, error) {
	return encodeDirectPayload(record)
}

// DecodeCloudTagObservation decodes env.Payload into the latest
// cloudv1.TagObservation struct for the "cloud.tag_observation" fact kind.
func DecodeCloudTagObservation(env Envelope) (cloudv1.TagObservation, error) {
	decoded, err := decodeLatestMajor[cloudv1.TagObservation](FactKindCloudTagObservation, env)
	if err != nil {
		return cloudv1.TagObservation{}, err
	}
	if err := validateCloudTagObservation(decoded); err != nil {
		return cloudv1.TagObservation{}, err
	}
	return decoded, nil
}

// EncodeCloudTagObservation marshals a cloudv1.TagObservation into the
// map[string]any payload shape an Envelope carries. It is the inverse of
// DecodeCloudTagObservation for schema-version-1 payloads.
func EncodeCloudTagObservation(observation cloudv1.TagObservation) (map[string]any, error) {
	return encodeDirectPayload(observation)
}

// DecodeCloudWarning decodes env.Payload into the latest cloudv1.Warning
// struct for the "cloud.warning" fact kind.
func DecodeCloudWarning(env Envelope) (cloudv1.Warning, error) {
	decoded, err := decodeLatestMajor[cloudv1.Warning](FactKindCloudWarning, env)
	if err != nil {
		return cloudv1.Warning{}, err
	}
	if err := validateCloudWarning(decoded); err != nil {
		return cloudv1.Warning{}, err
	}
	return decoded, nil
}

// EncodeCloudWarning marshals a cloudv1.Warning into the map[string]any
// payload shape an Envelope carries. It is the inverse of DecodeCloudWarning
// for schema-version-1 payloads.
func EncodeCloudWarning(warning cloudv1.Warning) (map[string]any, error) {
	return encodeDirectPayload(warning)
}

func validateCloudResource(resource cloudv1.Resource) error {
	for _, f := range []struct {
		name  string
		value string
	}{
		{"provider", resource.Provider},
		{"account_id", resource.AccountID},
		{"resource_id", resource.ResourceID},
		{"resource_type", resource.ResourceType},
	} {
		if err := validateRequiredNonBlank(FactKindCloudResource, f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

func validateCloudRelationship(relationship cloudv1.Relationship) error {
	for _, f := range []struct {
		name  string
		value string
	}{
		{"provider", relationship.Provider},
		{"relationship_type", relationship.RelationshipType},
		{"source_resource_id", relationship.SourceResourceID},
		{"target_resource_id", relationship.TargetResourceID},
	} {
		if err := validateRequiredNonBlank(FactKindCloudRelationship, f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

func validateCloudDNSRecord(record cloudv1.DNSRecord) error {
	for _, f := range []struct {
		name  string
		value string
	}{
		{"provider", record.Provider},
		{"zone_id", record.ZoneID},
		{"record_type", record.RecordType},
	} {
		if err := validateRequiredNonBlank(FactKindCloudDNSRecord, f.name, f.value); err != nil {
			return err
		}
	}
	hasName := record.RecordName != nil && strings.TrimSpace(*record.RecordName) != ""
	hasFingerprint := record.RecordNameFingerprint != nil && strings.TrimSpace(*record.RecordNameFingerprint) != ""
	if !hasName && !hasFingerprint {
		return invalidFieldDecodeError(
			FactKindCloudDNSRecord,
			"record_name",
			errors.New("at least one of record_name or record_name_fingerprint must be non-empty"),
		)
	}
	return nil
}

func validateCloudTagObservation(observation cloudv1.TagObservation) error {
	for _, f := range []struct {
		name  string
		value string
	}{
		{"provider", observation.Provider},
		{"resource_id", observation.ResourceID},
		{"resource_type", observation.ResourceType},
	} {
		if err := validateRequiredNonBlank(FactKindCloudTagObservation, f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

func validateCloudWarning(warning cloudv1.Warning) error {
	for _, f := range []struct {
		name  string
		value string
	}{
		{"provider", warning.Provider},
		{"warning_kind", warning.WarningKind},
		{"outcome", warning.Outcome},
	} {
		if err := validateRequiredNonBlank(FactKindCloudWarning, f.name, f.value); err != nil {
			return err
		}
	}
	return nil
}

var cloudResourcePayloadKeys = map[string]struct{}{
	"provider":               {},
	"account_id":             {},
	"resource_id":            {},
	"resource_type":          {},
	"region":                 {},
	"normalized_resource_id": {},
	"arn":                    {},
	"name":                   {},
	"state":                  {},
	"service_kind":           {},
	"tags":                   {},
	"correlation_anchors":    {},
	"collector_instance_id":  {},
	"provider_time":          {},
}

var cloudRelationshipPayloadKeys = map[string]struct{}{
	"provider":                      {},
	"relationship_type":             {},
	"source_resource_id":            {},
	"target_resource_id":            {},
	"account_id":                    {},
	"region":                        {},
	"service_kind":                  {},
	"source_normalized_resource_id": {},
	"target_normalized_resource_id": {},
	"source_resource_type":          {},
	"target_resource_type":          {},
	"support_state":                 {},
	"collector_instance_id":         {},
}
