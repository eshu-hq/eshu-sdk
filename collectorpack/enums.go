// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import "slices"

// AuthType selects how credentials are injected into every request.
type AuthType string

// Closed auth types.
const (
	AuthNone    AuthType = "none"
	AuthBearer  AuthType = "bearer"
	AuthBasic   AuthType = "basic"
	AuthHeader  AuthType = "header"
	AuthHeaders AuthType = "headers"
)

// HTTPMethod is GET (the default) or POST with a JSON body.
type HTTPMethod string

// Closed HTTP methods.
const (
	MethodGet  HTTPMethod = "GET"
	MethodPost HTTPMethod = "POST"
)

// ResponseFormat is the response body encoding.
type ResponseFormat string

// Closed response formats.
const (
	FormatJSON ResponseFormat = "json"
	FormatYAML ResponseFormat = "yaml"
)

// ItemsMode selects how items are read from the value at items_path.
type ItemsMode string

// Closed items modes.
const (
	ItemsArray      ItemsMode = "array"
	ItemsMapEntries ItemsMode = "map_entries"
	ItemsSingle     ItemsMode = "single"
)

// PaginationMode is one closed pagination strategy.
type PaginationMode string

// Closed pagination modes.
const (
	PaginationNone     PaginationMode = "none"
	PaginationPage     PaginationMode = "page"
	PaginationOffset   PaginationMode = "offset"
	PaginationCursor   PaginationMode = "cursor"
	PaginationNextLink PaginationMode = "next_link"
)

// CursorStrategy selects how a scope cursor folds item values.
type CursorStrategy string

// Closed scope cursor strategies.
const (
	CursorMaxRFC3339 CursorStrategy = "max_rfc3339"
	CursorMaxLex     CursorStrategy = "max_lex"
	CursorLastValue  CursorStrategy = "last_value"
)

// WarningKind is a bounded, low-cardinality warning class.
type WarningKind string

// Degrade warning kinds, usable in a pack's degrade rules.
const (
	WarningPermissionHidden WarningKind = "permission_hidden"
	WarningUnsupported      WarningKind = "unsupported"
	WarningNotFound         WarningKind = "not_found"
	WarningPartialCoverage  WarningKind = "partial_coverage"
	WarningRateLimited      WarningKind = "rate_limited"
)

// Engine warning kinds, emitted only by the execution engine.
const (
	WarningDuplicateCursorLoop WarningKind = "duplicate_cursor_loop"
	WarningCrossOriginLink     WarningKind = "cross_origin_link"
	WarningDeadlineCutoff      WarningKind = "deadline_cutoff"
	WarningUnsafePathID        WarningKind = "unsafe_path_id"
	WarningMaxPagesReached     WarningKind = "max_pages_reached"
)

// IdentityMode selects how a mapping derives StableFactKey.
type IdentityMode string

// Closed identity modes.
const (
	IdentityStableID IdentityMode = "stable_id"
	IdentitySHA256   IdentityMode = "sha256"
	IdentityTemplate IdentityMode = "template"
)

// TransformOp is one closed transform operator. There is no user-supplied
// regex, script, or expression language.
type TransformOp string

// Closed transform operators.
const (
	OpLower         TransformOp = "lower"
	OpUpper         TransformOp = "upper"
	OpTrim          TransformOp = "trim"
	OpTrimPrefix    TransformOp = "trim_prefix"
	OpTrimSuffix    TransformOp = "trim_suffix"
	OpStripScheme   TransformOp = "strip_scheme"
	OpStripPort     TransformOp = "strip_port"
	OpSlug          TransformOp = "slug"
	OpSplitFirst    TransformOp = "split_first"
	OpStableID      TransformOp = "stable_id"
	OpSHA256        TransformOp = "sha256"
	OpSortedKeys    TransformOp = "sorted_keys"
	OpSanitizeURL   TransformOp = "sanitize_url"
	OpStripURLQuery TransformOp = "strip_url_query"
	OpScrubPII      TransformOp = "scrub_pii"
	OpDropKeys      TransformOp = "drop_keys"
	OpLookup        TransformOp = "lookup"
	OpToString      TransformOp = "to_string"
	OpCount         TransformOp = "count"
)

// PredicateOp is one closed predicate operator.
type PredicateOp string

// Closed predicate operators.
const (
	PredEquals    PredicateOp = "equals"
	PredNotEquals PredicateOp = "not_equals"
	PredIn        PredicateOp = "in"
	PredExists    PredicateOp = "exists"
	PredNotExists PredicateOp = "not_exists"
	PredIsTrue    PredicateOp = "is_true"
	PredIsFalse   PredicateOp = "is_false"
	PredAllOf     PredicateOp = "all_of"
	PredAnyOf     PredicateOp = "any_of"
	PredNot       PredicateOp = "not"
)

var (
	authTypes       = []AuthType{AuthNone, AuthBearer, AuthBasic, AuthHeader, AuthHeaders}
	httpMethods     = []HTTPMethod{MethodGet, MethodPost}
	responseFormats = []ResponseFormat{FormatJSON, FormatYAML}
	itemsModes      = []ItemsMode{ItemsArray, ItemsMapEntries, ItemsSingle}
	paginationModes = []PaginationMode{
		PaginationNone, PaginationPage, PaginationOffset, PaginationCursor, PaginationNextLink,
	}
	cursorStrategies = []CursorStrategy{CursorMaxRFC3339, CursorMaxLex, CursorLastValue}
	degradeWarnings  = []WarningKind{
		WarningPermissionHidden, WarningUnsupported, WarningNotFound, WarningPartialCoverage, WarningRateLimited,
	}
	engineWarnings = []WarningKind{
		WarningDuplicateCursorLoop, WarningCrossOriginLink, WarningDeadlineCutoff, WarningUnsafePathID,
		WarningMaxPagesReached,
	}
	identityModes = []IdentityMode{IdentityStableID, IdentitySHA256, IdentityTemplate}
	transformOps  = []TransformOp{
		OpLower, OpUpper, OpTrim, OpTrimPrefix, OpTrimSuffix, OpStripScheme, OpStripPort, OpSlug,
		OpSplitFirst, OpStableID, OpSHA256, OpSortedKeys, OpSanitizeURL, OpStripURLQuery, OpScrubPII,
		OpDropKeys, OpLookup, OpToString, OpCount,
	}
	predicateOps = []PredicateOp{
		PredEquals, PredNotEquals, PredIn, PredExists, PredNotExists, PredIsTrue, PredIsFalse,
		PredAllOf, PredAnyOf, PredNot,
	}
)

// Valid reports whether t is a closed auth type.
func (t AuthType) Valid() bool { return slices.Contains(authTypes, t) }

// Valid reports whether m is a closed HTTP method.
func (m HTTPMethod) Valid() bool { return slices.Contains(httpMethods, m) }

// Valid reports whether f is a closed response format.
func (f ResponseFormat) Valid() bool { return slices.Contains(responseFormats, f) }

// Valid reports whether m is a closed items mode.
func (m ItemsMode) Valid() bool { return slices.Contains(itemsModes, m) }

// Valid reports whether m is a closed pagination mode.
func (m PaginationMode) Valid() bool { return slices.Contains(paginationModes, m) }

// Valid reports whether s is a closed scope cursor strategy.
func (s CursorStrategy) Valid() bool { return slices.Contains(cursorStrategies, s) }

// Valid reports whether k is any closed warning kind (degrade or engine).
func (k WarningKind) Valid() bool {
	return slices.Contains(degradeWarnings, k) || slices.Contains(engineWarnings, k)
}

// Degradable reports whether k may appear in a pack degrade rule.
func (k WarningKind) Degradable() bool { return slices.Contains(degradeWarnings, k) }

// Valid reports whether m is a closed identity mode.
func (m IdentityMode) Valid() bool { return slices.Contains(identityModes, m) }

// Valid reports whether op is a closed transform operator.
func (op TransformOp) Valid() bool { return slices.Contains(transformOps, op) }

// Valid reports whether op is a closed predicate operator.
func (op PredicateOp) Valid() bool { return slices.Contains(predicateOps, op) }

// TransformOps returns the closed transform operator set in canonical order.
func TransformOps() []TransformOp { return slices.Clone(transformOps) }

// PredicateOps returns the closed predicate operator set in canonical order.
func PredicateOps() []PredicateOp { return slices.Clone(predicateOps) }

// DegradeWarnings returns the warning kinds a degrade rule may name.
func DegradeWarnings() []WarningKind { return slices.Clone(degradeWarnings) }

// WarningKinds returns every closed warning kind, degrade kinds first.
func WarningKinds() []WarningKind { return slices.Concat(degradeWarnings, engineWarnings) }
