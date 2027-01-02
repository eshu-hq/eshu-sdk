// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// ObservedService is the schema-version-1 typed payload for the
// "incident_routing.observed_service" fact kind: one live incident-management
// service observed from a provider API (for example PagerDuty, Opsgenie, or
// incident.io).
//
// It is the vendor-neutral counterpart to ObservedPagerDutyService, preserving
// the exact same wire fields and required identity contract while generalizing
// the fact kind beyond PagerDuty.
type ObservedService struct {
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

	// ResourceClass is the observed resource class ("service"). Required.
	ResourceClass string `json:"resource_class"`

	// ProviderObjectID is the live service's provider id. Required.
	ProviderObjectID string `json:"provider_object_id"`

	// ScopeID is the ingestion scope. Required.
	ScopeID string `json:"scope_id"`

	// DeclaredMatchState is the declared-vs-observed match state. Required.
	DeclaredMatchState string `json:"declared_match_state"`

	// RedactionState is the payload redaction state. Required.
	RedactionState string `json:"redaction_state"`

	// ServiceID is the live service id. Required.
	ServiceID string `json:"service_id"`

	// Status is the live service status. Optional.
	Status *string `json:"status,omitempty"`

	// AlertCreation is the service's alert-creation mode. Optional.
	AlertCreation *string `json:"alert_creation,omitempty"`

	// EscalationPolicyReference is the referenced escalation policy id.
	// Optional.
	EscalationPolicyReference *string `json:"escalation_policy_reference,omitempty"`

	// TeamReferences are the referenced team ids. Optional.
	TeamReferences []string `json:"team_references,omitempty"`

	// NameFingerprint is the redaction-safe fingerprint of the service
	// summary. Optional.
	NameFingerprint *string `json:"name_fingerprint,omitempty"`

	// CreatedAt is the service creation timestamp (RFC 3339). Optional.
	CreatedAt *string `json:"created_at,omitempty"`

	// UpdatedAt is the service last-update timestamp (RFC 3339). Optional.
	UpdatedAt *string `json:"updated_at,omitempty"`

	// Disabled reports the service is disabled. Optional.
	Disabled *bool `json:"disabled,omitempty"`

	// Deleted reports the service was deleted. Optional.
	Deleted *bool `json:"deleted,omitempty"`

	// ManuallyCreated reports the service was created outside IaC. Optional.
	ManuallyCreated *bool `json:"manually_created,omitempty"`

	// DriftCandidateReason records why the service is a drift candidate.
	// Optional.
	DriftCandidateReason *string `json:"drift_candidate_reason,omitempty"`

	// SourceURL is the provider's service URL. Optional.
	SourceURL *string `json:"source_url,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`

	// Name is the plaintext service name. Optional.
	Name *string `json:"name,omitempty"`

	// Description is the plaintext service description. Optional.
	Description *string `json:"description,omitempty"`

	// EscalationPolicyID is the referenced escalation policy identifier.
	// Optional.
	EscalationPolicyID *string `json:"escalation_policy_id,omitempty"`

	// EscalationPolicyName is the plaintext referenced escalation policy name.
	// Optional.
	EscalationPolicyName *string `json:"escalation_policy_name,omitempty"`

	// TeamIDs are the referenced team identifiers. Optional.
	TeamIDs []string `json:"team_ids,omitempty"`

	// TeamNames are the plaintext referenced team names. Optional.
	TeamNames []string `json:"team_names,omitempty"`

	// SanitizedHTMLURL is the sanitized provider web HTML URL for the service.
	// Optional.
	SanitizedHTMLURL *string `json:"sanitized_html_url,omitempty"`

	// ServiceType distinguishes technical services ("service") from business
	// services ("business_service"). Optional.
	ServiceType *string `json:"service_type,omitempty"`

	// PointOfContact is the plaintext business-service point-of-contact
	// display name (never phone, SMS, or private email). Optional.
	PointOfContact *string `json:"point_of_contact,omitempty"`
}
