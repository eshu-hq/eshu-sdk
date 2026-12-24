// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/scope"
)

func TestRepositoryAccessFilter(t *testing.T) {
	unscoped := RepositoryAccessFilter{AllScopes: true}
	if unscoped.Scoped() || unscoped.Empty() || !unscoped.AllowsRepositoryID("r1") || !unscoped.AllowsCanonicalRepositoryID("r1") {
		t.Error("unscoped filter mismatch")
	}
	if unscoped.AllowsDirectScopeID("s1") || unscoped.GrantedRepositoryIDs() != nil || unscoped.RepositorySearchIDs() != nil {
		t.Error("unscoped grants must be nil/false")
	}
	if unscoped.GraphPredicate("n") != "" || unscoped.GraphWhereClause("n") != "" {
		t.Error("unscoped predicates must be empty")
	}
	scoped := RepositoryAccessFilter{
		AllowedRepositoryIDs: []string{"repo-a"},
		AllowedScopeIDs:      []string{"scope-1"},
		Allowed:              map[string]struct{}{"repo-a": {}, "scope-1": {}},
	}
	if !scoped.Scoped() || scoped.Empty() || !scoped.AllowsRepositoryID("repo-a") || !scoped.AllowsRepositoryID("scope-1") {
		t.Error("scoped allows mismatch")
	}
	if scoped.AllowsRepositoryID("") || scoped.AllowsRepositoryID("other") {
		t.Error("scoped must deny unknown/empty ids")
	}
	if !scoped.AllowsDirectScopeID("scope-1") || scoped.AllowsDirectScopeID("repo-a") {
		t.Error("direct scope check mismatch")
	}
	// Slice-only filter (no Allowed cache) must still honor its grants.
	sliceOnly := RepositoryAccessFilter{AllowedRepositoryIDs: []string{"repo-b"}}
	if sliceOnly.Empty() || !sliceOnly.AllowsRepositoryID("repo-b") {
		t.Error("slice-only filter must honor slices")
	}
	if (RepositoryAccessFilter{}).Empty() != true {
		t.Error("grantless scoped filter must be Empty")
	}
	params := scoped.GraphParams(nil)
	if params["allowed_repository_ids"] == nil || GraphParamContains(params, "allowed_repository_ids", "repo-a") != true {
		t.Errorf("GraphParams = %v", params)
	}
	if GraphParamContains(params, "allowed_repository_ids", "") || GraphParamContains(nil, "k", "v") {
		t.Error("GraphParamContains guards mismatch")
	}
	if scoped.GraphPredicate("n") != " AND (n.id IN $allowed_repository_ids OR n.id IN $allowed_scope_ids)" {
		t.Errorf("GraphPredicate = %q", scoped.GraphPredicate("n"))
	}
	if scoped.GraphWhereClause("n") != "WHERE (n.id IN $allowed_repository_ids OR n.id IN $allowed_scope_ids)" {
		t.Errorf("GraphWhereClause = %q", scoped.GraphWhereClause("n"))
	}
	if scoped.GraphPredicateOnProperty("w", "repo_id") == "" || !strings.HasPrefix(scoped.GraphWhereClauseOnProperty("w", "repo_id"), "\nWHERE ") {
		t.Error("property predicates mismatch")
	}
	if NormalizeCypherWhitespace("MATCH  (n)\n RETURN n") != "MATCH (n) RETURN n" {
		t.Error("NormalizeCypherWhitespace mismatch")
	}
	if !ContainsAuthString([]string{"a"}, "a") || ContainsAuthString([]string{"a"}, "") || ContainsAuthString(nil, "a") {
		t.Error("ContainsAuthString mismatch")
	}
	entries := scoped.FilterCatalogEntries([]RepositoryCatalogEntry{{ID: "repo-a"}, {ID: "zzz"}})
	if len(entries) != 1 || entries[0].ID != "repo-a" {
		t.Errorf("FilterCatalogEntries = %v", entries)
	}
	if len(unscoped.FilterCatalogEntries(entries)) != 1 {
		t.Error("unscoped catalog filter must pass through")
	}
	maps := scoped.FilterRepositoryMaps([]map[string]any{{"id": "repo-a"}, {"id": "zzz"}, {"name": "noid"}})
	if len(maps) != 1 {
		t.Errorf("FilterRepositoryMaps = %v", maps)
	}
	if got := scoped.RepositorySearchIDs(); !reflect.DeepEqual(got, []string{"repo-a", "scope-1"}) {
		t.Errorf("RepositorySearchIDs = %v", got)
	}
	if got := scoped.GrantedRepositoryIDs(); !reflect.DeepEqual(got, []string{"repo-a"}) {
		t.Errorf("GrantedRepositoryIDs = %v", got)
	}
}

func TestCanonicalScopeResolution(t *testing.T) {
	if got := CanonicalRepositoryIDForScopeID(GitRepositoryScopePrefix + "repo-a"); got != "repo-a" {
		t.Errorf("canonical = %q", got)
	}
	for _, bad := range []string{"", "other:repo-a", GitRepositoryScopePrefix, GitRepositoryScopePrefix + "repo-a@main", "  "} {
		if got := CanonicalRepositoryIDForScopeID(bad); got != "" {
			t.Errorf("CanonicalRepositoryIDForScopeID(%q) = %q, want empty", bad, got)
		}
	}
	f := RepositoryAccessFilter{AllowedScopeIDs: []string{GitRepositoryScopePrefix + "repo-a", "plain-scope"}}
	widened := f.WithCanonicalScopeRepositories()
	if !widened.AllowsRepositoryID("repo-a") || len(widened.AllowedRepositoryIDs) != 1 {
		t.Fatalf("widened = %+v", widened)
	}
	if len(f.AllowedRepositoryIDs) != 0 {
		t.Error("WithCanonicalScopeRepositories must not mutate the receiver")
	}
	same := RepositoryAccessFilter{AllowedScopeIDs: []string{"plain"}}.WithCanonicalScopeRepositories()
	if len(same.AllowedRepositoryIDs) != 0 {
		t.Error("non-repo scopes must not widen")
	}
	if got := (RepositoryAccessFilter{AllScopes: true}).WithCanonicalScopeRepositories(); !got.AllScopes {
		t.Error("unscoped must pass through")
	}
}

func TestScopeGrantPrimitives(t *testing.T) {
	scalars, capped := ScopeGrantInlineScalars([]string{"b", "a", "a", ""}, []string{"c"})
	if capped || !reflect.DeepEqual(scalars, []string{"a", "b", "c"}) {
		t.Fatalf("scalars = %v capped=%v", scalars, capped)
	}
	many := make([]string, MaxScopeGrantInlineTerms+5)
	for i := range many {
		many[i] = fmt.Sprintf("id-%03d", i)
	}
	scalars, capped = ScopeGrantInlineScalars(many, nil)
	if !capped || len(scalars) != MaxScopeGrantInlineTerms {
		t.Fatalf("capped scalars = %d capped=%v", len(scalars), capped)
	}
	if ScopeGrantInlineMapDisjunction("n", ScopeHopInbound, "USES", "Workload", "repo_id", nil) != "" {
		t.Error("empty scalars must produce empty disjunction")
	}
	in := ScopeGrantInlineMapDisjunction("n", ScopeHopInbound, "USES", "Workload", "repo_id", []string{"a"})
	if in != "((n)<-[:USES]-(:Workload {repo_id:$scope_grant_0}))" {
		t.Errorf("inbound = %q", in)
	}
	out := ScopeGrantInlineMapDisjunction("n", ScopeHopOutbound, "USES", "Workload", "repo_id", []string{"a", "b"})
	if !strings.Contains(out, "-[:USES]->") || !strings.Contains(out, "$scope_grant_1") {
		t.Errorf("outbound = %q", out)
	}
	params := map[string]any{}
	BindScopeGrantInlineScalars(params, []string{"a", "b"})
	if params["scope_grant_0"] != "a" || params["scope_grant_1"] != "b" {
		t.Errorf("bound params = %v", params)
	}
	BindScopeGrantInlineScalars(params, nil)
	scoped := RepositoryAccessFilter{AllowedRepositoryIDs: []string{"r1"}}
	if s, c := scoped.ScopeGrantInlineScalars(); c || len(s) != 1 {
		t.Errorf("filter scalars = %v %v", s, c)
	}
	if s, _ := (RepositoryAccessFilter{AllScopes: true}).ScopeGrantInlineScalars(); s != nil {
		t.Error("unscoped scalars must be nil")
	}
	big := RepositoryAccessFilter{AllowedRepositoryIDs: many}
	if !big.GrantInlineCapExceeded() || scoped.GrantInlineCapExceeded() {
		t.Error("GrantInlineCapExceeded mismatch")
	}
	pred := WorkloadScopePredicate("w", scoped)
	if !strings.Contains(pred, "w.repo_id IN $allowed_repository_ids") || !strings.Contains(pred, "DEFINES") {
		t.Errorf("WorkloadScopePredicate = %q", pred)
	}
	pred = WorkloadScopePredicate("w", RepositoryAccessFilter{AllScopes: true})
	if strings.Contains(pred, "DEFINES") {
		t.Errorf("unscoped workload predicate must omit DEFINES: %q", pred)
	}
}

func TestRepositoryAccessFilterFromContext(t *testing.T) {
	if got := RepositoryAccessFilterFromContext(context.Background()); !got.AllScopes {
		t.Error("unauthenticated context must be AllScopes")
	}
	shared := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeShared})
	if got := RepositoryAccessFilterFromContext(shared); !got.AllScopes {
		t.Error("shared mode must be AllScopes")
	}
	all := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeScoped, AllScopes: true})
	if got := RepositoryAccessFilterFromContext(all); !got.AllScopes {
		t.Error("AllScopes grant must be AllScopes")
	}
	scopedCtx := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode: auth.AuthModeScoped, AllowedScopeIDs: []string{" s1 ", "s1", ""}, AllowedRepositoryIDs: []string{"r1"},
	})
	got := RepositoryAccessFilterFromContext(scopedCtx)
	if got.AllScopes || !got.AllowsRepositoryID("r1") || !got.AllowsRepositoryID("s1") || len(got.AllowedScopeIDs) != 1 {
		t.Fatalf("scoped filter = %+v", got)
	}
	grantless := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeScoped})
	if got := RepositoryAccessFilterFromContext(grantless); got.AllScopes || !got.Empty() {
		t.Error("grantless scoped caller must be Empty, not AllScopes")
	}
}

func TestRequirePermissionFeatureGate(t *testing.T) {
	// No auth context: catalog unenforced, feature allowed.
	rec := httptest.NewRecorder()
	if !RequirePermissionFeature(rec, plainReq("/"), "cap", "feat") {
		t.Error("unenforced context must allow")
	}
	ctx := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode: auth.AuthModeScoped, PermissionCatalogEnforced: true, AllowedPermissionFeatures: []string{"other"},
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	rec = httptest.NewRecorder()
	if RequirePermissionFeature(rec, r, "cap.z", "feat") || rec.Code != http.StatusForbidden {
		t.Fatalf("denied feature = code %d", rec.Code)
	}
	ctx = auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode: auth.AuthModeScoped, PermissionCatalogEnforced: true, AllowedPermissionFeatures: []string{"feat"},
	})
	r = httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	if !RequirePermissionFeature(httptest.NewRecorder(), r, "cap.z", "feat") {
		t.Error("granted feature must allow")
	}
}

func TestCollectorReadiness(t *testing.T) {
	if got := BuildCollectorListReadiness(scope.CollectorGit, 3, false, false); got.State != CollectorListReadinessStateReadyWithResults {
		t.Errorf("with results = %+v", got)
	}
	if got := BuildCollectorListReadiness(scope.CollectorGit, 0, false, true); got.State != CollectorListReadinessStateReadyZeroResults {
		t.Errorf("zero results = %+v", got)
	}
	if got := BuildCollectorListReadiness(scope.CollectorGit, 0, true, false); got.State != CollectorListReadinessStateNotConfigured || !got.Counts.ResultsTruncated {
		t.Errorf("not configured = %+v", got)
	}
	if got := BuildCollectorListReadinessUnavailable(scope.CollectorGit, 0, false); got.State != CollectorListReadinessStateReadinessUnavailable {
		t.Errorf("unavailable = %+v", got)
	}
	var store CollectorListReadinessStore = fakeReadinessStore{}
	ok, err := store.CollectorConfigured(context.Background(), scope.CollectorGit)
	if !ok || err != nil {
		t.Error("fake store mismatch")
	}
}

type fakeReadinessStore struct{}

func (fakeReadinessStore) CollectorConfigured(context.Context, scope.CollectorKind) (bool, error) {
	return true, nil
}

type fakeGraph struct{ configured bool }

func (f fakeGraph) Run(context.Context, string, map[string]any) ([]map[string]any, error) {
	return nil, nil
}

func (f fakeGraph) RunSingle(context.Context, string, map[string]any) (map[string]any, error) {
	return nil, nil
}
func (f fakeGraph) GraphConfigured() bool { return f.configured }

type plainGraph struct{}

func (plainGraph) Run(context.Context, string, map[string]any) ([]map[string]any, error) {
	return []map[string]any{{"a": 1}}, nil
}

func (plainGraph) RunSingle(context.Context, string, map[string]any) (map[string]any, error) {
	return map[string]any{}, nil
}

func TestGraphConfiguredAndQueryName(t *testing.T) {
	if GraphConfigured(nil) {
		t.Error("nil reader must be unconfigured")
	}
	if !GraphConfigured(plainGraph{}) || GraphConfigured(fakeGraph{configured: false}) || !GraphConfigured(fakeGraph{configured: true}) {
		t.Error("GraphConfigured mismatch")
	}
	var _ GraphQuery = plainGraph{}
	var _ GraphConfiguredReader = fakeGraph{}
	ctx := WithGraphQueryName(context.Background(), "entity.context")
	if GraphQueryNameFromContext(ctx) != "entity.context" {
		t.Error("query name must round-trip")
	}
	if GraphQueryNameFromContext(context.Background()) != DefaultGraphQueryName {
		t.Error("default query name mismatch")
	}
	if WithGraphQueryName(ctx, "") != ctx {
		t.Error("empty name must return ctx unchanged")
	}
	bounded, cancel := WithBoundedGraphReadDeadline(context.Background())
	defer cancel()
	if _, ok := bounded.Deadline(); !ok {
		t.Error("bounded ctx must carry a deadline")
	}
	if IsBoundedGraphReadDeadline(context.Background()) {
		t.Error("plain ctx must not be a bounded deadline")
	}
	short, cancel2 := WithBoundedGraphReadDeadlineFor(context.Background(), 5*time.Millisecond)
	defer cancel2()
	time.Sleep(10 * time.Millisecond)
	if !IsBoundedGraphReadDeadline(short) {
		t.Error("expired bounded ctx must report its own budget")
	}
}

func TestContentHelpers(t *testing.T) {
	rows := []EntityContent{{EntityID: "e1"}, {EntityID: "e2"}}
	stamped := StampEntityPagePositions(rows)
	if rows[0].PagePosition != nil || *stamped[1].PagePosition != 1 {
		t.Error("StampEntityPagePositions must copy, not mutate")
	}
	if settled := SettleEntityPagePositions(stamped); settled[0].PagePosition != nil {
		t.Error("in-order rows must settle")
	}
	moved := StampEntityPagePositions(rows)
	moved[0], moved[1] = moved[1], moved[0]
	if SettleEntityPagePositions(moved)[0].PagePosition == nil {
		t.Error("reordered rows must keep positions")
	}
	mapRows := []map[string]any{{"a": 1}, {"a": 2}}
	StampRowPagePositions(mapRows)
	if mapRows[1][PagePositionKey] != 1 {
		t.Error("StampRowPagePositions mismatch")
	}
	SettleRowPagePositions(mapRows)
	if _, ok := mapRows[0][PagePositionKey]; ok {
		t.Error("SettleRowPagePositions must clear in-order keys")
	}
	pos := 7
	row := EntityContentSearchRow(EntityContent{
		EntityID: "e1", RepoID: "r1", RelativePath: "a.go", EntityType: "Function",
		EntityName: "F", StartLine: 1, EndLine: 9, RepoName: "repo", Language: "go",
		SourceCache: "src", Metadata: map[string]any{"k": "v"}, SearchBackend: "hybrid", PagePosition: &pos,
	})
	if row["entity_id"] != "e1" || row[PagePositionKey] != 7 || row["repo_name"] != "repo" {
		t.Errorf("search row = %v", row)
	}
	bare := EntityContentSearchRow(EntityContent{EntityID: "e2"})
	if _, ok := bare["repo_name"]; ok {
		t.Error("optional fields must be omitted when empty")
	}
	if len(EntityContentSearchRows(rows)) != 2 || len(EntityContentSearchRows(nil)) != 0 {
		t.Error("EntityContentSearchRows mismatch")
	}
	if NormalizeEvidenceToken("A/B-C") != "_a_b_c_" {
		t.Errorf("NormalizeEvidenceToken = %q", NormalizeEvidenceToken("A/B-C"))
	}
	if !IsServiceEvidenceCandidate(FileContent{RelativePath: "api/openapi.yaml"}, "") {
		t.Error("openapi file must be service evidence")
	}
	if !IsServiceEvidenceCandidate(FileContent{RelativePath: "svc/main.go"}, "_svc_") {
		t.Error("named service file must be evidence")
	}
	if IsServiceEvidenceCandidate(FileContent{RelativePath: "x.txt"}, "") || IsServiceEvidenceCandidate(FileContent{}, "") {
		t.Error("non-evidence files must be rejected")
	}
	if IsServiceEvidenceCandidate(FileContent{RelativePath: "plain.go"}, "") {
		t.Error("keywordless go file must be rejected")
	}
}

func TestResponseShaping(t *testing.T) {
	reasons := AppendReason(nil, "  a ")
	reasons = AppendReason(reasons, "a")
	reasons = AppendReason(reasons, "")
	reasons = AppendReason(reasons, "b")
	if !reflect.DeepEqual(reasons, []string{"a", "b"}) {
		t.Errorf("AppendReason = %v", reasons)
	}
	filtered := FilterNullRelationships([]map[string]any{{"type": "X"}, {"type": nil}, {}})
	if len(filtered) != 1 {
		t.Errorf("FilterNullRelationships typed = %v", filtered)
	}
	filtered = FilterNullRelationships([]any{map[string]any{"type": "X"}, map[string]any{}, "junk", 42})
	if len(filtered) != 1 {
		t.Errorf("FilterNullRelationships any = %v", filtered)
	}
	if FilterNullRelationships("nope") != nil || FilterNullRelationships(nil) != nil {
		t.Error("FilterNullRelationships default must be nil")
	}
	row := map[string]any{"s": "x", "b": true, "i": int64(3), "l": []any{"a"}, "f": 1.5}
	if StringVal(row, "s") != "x" || !BoolVal(row, "b") || IntVal(row, "i") != 3 ||
		!reflect.DeepEqual(StringSliceVal(row, "l"), []string{"a"}) || FloatVal(row, "f") != 1.5 {
		t.Error("rowvalue forwarders mismatch")
	}
}
