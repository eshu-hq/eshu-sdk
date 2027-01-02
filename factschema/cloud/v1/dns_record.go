// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// DNSRecord is the schema-version-1 typed payload for the "cloud.dns_record"
// fact kind (Contract System v1 §3.1,
// docs/internal/design/contract-system-v1.md).
//
// It unifies DNS record observations across AWS Route 53, Azure DNS, GCP Cloud
// DNS, and Cloudflare DNS without an untyped Attributes remainder. Both
// plaintext and redacted/fingerprinted emitters are supported:
// DecodeCloudDNSRecord validates that at least one of RecordName or
// RecordNameFingerprint is present and non-empty so DNS record identity never
// collapses.
type DNSRecord struct {
	// Provider identifies the DNS provider (for example "aws", "azure", "gcp",
	// or "cloudflare"). Required.
	Provider string `json:"provider"`

	// ZoneID is the provider-native zone identifier (Route 53 hosted_zone_id,
	// Azure zone_arm_resource_id, GCP managed_zone_full_resource_name, or
	// Cloudflare zone_id). Required.
	ZoneID string `json:"zone_id"`

	// RecordType is the DNS record type (for example "A", "AAAA", "CNAME", or
	// "TXT"). Required.
	RecordType string `json:"record_type"`

	// AccountID is the provider account, subscription, or project identifier.
	// Optional.
	AccountID *string `json:"account_id,omitempty"`

	// Region is the cloud region or location, when applicable. Optional.
	Region *string `json:"region,omitempty"`

	// RecordID is the provider-assigned DNS record identifier (for example
	// Cloudflare's record_id). Optional.
	RecordID *string `json:"record_id,omitempty"`

	// ZoneName is the DNS zone name. Optional.
	ZoneName *string `json:"zone_name,omitempty"`

	// ZoneNormalizedID is the normalized zone join key. Optional.
	ZoneNormalizedID *string `json:"zone_normalized_id,omitempty"`

	// ZonePrivate reports whether the DNS zone is private. Optional.
	ZonePrivate *bool `json:"zone_private,omitempty"`

	// RecordName is the plaintext DNS record name when allowed by redaction
	// policy. Optional; DecodeCloudDNSRecord requires at least one of
	// RecordName or RecordNameFingerprint to be non-empty.
	RecordName *string `json:"record_name,omitempty"`

	// NormalizedRecordName is the lowercased, trailing-dot-normalized DNS
	// record name. Optional.
	NormalizedRecordName *string `json:"normalized_record_name,omitempty"`

	// RecordNameFingerprint is the redaction-safe fingerprint of the DNS
	// record name. Optional; DecodeCloudDNSRecord requires at least one of
	// RecordName or RecordNameFingerprint to be non-empty.
	RecordNameFingerprint *string `json:"record_name_fingerprint,omitempty"`

	// Targets are the plaintext record target values (AWS values, GCP targets,
	// or Cloudflare target). Optional.
	Targets []string `json:"targets,omitempty"`

	// TargetFingerprints are redaction-safe fingerprints of the record target
	// values. Optional.
	TargetFingerprints []string `json:"target_fingerprints,omitempty"`

	// TargetCount is the total number of observed record targets prior to any
	// truncation. Optional.
	TargetCount *int64 `json:"target_count,omitempty"`

	// TargetTruncated reports whether Targets or TargetFingerprints was
	// truncated to fit collection bounds. Optional.
	TargetTruncated *bool `json:"target_truncated,omitempty"`

	// TargetRedacted reports whether the plaintext target value was withheld
	// by redaction policy. Optional.
	TargetRedacted *bool `json:"target_redacted,omitempty"`

	// TTLSeconds is the record time-to-live in seconds. Optional.
	TTLSeconds *int64 `json:"ttl_seconds,omitempty"`

	// Priority is the MX/SRV record priority. Optional.
	Priority *int32 `json:"priority,omitempty"`

	// Proxied reports whether edge proxying is enabled (Cloudflare). Optional.
	Proxied *bool `json:"proxied,omitempty"`

	// Proxiable reports whether the record supports edge proxying
	// (Cloudflare). Optional.
	Proxiable *bool `json:"proxiable,omitempty"`

	// SetIdentifier differentiates weighted, latency, failover, or geolocation
	// records sharing a name and type (AWS Route 53). Optional.
	SetIdentifier *string `json:"set_identifier,omitempty"`

	// HasAliasTarget reports whether the record points to a provider alias
	// target (AWS Route 53). Optional.
	HasAliasTarget *bool `json:"has_alias_target,omitempty"`

	// AliasTarget carries provider alias-target metadata (for example AWS
	// Route 53 alias target fields). Optional.
	AliasTarget map[string]any `json:"alias_target,omitempty"`

	// RoutingPolicy carries provider routing-policy metadata (for example AWS
	// Route 53 routing policy fields). Optional.
	RoutingPolicy map[string]any `json:"routing_policy,omitempty"`

	// CorrelationAnchors are redaction-safe anchors for cross-collector joins.
	// Optional.
	CorrelationAnchors []string `json:"correlation_anchors,omitempty"`

	// Tags are non-sensitive DNS record tags (for example Cloudflare record
	// tags). Optional.
	Tags []string `json:"tags,omitempty"`

	// Comment is a non-sensitive provider record comment. Optional.
	Comment *string `json:"comment,omitempty"`

	// ProviderTime is the provider observation timestamp (RFC 3339). Optional.
	ProviderTime *string `json:"provider_time,omitempty"`

	// RedactionPolicyVersion identifies the redaction policy applied when
	// emitting fingerprinted fields. Optional.
	RedactionPolicyVersion *string `json:"redaction_policy_version,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`
}
