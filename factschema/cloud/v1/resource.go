// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

import "encoding/json"

// Resource is the schema-version-1 typed payload for the "cloud.resource" fact
// kind (Contract System v1 §3.1, docs/internal/design/contract-system-v1.md).
//
// cloud.resource is a polymorphic canonical envelope spanning AWS, Azure, GCP,
// Cloudflare, and future cloud providers. It types and validates the shared
// cross-cloud identity contract and common projector fields while passing
// provider- or resource-type-specific top-level keys through untyped in
// Attributes (`json:"-"`).
//
// Required fields (Provider, AccountID, ResourceID, ResourceType) anchor the
// resource identity. Optional fields cover normalized join keys, display
// metadata, non-sensitive structural tags, correlation anchors, and collector
// provenance. Attributes captures every remaining top-level payload key with
// JSON type fidelity preserved across UnmarshalJSON/MarshalJSON round trips.
type Resource struct {
	// Provider identifies the cloud provider (for example "aws", "azure",
	// "gcp", or "cloudflare"). Required.
	Provider string `json:"provider"`

	// AccountID is the provider account boundary identifier (AWS account ID,
	// Azure subscription ID, GCP project ID, or Cloudflare account ID).
	// Required.
	AccountID string `json:"account_id"`

	// ResourceID is the provider-native resource identifier (for example an
	// AWS resource ID or ARN, Azure ARM resource ID, GCP Cloud Asset Inventory
	// full resource name, or Cloudflare zone/tunnel/app ID). Required.
	ResourceID string `json:"resource_id"`

	// ResourceType is the provider resource type token (for example
	// "aws_s3_bucket", "microsoft.compute/virtualmachines",
	// "compute.googleapis.com/Instance", or "cloudflare_zone"). Required.
	ResourceType string `json:"resource_type"`

	// Region is the cloud region or location, when applicable. Optional (nil
	// or empty for global resources).
	Region *string `json:"region,omitempty"`

	// NormalizedResourceID is the canonicalized join key (for example a
	// lowercased ARM ID or canonical ARN). Optional.
	NormalizedResourceID *string `json:"normalized_resource_id,omitempty"`

	// ARN is the AWS Amazon Resource Name when distinct from a bare
	// ResourceID. Optional.
	ARN *string `json:"arn,omitempty"`

	// Name is the provider-reported display name or resource name. Optional.
	Name *string `json:"name,omitempty"`

	// State is the provider-reported lifecycle state. Optional.
	State *string `json:"state,omitempty"`

	// ServiceKind is the provider service or namespace grouping (AWS
	// service_kind, Azure provider_namespace, or GCP asset_type_family).
	// Optional.
	ServiceKind *string `json:"service_kind,omitempty"`

	// Tags holds non-sensitive structural tags or labels observed on the
	// resource. Optional.
	Tags map[string]string `json:"tags,omitempty"`

	// CorrelationAnchors are redaction-safe name/URI anchors published for
	// cross-collector join resolution. Optional.
	CorrelationAnchors []string `json:"correlation_anchors,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`

	// ProviderTime is the provider observation or update timestamp (RFC 3339).
	// Optional.
	ProviderTime *string `json:"provider_time,omitempty"`

	// Attributes carries every top-level payload key with no named struct
	// field above, untyped and with JSON type fidelity preserved by the custom
	// UnmarshalJSON. Optional: a payload with no unmodeled top-level keys
	// leaves it nil.
	Attributes map[string]any `json:"-"`
}

// resourceKnownKeys is the set of payload keys owned by named Resource fields.
var resourceKnownKeys = map[string]struct{}{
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

// resourceAlias is Resource without the custom JSON methods, avoiding
// recursion during UnmarshalJSON and MarshalJSON.
type resourceAlias Resource

// UnmarshalJSON decodes the named fields normally and captures every remaining
// top-level payload key into Attributes with JSON-native Go types preserved.
func (r *Resource) UnmarshalJSON(data []byte) error {
	var named resourceAlias
	if err := json.Unmarshal(data, &named); err != nil {
		return err
	}
	*r = Resource(named)

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for key := range resourceKnownKeys {
		delete(raw, key)
	}
	if len(raw) > 0 {
		r.Attributes = raw
	}
	return nil
}

// MarshalJSON emits the named fields (honoring omitempty) and flattens
// Attributes back to top-level keys. Named fields always win over any
// same-named key in Attributes.
func (r Resource) MarshalJSON() ([]byte, error) {
	named, err := json.Marshal(resourceAlias(r))
	if err != nil {
		return nil, err
	}
	if len(r.Attributes) == 0 {
		return named, nil
	}

	var merged map[string]any
	if err := json.Unmarshal(named, &merged); err != nil {
		return nil, err
	}
	for key, value := range r.Attributes {
		if _, isKnown := resourceKnownKeys[key]; isKnown {
			continue
		}
		if _, alreadyNamed := merged[key]; alreadyNamed {
			continue
		}
		merged[key] = value
	}
	return json.Marshal(merged)
}
