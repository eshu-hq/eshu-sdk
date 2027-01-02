// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// ObservedEscalationPolicy is the schema-version-1 typed payload for the
// "incident_routing.observed_escalation_policy" fact kind: one live escalation
// policy observed from an incident-management provider API.
//
// It is the vendor-neutral counterpart to ObservedPagerDutyEscalationPolicy,
// reusing EscalationRule and EscalationTarget. Redaction by construction:
// carries only IDs and display names — never user phone, SMS, private email,
// credentials, or routing keys.
//
// Provider and PolicyID are required; every other field is optional.
type ObservedEscalationPolicy struct {
	// Provider is the incident provider token (for example "pagerduty").
	// Required.
	Provider string `json:"provider"`

	// PolicyID is the provider-assigned escalation policy identifier.
	// Required.
	PolicyID string `json:"policy_id"`

	// Name is the plaintext escalation policy name. Optional.
	Name *string `json:"name,omitempty"`

	// Description is the plaintext escalation policy description. Optional.
	Description *string `json:"description,omitempty"`

	// NumLoops is the number of times the escalation policy repeats if
	// unacknowledged. Optional.
	NumLoops *int `json:"num_loops,omitempty"`

	// TeamIDs are the identifiers of teams associated with this policy.
	// Optional.
	TeamIDs []string `json:"team_ids,omitempty"`

	// TeamNames are the plaintext names of teams associated with this policy.
	// Optional.
	TeamNames []string `json:"team_names,omitempty"`

	// ServiceIDs are the identifiers of services using this escalation policy.
	// Optional.
	ServiceIDs []string `json:"service_ids,omitempty"`

	// ServiceNames are the plaintext names of services using this escalation
	// policy. Optional.
	ServiceNames []string `json:"service_names,omitempty"`

	// Rules are the ordered escalation tiers in this policy. Optional.
	Rules []EscalationRule `json:"rules,omitempty"`

	// SanitizedHTMLURL is the sanitized provider web HTML URL for the
	// escalation policy. Optional.
	SanitizedHTMLURL *string `json:"sanitized_html_url,omitempty"`

	// ObservedAt is the collector observation timestamp (RFC 3339). Optional.
	ObservedAt *string `json:"observed_at,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`
}
