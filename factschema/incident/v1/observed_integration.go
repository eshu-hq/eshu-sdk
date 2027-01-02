// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// ObservedIntegration is the schema-version-1 typed payload for the
// "incident_routing.observed_integration" fact kind: one live service
// integration observed from an incident-management provider API.
//
// It is the vendor-neutral counterpart to ObservedPagerDutyIntegration,
// preserving the exact same wire fields and required identity contract while
// never carrying raw integration_key or routing_key values.
type ObservedIntegration struct {
	// Provider is the incident provider token (for example "pagerduty").
	// Required.
	Provider string `json:"provider"`

	// SourceClass is the routing source class ("observed"). Required.
	SourceClass string `json:"source_class"`

	// SourceKind is the routing source kind (for example "pagerduty_api").
	// Required.
	SourceKind string `json:"source_kind"`

	// Outcome is the observed-routing outcome token ("observed"). Required.
	Outcome string `json:"outcome"`

	// ResourceClass is the observed resource class ("service_integration").
	// Required.
	ResourceClass string `json:"resource_class"`

	// ProviderObjectID is the live integration's provider id. Required.
	ProviderObjectID string `json:"provider_object_id"`

	// ScopeID is the ingestion scope. Required.
	ScopeID string `json:"scope_id"`

	// DeclaredMatchState is the declared-vs-observed match state. Required.
	DeclaredMatchState string `json:"declared_match_state"`

	// RedactionState is the payload redaction state. Required.
	RedactionState string `json:"redaction_state"`

	// IntegrationID is the live integration id. Required.
	IntegrationID string `json:"integration_id"`

	// ServiceReference is the parent service id. Optional.
	ServiceReference *string `json:"service_reference,omitempty"`

	// IntegrationType is the integration type token. Optional.
	IntegrationType *string `json:"integration_type,omitempty"`

	// VendorReference is the integration vendor id. Optional.
	VendorReference *string `json:"vendor_reference,omitempty"`

	// RoutingKeyRedacted reports a redacted routing key was present. Optional.
	RoutingKeyRedacted *bool `json:"routing_key_redacted,omitempty"`

	// NameFingerprint is the redaction-safe fingerprint of the integration
	// summary. Optional.
	NameFingerprint *string `json:"name_fingerprint,omitempty"`

	// CreatedAt is the integration creation timestamp (RFC 3339). Optional.
	CreatedAt *string `json:"created_at,omitempty"`

	// UpdatedAt is the integration last-update timestamp (RFC 3339). Optional.
	UpdatedAt *string `json:"updated_at,omitempty"`

	// Disabled reports the integration is disabled. Optional.
	Disabled *bool `json:"disabled,omitempty"`

	// Deleted reports the integration was deleted. Optional.
	Deleted *bool `json:"deleted,omitempty"`

	// ManuallyCreated reports the integration was created outside IaC.
	// Optional.
	ManuallyCreated *bool `json:"manually_created,omitempty"`

	// DriftCandidateReason records why the integration is a drift candidate.
	// Optional.
	DriftCandidateReason *string `json:"drift_candidate_reason,omitempty"`

	// SourceURL is the provider's integration URL. Optional.
	SourceURL *string `json:"source_url,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`

	// Name is the plaintext integration name. Optional.
	Name *string `json:"name,omitempty"`

	// VendorID is the referenced vendor identifier. Optional.
	VendorID *string `json:"vendor_id,omitempty"`

	// VendorName is the plaintext vendor display name (for example "Grafana",
	// "Prometheus"). Optional.
	VendorName *string `json:"vendor_name,omitempty"`

	// ServiceName is the plaintext parent service name. Optional.
	ServiceName *string `json:"service_name,omitempty"`

	// SanitizedSummary is the sanitized non-secret integration summary. Never
	// carries integration_key or routing_key values. Optional.
	SanitizedSummary *string `json:"sanitized_summary,omitempty"`
}
