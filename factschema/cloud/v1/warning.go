// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

// Warning is the schema-version-1 typed payload for the "cloud.warning" fact
// kind (Contract System v1 §3.1, docs/internal/design/contract-system-v1.md).
//
// It unifies bounded collection-warning signals across AWS, Azure, GCP, and
// Cloudflare collectors without an untyped top-level Attributes pass-through
// (Attributes here is an explicit optional named map matching aws/v1.Warning).
type Warning struct {
	// Provider identifies the cloud provider (for example "aws", "azure",
	// "gcp", or "cloudflare"). Required.
	Provider string `json:"provider"`

	// WarningKind classifies the collection warning. Required.
	WarningKind string `json:"warning_kind"`

	// Outcome classifies the completeness impact (for example "partial",
	// "stale", "unavailable", "unsupported", or "skipped"). Required.
	Outcome string `json:"outcome"`

	// AccountID is the provider account, subscription, or project identifier.
	// Optional.
	AccountID *string `json:"account_id,omitempty"`

	// Region is the cloud region or location. Optional.
	Region *string `json:"region,omitempty"`

	// ZoneID is the DNS or edge zone identifier when the warning is scoped to
	// a zone (for example Cloudflare). Optional.
	ZoneID *string `json:"zone_id,omitempty"`

	// ServiceKind identifies the affected service or resource family (AWS
	// service_kind or Azure resource_family). Optional.
	ServiceKind *string `json:"service_kind,omitempty"`

	// ErrorClass classifies the underlying provider or transport error.
	// Optional.
	ErrorClass *string `json:"error_class,omitempty"`

	// Endpoint is the sanitized API endpoint or operation associated with the
	// warning (never carrying credentials or query tokens). Optional.
	Endpoint *string `json:"endpoint,omitempty"`

	// HTTPStatus is the HTTP status code returned by the provider, when
	// applicable. Optional.
	HTTPStatus *int32 `json:"http_status,omitempty"`

	// Message is a sanitized human-readable warning summary or reason.
	// Optional.
	Message *string `json:"message,omitempty"`

	// Retryable reports whether retrying collection may resolve the warning.
	// Optional.
	Retryable *bool `json:"retryable,omitempty"`

	// HiddenCount is the number of resources or records omitted or hidden by
	// this warning (Azure hidden_resource_count, GCP/Cloudflare hidden_count).
	// Optional.
	HiddenCount *int64 `json:"hidden_count,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`

	// Attributes holds optional structured non-sensitive warning metadata as a
	// named payload key (not a polymorphic top-level remainder). Optional.
	Attributes map[string]any `json:"attributes,omitempty"`
}
