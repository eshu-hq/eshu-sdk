// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// TagObservation is the schema-version-1 typed payload for the
// "cloud.tag_observation" fact kind (Contract System v1 §3.1,
// docs/internal/design/contract-system-v1.md).
//
// It carries a redaction-safe observation of resource tags/labels across cloud
// providers using keyed tag value fingerprints (TagValueFingerprints) rather
// than raw tag values, and carries no untyped Attributes pass-through.
type TagObservation struct {
	// Provider identifies the cloud provider (for example "aws", "azure", or
	// "gcp"). Required.
	Provider string `json:"provider"`

	// ResourceID is the provider-native resource identifier (ARN, ARM ID, or
	// CAI full resource name). Required.
	ResourceID string `json:"resource_id"`

	// ResourceType is the provider resource type token. Required.
	ResourceType string `json:"resource_type"`

	// TagValueFingerprints maps tag/label keys to redaction-safe fingerprints
	// of their values (never raw tag values). Required — a tag observation
	// without fingerprinted tag evidence has no payload truth.
	TagValueFingerprints map[string]string `json:"tag_value_fingerprints"`

	// AccountID is the provider account, subscription, or project identifier.
	// Optional.
	AccountID *string `json:"account_id,omitempty"`

	// Region is the cloud region or location. Optional.
	Region *string `json:"region,omitempty"`

	// NormalizedResourceID is the canonicalized resource join key. Optional.
	NormalizedResourceID *string `json:"normalized_resource_id,omitempty"`

	// ResourceGroup is the provider resource group name (for example Azure
	// resource groups). Optional.
	ResourceGroup *string `json:"resource_group,omitempty"`

	// ServiceKind is the provider service or namespace grouping (for example
	// Azure provider_namespace). Optional.
	ServiceKind *string `json:"service_kind,omitempty"`

	// ResourceName is the provider-reported display or resource name.
	// Optional.
	ResourceName *string `json:"resource_name,omitempty"`

	// TagKeys lists the observed tag/label key names. Optional.
	TagKeys []string `json:"tag_keys,omitempty"`

	// TagCount is the total number of tags observed on the resource prior to
	// any truncation. Optional.
	TagCount *int64 `json:"tag_count,omitempty"`

	// TagTruncated reports whether the observed tag set was truncated to fit
	// collection bounds. Optional.
	TagTruncated *bool `json:"tag_truncated,omitempty"`

	// SourceKind distinguishes direct resource tags from inherited/effective
	// tags (for example "direct" or "effective"). Optional.
	SourceKind *string `json:"source_kind,omitempty"`

	// TagInheritanceState maps tag keys to their inheritance classification.
	// Optional.
	TagInheritanceState map[string]string `json:"tag_inheritance_state,omitempty"`

	// ProviderTime is the provider observation timestamp (RFC 3339). Optional.
	ProviderTime *string `json:"provider_time,omitempty"`

	// RedactionPolicyVersion identifies the redaction policy applied to the
	// tag value fingerprints. Optional.
	RedactionPolicyVersion *string `json:"redaction_policy_version,omitempty"`
}
