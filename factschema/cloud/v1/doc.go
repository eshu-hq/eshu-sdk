// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package v1 defines the schema-version-1 typed payload structs for the
// provider-neutral "cloud" fact family (Contract System v1 §3.1,
// docs/internal/design/contract-system-v1.md), decoded through the parent
// factschema package's kind-keyed seam (decode.go, decode_cloud.go).
//
// Five canonical multi-cloud fact kinds live here:
//
//   - Resource (cloud.resource)
//   - Relationship (cloud.relationship)
//   - DNSRecord (cloud.dns_record)
//   - TagObservation (cloud.tag_observation)
//   - Warning (cloud.warning)
//
// These canonical kinds unify the core inventory, relationship, DNS,
// redaction-safe tag observation, and collection warning shapes across AWS,
// Azure, GCP, Cloudflare, and future cloud collectors while preserving full
// backward compatibility with the existing provider-specific packages
// (aws/v1, azure/v1, gcp/v1, cloudflare/v1).
//
// Resource and Relationship are polymorphic generic envelopes mirroring
// aws/v1.Resource, azure/v1.CloudResource, and gcp/v1.Resource: each struct
// types and validates the shared identity contract and common cross-cloud
// fields, and passes every remaining top-level payload key through untyped in
// Attributes (`json:"-"`) with JSON type fidelity preserved by custom
// UnmarshalJSON and MarshalJSON methods. Named-field-only callers that never
// inspect Attributes may pass factschema.WithoutAttributesRemainder() to
// DecodeCloudResource or DecodeCloudRelationship.
//
// DNSRecord, TagObservation, and Warning carry fixed named field sets with no
// Attributes pass-through remainder. DNSRecord supports both plaintext and
// fingerprinted DNS records; DecodeCloudDNSRecord fails closed when neither
// RecordName nor RecordNameFingerprint is non-empty. TagObservation carries
// keyed tag value fingerprints (never raw tag values) under
// tag_value_fingerprints.
//
// Each struct's required fields are non-pointer with no omitempty tag; the
// decode seam rejects a payload that omits one, or supplies an explicit JSON
// null for one, with a classified ClassificationInputInvalid error naming the
// field, never a zero-value struct. Optional fields are pointers, slices, or
// maps carrying omitempty, so an absent value decodes to nil and stays
// distinct from an observed zero.
package v1
