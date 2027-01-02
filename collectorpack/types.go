// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import "github.com/eshu-hq/eshu-sdk/collector"

// Pack is one collector-pack/v1 document: a declarative, bounded description
// of how to read an allowlisted HTTPS API and map its records to typed
// factschema facts. Every field carries identical json and yaml tags so YAML
// and JSON spellings of one pack decode to the same value and digest.
type Pack struct {
	APIVersion string     `json:"api_version" yaml:"api_version"`
	Metadata   Metadata   `json:"metadata" yaml:"metadata"`
	Connection Connection `json:"connection" yaml:"connection"`
	Auth       Auth       `json:"auth" yaml:"auth"`
	Limits     Limits     `json:"limits" yaml:"limits"`
	Endpoints  []Endpoint `json:"endpoints" yaml:"endpoints"`
	Mappings   []Mapping  `json:"mappings" yaml:"mappings"`
}

// Metadata names the pack and the collector identity stamped on every fact.
type Metadata struct {
	Name          string `json:"name" yaml:"name"`
	Version       string `json:"version" yaml:"version"`
	SourceSystem  string `json:"source_system" yaml:"source_system"`
	CollectorKind string `json:"collector_kind" yaml:"collector_kind"`
	Description   string `json:"description,omitempty" yaml:"description,omitempty"`
	Owner         string `json:"owner,omitempty" yaml:"owner,omitempty"`
}

// Connection bounds where the pack may send requests. AllowedHosts is an exact
// DNS hostname allowlist validated by transport.NewSSRFPolicy; DefaultHeaders
// carries non-secret literal headers only.
type Connection struct {
	AllowedHosts   []string          `json:"allowed_hosts" yaml:"allowed_hosts"`
	PathPrefix     string            `json:"path_prefix,omitempty" yaml:"path_prefix,omitempty"`
	DefaultHeaders map[string]string `json:"default_headers,omitempty" yaml:"default_headers,omitempty"`
}

// Auth declares how credentials are injected. Every *_env field and every
// Headers value names an environment variable (^[A-Z][A-Z0-9_]{1,63}$); a pack
// never carries a literal secret.
type Auth struct {
	Type         AuthType          `json:"type" yaml:"type"`
	SecretEnv    string            `json:"secret_env,omitempty" yaml:"secret_env,omitempty"`
	UsernameEnv  string            `json:"username_env,omitempty" yaml:"username_env,omitempty"`
	PasswordEnv  string            `json:"password_env,omitempty" yaml:"password_env,omitempty"`
	HeaderName   string            `json:"header_name,omitempty" yaml:"header_name,omitempty"`
	Prefix       string            `json:"prefix,omitempty" yaml:"prefix,omitempty"`
	Headers      map[string]string `json:"headers,omitempty" yaml:"headers,omitempty"`
	TenantHeader *TenantHeader     `json:"tenant_header,omitempty" yaml:"tenant_header,omitempty"`
}

// TenantHeader injects a tenant or organization header (for example Loki's
// X-Scope-OrgID) from exactly one of a runtime config key or an environment
// variable.
type TenantHeader struct {
	HeaderName string `json:"header_name" yaml:"header_name"`
	ConfigKey  string `json:"config_key,omitempty" yaml:"config_key,omitempty"`
	Env        string `json:"env,omitempty" yaml:"env,omitempty"`
	Required   bool   `json:"required,omitempty" yaml:"required,omitempty"`
}

// Limits are the pack's own bounds. Every field is required and must sit
// inside the matching hard cap in limits.go; a pack may lower a cap, never
// raise it.
type Limits struct {
	MaxPages             int   `json:"max_pages" yaml:"max_pages"`
	MaxFacts             int   `json:"max_facts" yaml:"max_facts"`
	MaxResponseBytes     int64 `json:"max_response_bytes" yaml:"max_response_bytes"`
	MaxRetryAfterSeconds int   `json:"max_retry_after_seconds" yaml:"max_retry_after_seconds"`
	MaxFanoutConcurrency int   `json:"max_fanout_concurrency" yaml:"max_fanout_concurrency"`
	MaxEndpoints         int   `json:"max_endpoints" yaml:"max_endpoints"`
}

// Endpoint is one HTTP read: request shape, pagination, item extraction, and
// optional scope cursor, lookup cache, fan-out, and degrade rules.
type Endpoint struct {
	ID          string           `json:"id" yaml:"id"`
	Method      HTTPMethod       `json:"method,omitempty" yaml:"method,omitempty"`
	Path        string           `json:"path" yaml:"path"`
	Format      ResponseFormat   `json:"format,omitempty" yaml:"format,omitempty"`
	Envelope    *EnvelopeSpec    `json:"envelope,omitempty" yaml:"envelope,omitempty"`
	Query       []QueryParam     `json:"query,omitempty" yaml:"query,omitempty"`
	Body        any              `json:"body,omitempty" yaml:"body,omitempty"`
	Pagination  *PaginationSpec  `json:"pagination,omitempty" yaml:"pagination,omitempty"`
	ItemsPath   string           `json:"items_path,omitempty" yaml:"items_path,omitempty"`
	ItemsMode   ItemsMode        `json:"items_mode,omitempty" yaml:"items_mode,omitempty"`
	Unwind      []UnwindStep     `json:"unwind,omitempty" yaml:"unwind,omitempty"`
	ScopeCursor *ScopeCursorSpec `json:"scope_cursor,omitempty" yaml:"scope_cursor,omitempty"`
	LookupCache *LookupCacheSpec `json:"lookup_cache,omitempty" yaml:"lookup_cache,omitempty"`
	Fanout      *FanoutSpec      `json:"fanout,omitempty" yaml:"fanout,omitempty"`
	Degrade     []DegradeRule    `json:"degrade,omitempty" yaml:"degrade,omitempty"`
	MaxRetries  int              `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`
}

// QueryParam is one ordered query parameter. Exactly one of Value or Values is
// set; Values repeats the parameter name once per element.
type QueryParam struct {
	Name   string   `json:"name" yaml:"name"`
	Value  string   `json:"value,omitempty" yaml:"value,omitempty"`
	Values []string `json:"values,omitempty" yaml:"values,omitempty"`
}

// EnvelopeSpec fails a response closed when StatusField does not equal
// SuccessValue or when ErrorField (for example GraphQL "errors") is non-empty.
type EnvelopeSpec struct {
	StatusField  string `json:"status_field,omitempty" yaml:"status_field,omitempty"`
	SuccessValue string `json:"success_value,omitempty" yaml:"success_value,omitempty"`
	ErrorField   string `json:"error_field,omitempty" yaml:"error_field,omitempty"`
}

// PaginationSpec selects one closed pagination mode and its parameters.
type PaginationSpec struct {
	Mode               PaginationMode `json:"mode" yaml:"mode"`
	PageParam          string         `json:"page_param,omitempty" yaml:"page_param,omitempty"`
	StartPage          int            `json:"start_page,omitempty" yaml:"start_page,omitempty"`
	PerPageParam       string         `json:"per_page_param,omitempty" yaml:"per_page_param,omitempty"`
	PageSize           int            `json:"page_size,omitempty" yaml:"page_size,omitempty"`
	OffsetParam        string         `json:"offset_param,omitempty" yaml:"offset_param,omitempty"`
	LimitParam         string         `json:"limit_param,omitempty" yaml:"limit_param,omitempty"`
	MorePath           string         `json:"more_path,omitempty" yaml:"more_path,omitempty"`
	TotalPath          string         `json:"total_path,omitempty" yaml:"total_path,omitempty"`
	CursorParam        string         `json:"cursor_param,omitempty" yaml:"cursor_param,omitempty"`
	CursorBodyPath     string         `json:"cursor_body_path,omitempty" yaml:"cursor_body_path,omitempty"`
	NextCursorPath     string         `json:"next_cursor_path,omitempty" yaml:"next_cursor_path,omitempty"`
	HasMorePath        string         `json:"has_more_path,omitempty" yaml:"has_more_path,omitempty"`
	RequireResultsTrue bool           `json:"require_results_true,omitempty" yaml:"require_results_true,omitempty"`
}

// UnwindStep flattens an array nested inside each item. CarryKeys copies
// parent values (target_key -> parent path) into every child object.
type UnwindStep struct {
	Path      string            `json:"path" yaml:"path"`
	CarryKeys map[string]string `json:"carry_keys,omitempty" yaml:"carry_keys,omitempty"`
}

// ScopeCursorSpec extracts the outgoing watermark from an endpoint's items.
type ScopeCursorSpec struct {
	Field    string         `json:"field" yaml:"field"`
	Strategy CursorStrategy `json:"strategy" yaml:"strategy"`
}

// LookupCacheSpec builds a named key -> value table from an endpoint's items
// for the lookup transform.
type LookupCacheSpec struct {
	Name      string `json:"name" yaml:"name"`
	KeyPath   string `json:"key_path" yaml:"key_path"`
	ValuePath string `json:"value_path" yaml:"value_path"`
}

// FanoutSpec runs the endpoint once per value drawn from exactly one of a
// parent endpoint's items or a runtime config list. Fan-out is one level deep.
type FanoutSpec struct {
	FromEndpoint  string   `json:"from_endpoint,omitempty" yaml:"from_endpoint,omitempty"`
	ItemPath      string   `json:"item_path,omitempty" yaml:"item_path,omitempty"`
	FromConfig    string   `json:"from_config,omitempty" yaml:"from_config,omitempty"`
	Param         string   `json:"param" yaml:"param"`
	Concurrency   int      `json:"concurrency,omitempty" yaml:"concurrency,omitempty"`
	DeadlineRatio *float64 `json:"deadline_ratio,omitempty" yaml:"deadline_ratio,omitempty"`
}

// DegradeRule turns one HTTP status into a warning instead of a failure. A
// matched status is never retried.
type DegradeRule struct {
	Status  int         `json:"status" yaml:"status"`
	Warning WarningKind `json:"warning" yaml:"warning"`
}

// Mapping turns each item of one endpoint into one fact of Kind.
type Mapping struct {
	ID               string                     `json:"id" yaml:"id"`
	Endpoint         string                     `json:"endpoint" yaml:"endpoint"`
	Kind             string                     `json:"kind" yaml:"kind"`
	SchemaVersion    string                     `json:"schema_version,omitempty" yaml:"schema_version,omitempty"`
	SourceConfidence collector.SourceConfidence `json:"source_confidence,omitempty" yaml:"source_confidence,omitempty"`
	When             *Predicate                 `json:"when,omitempty" yaml:"when,omitempty"`
	Identity         IdentitySpec               `json:"identity" yaml:"identity"`
	SourceRefURI     *FieldSpec                 `json:"source_ref_uri,omitempty" yaml:"source_ref_uri,omitempty"`
	Fields           map[string]FieldSpec       `json:"fields" yaml:"fields"`
}

// IdentitySpec derives the fact's StableFactKey.
type IdentitySpec struct {
	Mode      IdentityMode         `json:"mode" yaml:"mode"`
	Namespace string               `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	Fields    map[string]FieldSpec `json:"fields,omitempty" yaml:"fields,omitempty"`
	Parts     []FieldSpec          `json:"parts,omitempty" yaml:"parts,omitempty"`
	Separator string               `json:"separator,omitempty" yaml:"separator,omitempty"`
}

// FieldSpec computes one value from exactly one source (path, literal, config,
// coalesce, concat, or stable_id), then applies the closed transform chain.
type FieldSpec struct {
	Path       string       `json:"path,omitempty" yaml:"path,omitempty"`
	Literal    any          `json:"literal,omitempty" yaml:"literal,omitempty"`
	Config     string       `json:"config,omitempty" yaml:"config,omitempty"`
	Coalesce   []FieldSpec  `json:"coalesce,omitempty" yaml:"coalesce,omitempty"`
	Concat     []FieldSpec  `json:"concat,omitempty" yaml:"concat,omitempty"`
	StableID   *StableIDRef `json:"stable_id,omitempty" yaml:"stable_id,omitempty"`
	Default    any          `json:"default,omitempty" yaml:"default,omitempty"`
	OmitEmpty  bool         `json:"omit_empty,omitempty" yaml:"omit_empty,omitempty"`
	Transforms []Transform  `json:"transforms,omitempty" yaml:"transforms,omitempty"`
}

// StableIDRef computes identity.StableID(Namespace, Fields).
type StableIDRef struct {
	Namespace string               `json:"namespace" yaml:"namespace"`
	Fields    map[string]FieldSpec `json:"fields" yaml:"fields"`
}

// Transform is one step of the closed transform pipeline.
type Transform struct {
	Op        TransformOp `json:"op" yaml:"op"`
	Arg       string      `json:"arg,omitempty" yaml:"arg,omitempty"`
	Namespace string      `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	Keys      []string    `json:"keys,omitempty" yaml:"keys,omitempty"`
	Cache     string      `json:"cache,omitempty" yaml:"cache,omitempty"`
}

// Predicate is a three-valued (true, false, unknown) filter. A mapping emits
// only when its predicate is true; false and unknown both suppress.
type Predicate struct {
	Op     PredicateOp `json:"op" yaml:"op"`
	Left   *FieldSpec  `json:"left,omitempty" yaml:"left,omitempty"`
	Right  *FieldSpec  `json:"right,omitempty" yaml:"right,omitempty"`
	Values []string    `json:"values,omitempty" yaml:"values,omitempty"`
	Of     []Predicate `json:"of,omitempty" yaml:"of,omitempty"`
}
