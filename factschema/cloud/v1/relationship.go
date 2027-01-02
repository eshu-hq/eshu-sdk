// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1

import "encoding/json"

// Relationship is the schema-version-1 typed payload for the
// "cloud.relationship" fact kind (Contract System v1 §3.1,
// docs/internal/design/contract-system-v1.md).
//
// Like Resource, cloud.relationship is a polymorphic canonical envelope
// spanning AWS, Azure, GCP, and future cloud providers. It types and validates
// the shared relationship identity contract (Provider, RelationshipType,
// SourceResourceID, TargetResourceID) and common endpoint metadata while
// passing any remaining top-level payload keys through untyped in Attributes
// (`json:"-"`).
type Relationship struct {
	// Provider identifies the cloud provider (for example "aws", "azure", or
	// "gcp"). Required.
	Provider string `json:"provider"`

	// RelationshipType is the normalized provider relationship verb. Required.
	RelationshipType string `json:"relationship_type"`

	// SourceResourceID is the source endpoint's provider-native resource ID.
	// Required.
	SourceResourceID string `json:"source_resource_id"`

	// TargetResourceID is the target endpoint's provider-native resource ID.
	// Required.
	TargetResourceID string `json:"target_resource_id"`

	// AccountID is the provider account boundary identifier, when the
	// relationship is scoped to a single account/subscription/project.
	// Optional (cross-project relationships may omit it).
	AccountID *string `json:"account_id,omitempty"`

	// Region is the cloud region or location. Optional.
	Region *string `json:"region,omitempty"`

	// ServiceKind is the provider service or namespace grouping. Optional.
	ServiceKind *string `json:"service_kind,omitempty"`

	// SourceNormalizedResourceID is the normalized join key for the source
	// endpoint (for example lowercased ARM ID or AWS source ARN). Optional.
	SourceNormalizedResourceID *string `json:"source_normalized_resource_id,omitempty"`

	// TargetNormalizedResourceID is the normalized join key for the target
	// endpoint (for example lowercased ARM ID or AWS target ARN). Optional.
	TargetNormalizedResourceID *string `json:"target_normalized_resource_id,omitempty"`

	// SourceResourceType is the source endpoint's provider resource type.
	// Optional.
	SourceResourceType *string `json:"source_resource_type,omitempty"`

	// TargetResourceType is the target endpoint's provider resource type.
	// Optional.
	TargetResourceType *string `json:"target_resource_type,omitempty"`

	// SupportState classifies how completely the provider described the
	// relationship ("supported", "partial", or "unsupported"). Optional.
	SupportState *string `json:"support_state,omitempty"`

	// CollectorInstanceID is the collector boundary token. Optional.
	CollectorInstanceID *string `json:"collector_instance_id,omitempty"`

	// Attributes carries every top-level payload key with no named struct
	// field above, untyped and with JSON type fidelity preserved by the custom
	// UnmarshalJSON. Optional: a payload with no unmodeled top-level keys
	// leaves it nil.
	Attributes map[string]any `json:"-"`
}

// relationshipKnownKeys is the set of payload keys owned by named Relationship
// fields.
var relationshipKnownKeys = map[string]struct{}{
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

// relationshipAlias is Relationship without the custom JSON methods, avoiding
// recursion during UnmarshalJSON and MarshalJSON.
type relationshipAlias Relationship

// UnmarshalJSON decodes the named fields normally and captures every remaining
// top-level payload key into Attributes with JSON-native Go types preserved.
func (r *Relationship) UnmarshalJSON(data []byte) error {
	var named relationshipAlias
	if err := json.Unmarshal(data, &named); err != nil {
		return err
	}
	*r = Relationship(named)

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for key := range relationshipKnownKeys {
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
func (r Relationship) MarshalJSON() ([]byte, error) {
	named, err := json.Marshal(relationshipAlias(r))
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
		if _, isKnown := relationshipKnownKeys[key]; isKnown {
			continue
		}
		if _, alreadyNamed := merged[key]; alreadyNamed {
			continue
		}
		merged[key] = value
	}
	return json.Marshal(merged)
}
