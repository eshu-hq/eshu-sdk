// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import "fmt"

// TruthLevel describes how directly evidence supports an answer.
type TruthLevel string

// Truth levels form the ordered evidence-authority scale.
const (
	// TruthLevelExact means authoritative evidence directly supports the answer.
	TruthLevelExact TruthLevel = "exact"
	// TruthLevelDerived means the answer is computed from indexed state.
	TruthLevelDerived TruthLevel = "derived"
	// TruthLevelPartial means a bounded read stopped at its work budget
	// before it could prove the answer complete. The rows returned are a
	// true prefix of the exact answer in order, the response carries a
	// resume cursor, and truncated is true. It ranks between derived and
	// fallback.
	TruthLevelPartial TruthLevel = "partial"
	// TruthLevelFallback means the answer is exploratory, not authoritative.
	TruthLevelFallback TruthLevel = "fallback"
)

// TruthBasis names the evidence source used to produce an answer.
type TruthBasis string

// Truth bases identify the evidence source used for an answer.
const (
	// TruthBasisAuthoritativeGraph identifies canonical graph evidence.
	TruthBasisAuthoritativeGraph TruthBasis = "authoritative_graph"
	// TruthBasisSemanticFacts identifies durable semantic facts.
	TruthBasisSemanticFacts TruthBasis = "semantic_facts"
	// TruthBasisContentIndex identifies content-index evidence.
	TruthBasisContentIndex TruthBasis = "content_index"
	// TruthBasisHybrid identifies a hybrid of graph and content evidence.
	TruthBasisHybrid TruthBasis = "hybrid"
	// TruthBasisRuntimeState identifies live runtime state.
	TruthBasisRuntimeState TruthBasis = "runtime_state"
	// TruthBasisNoBackendRead identifies a page produced without reading any
	// backend at all — the empty page a scoped caller whose grant admits no
	// repository receives, answered from the grant alone. Its truth level is
	// fixed at TruthLevelFallback: nothing was read, so nothing can be exact
	// or derived.
	TruthBasisNoBackendRead TruthBasis = "no_backend_read"
)

// FreshnessState reports whether the evidence is current and available.
type FreshnessState string

// Freshness states describe current evidence availability.
const (
	// FreshnessFresh means the served evidence is current.
	FreshnessFresh FreshnessState = "fresh"
	// FreshnessStale means the served evidence lags the current state.
	FreshnessStale FreshnessState = "stale"
	// FreshnessBuilding means the evidence is still being built.
	FreshnessBuilding FreshnessState = "building"
	// FreshnessUnavailable means no evidence is available.
	FreshnessUnavailable FreshnessState = "unavailable"
)

// TruthFreshness carries the freshness state and a proven cause when known.
type TruthFreshness struct {
	State      FreshnessState `json:"state"`
	ObservedAt string         `json:"observed_at,omitempty"`
	Detail     string         `json:"detail,omitempty"`
	// Cause names WHY the answer is not fresh, drawn from the closed
	// FreshnessCause enumeration. It is set only when a handler holds the
	// evidence for the cause and is left empty otherwise; handlers MUST NOT
	// guess. Attach it through WithFreshnessCause.
	Cause FreshnessCause `json:"cause,omitempty"`
	// NextCheck is the bounded follow-up call that drills into Cause. It is
	// populated alongside Cause by WithFreshnessCause and nil when no cause
	// is set.
	NextCheck *FreshnessNextCheck `json:"next_check,omitempty"`
}

// TruthEnvelope carries query capability, evidence, and freshness metadata.
type TruthEnvelope struct {
	Level      TruthLevel     `json:"level"`
	Capability string         `json:"capability,omitempty"`
	Profile    QueryProfile   `json:"profile,omitempty"`
	Basis      TruthBasis     `json:"basis,omitempty"`
	Backend    GraphBackend   `json:"backend,omitempty"`
	Freshness  TruthFreshness `json:"freshness"`
	Reason     string         `json:"reason,omitempty"`
	// Truncated is true when the answer is a page of the rows the route held
	// and the rest can be read by paging. It is absent on the wire when
	// false, so a response that returned every row keeps its existing bytes.
	Truncated bool `json:"truncated,omitempty"`
	// Omissions lists the response sections a route withheld or reduced, so
	// a partial answer never reads as a complete one. Empty (and absent on
	// the wire) when the response carries every section in full.
	Omissions []TruthOmission `json:"omissions,omitempty"`
}

// TruthOmission names one response section the route did not return in full.
// Detail is "handles" when the section's rows were projected to their
// identity keys, "omitted" when the section key is absent, and
// "response_byte_budget" when the response budget dropped rows from the end
// of the section; Total is the row count the route held before the cut.
type TruthOmission struct {
	Section string `json:"section"`
	Detail  string `json:"detail"`
	Total   int    `json:"total"`
}

// ErrorProfiles names the active and minimum required profiles.
type ErrorProfiles struct {
	Current  QueryProfile `json:"current,omitempty"`
	Required QueryProfile `json:"required,omitempty"`
}

// ErrorCode is a stable machine-readable query error code.
type ErrorCode string

// Error codes form the stable machine-readable query error vocabulary.
const (
	// ErrorCodeUnsupportedCapability reports a profile-incompatible capability.
	ErrorCodeUnsupportedCapability ErrorCode = "unsupported_capability"
	// ErrorCodeAmbiguous reports an ambiguous selector.
	ErrorCodeAmbiguous ErrorCode = "ambiguous"
	// ErrorCodeUnauthenticated reports a missing or rejected credential.
	ErrorCodeUnauthenticated ErrorCode = "unauthenticated"
	// ErrorCodeInvalidArgument reports a malformed request.
	ErrorCodeInvalidArgument ErrorCode = "invalid_argument"
	// ErrorCodeNotFound reports a missing resource.
	ErrorCodeNotFound ErrorCode = "not_found"
	// ErrorCodePermissionDenied reports an authorization denial.
	ErrorCodePermissionDenied ErrorCode = "permission_denied"
	// ErrorCodeBackendUnavailable reports an unavailable backend.
	ErrorCodeBackendUnavailable ErrorCode = "backend_unavailable"
	// ErrorCodeBackendTimeout reports a backend read that ran out of time.
	ErrorCodeBackendTimeout ErrorCode = "backend_timeout"
	// ErrorCodeIndexBuilding reports an index that is still building.
	ErrorCodeIndexBuilding ErrorCode = "index_building"
	// ErrorCodeScopeNotFound reports a missing ingestion scope.
	ErrorCodeScopeNotFound ErrorCode = "scope_not_found"
	// ErrorCodeServiceNotFound reports a missing service.
	ErrorCodeServiceNotFound ErrorCode = "service_not_found"
	// ErrorCodeCapabilityDegraded reports a degraded capability.
	ErrorCodeCapabilityDegraded ErrorCode = "capability_degraded"
	// ErrorCodeOverloaded reports an overloaded service.
	ErrorCodeOverloaded ErrorCode = "overloaded"
	// ErrorCodeInternalError reports an internal failure.
	ErrorCodeInternalError ErrorCode = "internal_error"
	// ErrorCodeReadModelUnavailable reports an unavailable documentation
	// read model.
	ErrorCodeReadModelUnavailable ErrorCode = "documentation_read_model_unavailable"
	// ErrorCodeComponentRegistryUnavailable reports an unavailable component
	// registry.
	ErrorCodeComponentRegistryUnavailable ErrorCode = "component_registry_unavailable"
)

// ErrorEnvelope carries a stable query error and optional profile detail.
type ErrorEnvelope struct {
	Code          ErrorCode      `json:"code"`
	Message       string         `json:"message"`
	Capability    string         `json:"capability,omitempty"`
	CorrelationID string         `json:"correlation_id,omitempty"`
	Profiles      *ErrorProfiles `json:"profiles,omitempty"`
	Details       map[string]any `json:"details,omitempty"`

	// retryable marks an envelope for a verdict marked transient (set per
	// verdict, not derived from the status code). WriteErrorEnvelope sets
	// Retry-After only for a marked 503, so a permanent 503
	// backend_unavailable (an unconfigured graph backend) never tells a
	// client to retry. It is unexported, so it is never serialized and only
	// this package sets it.
	retryable bool
}

// Retryable reports whether e is a verdict marked transient: the marker
// WriteErrorEnvelope reads to set Retry-After on a 503. A nil envelope, a
// hand-built one, and a permanent verdict report false.
func (e *ErrorEnvelope) Retryable() bool {
	return e != nil && e.retryable
}

// ResponseEnvelope is the negotiated query response wire contract.
type ResponseEnvelope struct {
	Data  any            `json:"data"`
	Truth *TruthEnvelope `json:"truth"`
	Error *ErrorEnvelope `json:"error"`
}

// AnswerTruthClass is the prompt-facing classification of an answer's truth.
// It folds TruthLevel and TruthBasis into a single label so prompt surfaces
// can choose presentation and caution without re-implementing the capability
// matrix. It is derived entirely from an existing TruthEnvelope.
type AnswerTruthClass string

const (
	// AnswerTruthDeterministic marks authoritative graph truth: an exact
	// TruthLevel with an authoritative_graph basis. Safe to present as fact.
	AnswerTruthDeterministic AnswerTruthClass = "deterministic"
	// AnswerTruthDerived marks a deterministic result computed from indexed
	// entities, content, or relational state.
	AnswerTruthDerived AnswerTruthClass = "derived"
	// AnswerTruthFallback marks an exploratory result that is useful but not
	// authoritative for the capability.
	AnswerTruthFallback AnswerTruthClass = "fallback"
	// AnswerTruthSemanticObservation marks durable semantic truth from facts
	// (an exact TruthLevel with a semantic_facts basis).
	AnswerTruthSemanticObservation AnswerTruthClass = "semantic_observation"
	// AnswerTruthCodeHint marks a content-index or search signal: a hint, not
	// a verified relationship.
	AnswerTruthCodeHint AnswerTruthClass = "code_hint"
	// AnswerTruthUnsupported marks an answer with no truth to classify,
	// built from an ErrorEnvelope or missing required evidence.
	AnswerTruthUnsupported AnswerTruthClass = "unsupported"
)

// BuildTruthEnvelope builds truth metadata from the registered capability
// ceiling. It panics when capability is missing from the capability matrix,
// so a route can never serve unregistered truth.
func BuildTruthEnvelope(profile QueryProfile, capability string, basis TruthBasis, reason string) *TruthEnvelope {
	if _, ok := CapabilitySupportFor(capability); !ok {
		panic(fmt.Sprintf("query capability %q missing from capability matrix", capability))
	}
	basis = normalizeTruthBasis(profile, basis)
	maxLevel := maxTruthLevel(capability, profile)
	level := basisLevel(basis)
	if maxLevel != nil {
		level = MinTruthLevel(level, *maxLevel)
	}
	return &TruthEnvelope{
		Level:      level,
		Capability: capability,
		Profile:    profile,
		Basis:      basis,
		Freshness:  TruthFreshness{State: FreshnessFresh},
		Reason:     reason,
	}
}

func basisLevel(basis TruthBasis) TruthLevel {
	switch basis {
	case TruthBasisAuthoritativeGraph, TruthBasisSemanticFacts, TruthBasisRuntimeState:
		return TruthLevelExact
	case TruthBasisContentIndex, TruthBasisHybrid:
		return TruthLevelDerived
	case TruthBasisNoBackendRead:
		return TruthLevelFallback
	default:
		return TruthLevelFallback
	}
}

// MinTruthLevel returns the lower-authority truth level. An unrecognized
// value ranks below the closed known vocabulary so callers cannot overstate
// truth.
func MinTruthLevel(a, b TruthLevel) TruthLevel {
	rank := map[TruthLevel]int{TruthLevelExact: 4, TruthLevelDerived: 3, TruthLevelPartial: 2, TruthLevelFallback: 1}
	if rank[a] <= rank[b] {
		return a
	}
	return b
}

func normalizeTruthBasis(profile QueryProfile, basis TruthBasis) TruthBasis {
	if profile == ProfileLocalLightweight && basis == TruthBasisAuthoritativeGraph {
		return TruthBasisHybrid
	}
	return basis
}

// NoBackendReadSourceBackend is the source_backend value a route reports on
// the empty page a scoped caller with no repository grants gets. It is the
// wire spelling of TruthBasisNoBackendRead and matches it exactly.
const NoBackendReadSourceBackend = "no_backend_read"

// ReasonEmptyGrantNoBackendRead describes the empty page a scoped caller
// with no repository grants gets. It does NOT hide the grantless case from
// the caller: this string is serialized in the truth envelope's reason, so a
// grantless caller can tell its empty page from a granted search that
// matched nothing. What stays unprobeable is the INDEX: neither answer says
// whether any repository, entity or row exists, because no backend was read.
const ReasonEmptyGrantNoBackendRead = "the caller's grant admits no repository, so no backend was read"
