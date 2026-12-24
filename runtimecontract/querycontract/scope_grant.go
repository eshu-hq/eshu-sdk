// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"sort"
	"strconv"
	"strings"
)

// SHAPE-A scoped-token authorization primitives for the graph-backed infra
// read routes. These convert a scoped token's granted repository and
// ingestion-scope ids into a NornicDB-safe pattern-predicate disjunction
// that admits a graph node when it is connected, in a fixed direction, to a
// granted repository through an inline-map pattern term — one term per
// grant. A pattern used directly as a boolean predicate with an inline-map
// property term is correct on both NornicDB and Neo4j. The trade-off is
// O(grant) fan-out: the grant array expands into one inline-map term per
// grant.

// ScopeHopDirection selects the relationship arrow used by
// ScopeGrantInlineMapDisjunction relative to the bound alias.
type ScopeHopDirection int

const (
	// ScopeHopInbound builds `(alias)<-[:relType]-(:targetLabel
	// {targetProp:$g})`: the target node points at the bound alias.
	ScopeHopInbound ScopeHopDirection = iota
	// ScopeHopOutbound builds `(alias)-[:relType]->(:targetLabel
	// {targetProp:$g})`: the bound alias points at the target node.
	ScopeHopOutbound
)

// MaxScopeGrantInlineTerms caps the O(grant) inline-map OR-chain fan-out.
// Past this many grants, ScopeGrantInlineScalars truncates the inline-map
// terms and reports capped=true. This degradation is FAIL-CLOSED: the
// composed predicates always OR the truncated disjunction together with the
// flat `alias.repo_id IN $allowed_repository_ids` array disjuncts, which
// admit all direct-ownership grants in O(1) regardless of the cap.
const MaxScopeGrantInlineTerms = 128

// ScopeGrantInlineParamPrefix names the per-grant scalar params bound by
// BindScopeGrantInlineScalars (keys scope_grant_0 .. scope_grant_{n-1}).
const ScopeGrantInlineParamPrefix = "scope_grant_"

// ScopeGrantInlineScalars returns the deduplicated, deterministically
// ordered union of granted repository and ingestion-scope ids used to
// build SHAPE-A inline-map disjunctions, truncated to
// MaxScopeGrantInlineTerms. Empty ids are dropped. capped reports whether
// truncation dropped grants. The predicate builder and the param binder
// MUST use the SAME returned slice.
func ScopeGrantInlineScalars(repositoryIDs, scopeIDs []string) (scalars []string, capped bool) {
	seen := make(map[string]struct{}, len(repositoryIDs)+len(scopeIDs))
	union := make([]string, 0, len(repositoryIDs)+len(scopeIDs))
	for _, id := range repositoryIDs {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		union = append(union, id)
	}
	for _, id := range scopeIDs {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		union = append(union, id)
	}
	sort.Strings(union)
	if len(union) > MaxScopeGrantInlineTerms {
		return union[:MaxScopeGrantInlineTerms], true
	}
	return union, false
}

// ScopeGrantInlineMapDisjunction builds a pattern-predicate OR-chain that
// admits the bound alias when it is connected — in direction via relType —
// to a targetLabel node whose targetProp equals one of the granted ids. It
// returns the empty string when scalars is empty. Bind the referenced
// params with BindScopeGrantInlineScalars using the SAME scalars slice.
// relType, targetLabel, and targetProp are fixed, code-owned identifiers
// (never request input); grant values flow only through bound parameters.
func ScopeGrantInlineMapDisjunction(
	alias string,
	direction ScopeHopDirection,
	relType, targetLabel, targetProp string,
	scalars []string,
) string {
	if len(scalars) == 0 {
		return ""
	}
	left, right := "<-[:", "]-"
	if direction == ScopeHopOutbound {
		left, right = "-[:", "]->"
	}
	terms := make([]string, 0, len(scalars))
	for i := range scalars {
		param := "$" + ScopeGrantInlineParamPrefix + strconv.Itoa(i)
		terms = append(terms, "("+alias+")"+left+relType+right+"(:"+targetLabel+" {"+targetProp+":"+param+"})")
	}
	return "(" + strings.Join(terms, " OR ") + ")"
}

// BindScopeGrantInlineScalars binds scope_grant_<i> = scalars[i] into
// params, matching the keys ScopeGrantInlineMapDisjunction references. It
// is a no-op for empty scalars; re-binding the same keys is idempotent.
func BindScopeGrantInlineScalars(params map[string]any, scalars []string) {
	for i, value := range scalars {
		params[ScopeGrantInlineParamPrefix+strconv.Itoa(i)] = value
	}
}

// ScopeGrantInlineScalars returns the capped SHAPE-A inline-map scalar set
// for a scoped access filter. Shared/admin/local callers (unscoped) get an
// empty slice. Callers discard the capped bool: capping only truncates the
// inline-map admission families, which is fail-closed (missing rows, never
// extra) while direct-ownership admission still applies.
func (f RepositoryAccessFilter) ScopeGrantInlineScalars() (scalars []string, capped bool) {
	if !f.Scoped() {
		return nil, false
	}
	return ScopeGrantInlineScalars(f.AllowedRepositoryIDs, f.AllowedScopeIDs)
}

// GrantInlineCapExceeded reports whether this filter's grant set overflows
// MaxScopeGrantInlineTerms, so a handler can emit one operator signal per
// degraded read. It shares ScopeGrantInlineScalars' truncation rule by
// calling it rather than recomputing the comparison.
func (f RepositoryAccessFilter) GrantInlineCapExceeded() bool {
	_, capped := f.ScopeGrantInlineScalars()
	return capped
}

// WorkloadScopePredicate bounds a Workload node alias to a scoped token's
// granted repositories. It is a fail-closed disjunction of direct ownership
// (the workload's materialized repo_id is granted) and SHAPE-A DEFINES
// admission (a granted Repository DEFINES the workload, covering
// name-collision workloads that materialize only one repo_id). Callers MUST
// bind the scope_grant_* scalars with BindScopeGrantInlineScalars.
func WorkloadScopePredicate(alias string, access RepositoryAccessFilter) string {
	scalars, _ := access.ScopeGrantInlineScalars()
	disjuncts := []string{
		alias + ".repo_id IN $allowed_repository_ids",
		alias + ".repo_id IN $allowed_scope_ids",
	}
	if defines := ScopeGrantInlineMapDisjunction(alias, ScopeHopInbound, "DEFINES", "Repository", "id", scalars); defines != "" {
		disjuncts = append(disjuncts, defines)
	}
	return "(" + strings.Join(disjuncts, " OR ") + ")"
}
