// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import "errors"

// Kind selects the schema family a type name is looked up in.
type Kind string

const (
	// KindResource selects resource_schemas.
	KindResource Kind = "resource"
	// KindDataSource selects data_source_schemas.
	KindDataSource Kind = "data_source"
)

func (k Kind) valid() bool { return k == KindResource || k == KindDataSource }

// ResolutionMode reports how a ResolvedSchema was produced.
type ResolutionMode string

const (
	// ResolutionExact means the requested major is bundled and holds the type;
	// the schema comes from that major only.
	ResolutionExact ResolutionMode = "exact"
	// ResolutionUnionFallback means no major was requested, the requested
	// major is not bundled, or no provider was named; the schema is the union
	// of every bundled major that holds the type.
	ResolutionUnionFallback ResolutionMode = "union_fallback"
	// ResolutionNotFound means no schema matched; Reason says why.
	ResolutionNotFound ResolutionMode = "not_found"
)

// NotFoundReason explains a ResolutionNotFound result.
type NotFoundReason string

const (
	// NotFoundProviderNotBundled means the named provider has no bundle.
	NotFoundProviderNotBundled NotFoundReason = "provider_not_bundled"
	// NotFoundTypeNotInProvider means no bundled major of the provider (or,
	// with no provider named, no bundled provider) holds the type.
	NotFoundTypeNotInProvider NotFoundReason = "type_not_in_provider"
	// NotFoundTypeAbsentInRequestedMajor means the requested major is bundled
	// but does not hold the type. Sibling majors are never consulted.
	NotFoundTypeAbsentInRequestedMajor NotFoundReason = "type_absent_in_requested_major"
)

var (
	// ErrInvalidProviderSource reports a malformed provider source address.
	ErrInvalidProviderSource = errors.New("invalid terraform provider source")
	// ErrAmbiguousProviderSource reports a bare provider type that more than
	// one bundled non-hashicorp namespace provides.
	ErrAmbiguousProviderSource = errors.New("ambiguous terraform provider source")
	// ErrInvalidKind reports a Kind other than KindResource or KindDataSource.
	ErrInvalidKind = errors.New("invalid terraform schema kind")
	// ErrInvalidMajorVersion reports a negative major version.
	ErrInvalidMajorVersion = errors.New("invalid terraform provider major version")
)

// AttributeSchema is one attribute of a block or nested type.
type AttributeSchema struct {
	// Type is the Terraform type expression as decoded from JSON: a string
	// such as "string", or a nested []any such as ["map","string"]. It is nil
	// for an attribute that uses NestedType.
	Type any `json:"type,omitempty"`
	// NestedType is the protocol-6 nested attribute type, if any.
	NestedType *NestedTypeSchema `json:"nested_type,omitempty"`
	// Sensitive is the provider's sensitive flag on this attribute.
	Sensitive bool `json:"sensitive,omitempty"`
	// WriteOnly is the provider's write_only flag on this attribute.
	WriteOnly bool `json:"write_only,omitempty"`
	// ContainsSensitive is true when any attribute nested under NestedType is
	// sensitive.
	ContainsSensitive bool `json:"contains_sensitive,omitempty"`
	// ContainsWriteOnly is true when any attribute nested under NestedType is
	// write-only.
	ContainsWriteOnly bool `json:"contains_write_only,omitempty"`
	// TypeConflict is set by union resolution when bundled majors disagree on
	// Type or NestedType nesting mode; the highest major's shape is kept.
	TypeConflict bool `json:"type_conflict,omitempty"`
}

// redacted reports whether the attribute or anything nested in it is
// sensitive or write-only.
func (a AttributeSchema) redacted() bool {
	return a.Sensitive || a.WriteOnly || a.ContainsSensitive || a.ContainsWriteOnly
}

// NestedTypeSchema is a protocol-6 nested attribute type.
type NestedTypeSchema struct {
	NestingMode string                     `json:"nesting_mode,omitempty"`
	Attributes  map[string]AttributeSchema `json:"attributes,omitempty"`
}

// BlockSchema is a configuration block. NestingMode is set on nested blocks
// reached through BlockTypes; the root block of a resource leaves it empty.
type BlockSchema struct {
	NestingMode string                     `json:"nesting_mode,omitempty"`
	Attributes  map[string]AttributeSchema `json:"attributes,omitempty"`
	BlockTypes  map[string]BlockTypeSchema `json:"block_types,omitempty"`
	// ContainsSensitive is true when any attribute in this block, its nested
	// types or its nested blocks is sensitive.
	ContainsSensitive bool `json:"contains_sensitive,omitempty"`
	// ContainsWriteOnly is the write-only counterpart of ContainsSensitive.
	ContainsWriteOnly bool `json:"contains_write_only,omitempty"`
}

// BlockTypeSchema is a nested block with its nesting mode.
type BlockTypeSchema struct {
	NestingMode string      `json:"nesting_mode,omitempty"`
	Block       BlockSchema `json:"block"`
}

// ResolvedSchema is the answer to one Registry lookup. Every map and slice is
// a fresh copy the caller owns.
type ResolvedSchema struct {
	Mode   ResolutionMode `json:"mode"`
	Reason NotFoundReason `json:"reason,omitempty"`
	// ProviderSource is the canonical source of the provider that answered,
	// or of the provider that was asked when nothing matched.
	ProviderSource string `json:"provider_source,omitempty"`
	// AliasedFrom is the canonical source an alias rewrote, if any.
	AliasedFrom    string `json:"aliased_from,omitempty"`
	Kind           Kind   `json:"kind"`
	TypeName       string `json:"type_name"`
	RequestedMajor int    `json:"requested_major"`
	// MatchedMajors lists, ascending, the bundled majors that contributed.
	MatchedMajors []int `json:"matched_majors,omitempty"`
	// MatchedVersions are the bundle versions, parallel to MatchedMajors.
	MatchedVersions []string    `json:"matched_versions,omitempty"`
	Block           BlockSchema `json:"block"`
	// Attributes are the top-level attributes plus those of a nested
	// "metadata" identity block (top-level names win on collision).
	Attributes map[string]AttributeSchema `json:"attributes,omitempty"`
	// SensitivePaths are the sorted dotted paths of sensitive attributes.
	SensitivePaths []string `json:"sensitive_paths,omitempty"`
	// WriteOnlyPaths are the sorted dotted paths of write-only attributes.
	WriteOnlyPaths []string `json:"write_only_paths,omitempty"`
	// IdentityKeys are the inferred stable identity attributes, never
	// sensitive or write-only.
	IdentityKeys []string `json:"identity_keys,omitempty"`
}

// ProviderSchemaInfo is one loaded schema document, flattened for callers that
// work per file rather than through a Registry.
type ProviderSchemaInfo struct {
	// ProviderKey is the first provider_schemas key in sorted order.
	ProviderKey string
	// ProviderName is the type segment of ProviderKey.
	ProviderName string
	// ProviderKeys lists every provider_schemas key, sorted.
	ProviderKeys []string
	// FormatVersion is the document format_version, or "unknown".
	FormatVersion string
	// ResourceTypes maps resource type to its identity-merged attributes
	// across every provider in the document.
	ResourceTypes map[string]map[string]AttributeSchema
	// DataSourceTypes maps data-source type to its identity-merged attributes.
	DataSourceTypes map[string]map[string]AttributeSchema
	// ProviderResourceTypes keys ResourceTypes by provider key.
	ProviderResourceTypes map[string]map[string]map[string]AttributeSchema
	// ProviderDataSourceTypes keys DataSourceTypes by provider key.
	ProviderDataSourceTypes map[string]map[string]map[string]AttributeSchema
}

// ResourceCount returns the number of resource types; zero for nil.
func (p *ProviderSchemaInfo) ResourceCount() int {
	if p == nil {
		return 0
	}
	return len(p.ResourceTypes)
}

// DataSourceCount returns the number of data-source types; zero for nil.
func (p *ProviderSchemaInfo) DataSourceCount() int {
	if p == nil {
		return 0
	}
	return len(p.DataSourceTypes)
}
