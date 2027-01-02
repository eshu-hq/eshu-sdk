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
	return decodeLatestMajor[cloudv1.Resource](FactKindCloudResource, env, opts...)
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
	return decodeLatestMajor[cloudv1.Relationship](FactKindCloudRelationship, env, opts...)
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
	return decodeLatestMajor[cloudv1.TagObservation](FactKindCloudTagObservation, env)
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
	return decodeLatestMajor[cloudv1.Warning](FactKindCloudWarning, env)
}

// EncodeCloudWarning marshals a cloudv1.Warning into the map[string]any
// payload shape an Envelope carries. It is the inverse of DecodeCloudWarning
// for schema-version-1 payloads.
func EncodeCloudWarning(warning cloudv1.Warning) (map[string]any, error) {
	return encodeDirectPayload(warning)
}

func validateCloudDNSRecord(record cloudv1.DNSRecord) error {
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
