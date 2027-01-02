// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// ObservedSchedule is the schema-version-1 typed payload for the
// "incident_routing.observed_schedule" fact kind: one live on-call schedule
// and its current responder roster observed from an incident-management
// provider API.
//
// It is the vendor-neutral counterpart to ObservedPagerDutySchedule, reusing
// OnCallEntry. Redaction by construction: responder entries carry display
// names and user IDs only — never phone numbers, SMS endpoints, or private
// email addresses.
//
// Provider and ScheduleID are required; every other field is optional.
type ObservedSchedule struct {
	// Provider is the incident provider token (for example "pagerduty").
	// Required.
	Provider string `json:"provider"`

	// ScheduleID is the provider-assigned schedule identifier. Required.
	ScheduleID string `json:"schedule_id"`

	// Name is the plaintext schedule name. Optional.
	Name *string `json:"name,omitempty"`

	// Description is the plaintext schedule description. Optional.
	Description *string `json:"description,omitempty"`

	// TimeZone is the IANA time zone configured for the schedule. Optional.
	TimeZone *string `json:"time_zone,omitempty"`

	// TeamIDs are the identifiers of teams associated with this schedule.
	// Optional.
	TeamIDs []string `json:"team_ids,omitempty"`

	// TeamNames are the plaintext names of teams associated with this
	// schedule. Optional.
	TeamNames []string `json:"team_names,omitempty"`

	// EscalationPolicyIDs are the escalation policy identifiers referencing
	// this schedule. Optional.
	EscalationPolicyIDs []string `json:"escalation_policy_ids,omitempty"`

	// CurrentOnCalls are the active on-call responder entries for this
	// schedule. Optional.
	CurrentOnCalls []OnCallEntry `json:"current_on_calls,omitempty"`

	// SanitizedHTMLURL is the sanitized provider web HTML URL for the
	// schedule. Optional.
	SanitizedHTMLURL *string `json:"sanitized_html_url,omitempty"`

	// ObservedAt is the collector observation timestamp (RFC 3339). Optional.
	ObservedAt *string `json:"observed_at,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`
}
