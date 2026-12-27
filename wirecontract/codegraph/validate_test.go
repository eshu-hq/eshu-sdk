// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"errors"
	"testing"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

func TestValidateDetectChangesRequest(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name string
		req  DetectChangesRequest
	}{
		{name: "zero defaults", req: DetectChangesRequest{}},
		{
			name: "at upper bounds",
			req: DetectChangesRequest{
				BaseRef:             "origin/main",
				Staged:              true,
				IncludeUntracked:    true,
				MaxDepth:            MaxDetectChangesDepth,
				MaxCallersPerSymbol: MaxCallersPerSymbol,
				Limit:               MaxDetectChangesLimit,
				Offset:              MaxDetectChangesOffset,
				Fields:              []string{"risk", "summary"},
				RepoID:              "repo-1",
				CommitRange:         "abc..def",
				ChangedFiles: []ChangedFile{
					{Path: "a.go", Status: FileStatusAdded, Ranges: []LineRange{{Start: 1, End: 10}}},
					{Path: "b.go", Status: FileStatusDeleted, Ranges: []LineRange{}},
				},
			},
		},
	}
	for _, tc := range validCases {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateDetectChangesRequest(tc.req); err != nil {
				t.Fatalf("ValidateDetectChangesRequest() = %v, want nil", err)
			}
		})
	}

	tooManyFields := make([]string, MaxFieldsCount+1)
	for i := range tooManyFields {
		tooManyFields[i] = "risk"
	}

	invalidCases := []struct {
		name string
		req  DetectChangesRequest
	}{
		{name: "negative max_depth", req: DetectChangesRequest{MaxDepth: -1}},
		{name: "excessive max_depth", req: DetectChangesRequest{MaxDepth: MaxDetectChangesDepth + 1}},
		{name: "negative max_callers_per_symbol", req: DetectChangesRequest{MaxCallersPerSymbol: -1}},
		{name: "excessive max_callers_per_symbol", req: DetectChangesRequest{MaxCallersPerSymbol: MaxCallersPerSymbol + 1}},
		{name: "negative limit", req: DetectChangesRequest{Limit: -1}},
		{name: "excessive limit", req: DetectChangesRequest{Limit: MaxDetectChangesLimit + 1}},
		{name: "negative offset", req: DetectChangesRequest{Offset: -1}},
		{name: "excessive offset", req: DetectChangesRequest{Offset: MaxDetectChangesOffset + 1}},
		{name: "too many fields", req: DetectChangesRequest{Fields: tooManyFields}},
		{name: "blank field entry", req: DetectChangesRequest{Fields: []string{"risk", "   "}}},
		{name: "base_ref option injection long flag", req: DetectChangesRequest{BaseRef: "--exec=id"}},
		{name: "base_ref option injection short flag", req: DetectChangesRequest{BaseRef: "-c"}},
		{name: "base_ref leading space option injection", req: DetectChangesRequest{BaseRef: " -c"}},
		{name: "base_ref trailing newline", req: DetectChangesRequest{BaseRef: "main\n"}},
		{name: "base_ref leading newline", req: DetectChangesRequest{BaseRef: "\nmain"}},
		{name: "base_ref leading space", req: DetectChangesRequest{BaseRef: " main"}},
		{name: "base_ref whitespace only", req: DetectChangesRequest{BaseRef: "   "}},
		{name: "base_ref crlf only", req: DetectChangesRequest{BaseRef: "\r\n"}},
		{name: "base_ref newline control char", req: DetectChangesRequest{BaseRef: "main\n--foo"}},
		{name: "base_ref embedded space", req: DetectChangesRequest{BaseRef: "a b"}},
		{name: "base_ref DEL control char", req: DetectChangesRequest{BaseRef: "\x7f"}},
		{name: "base_ref NUL control char", req: DetectChangesRequest{BaseRef: "main\x00"}},
		{name: "commit_range option injection long flag", req: DetectChangesRequest{CommitRange: "--exec=id"}},
		{name: "commit_range option injection short flag", req: DetectChangesRequest{CommitRange: "-c"}},
		{name: "commit_range trailing newline", req: DetectChangesRequest{CommitRange: "a..b\n"}},
		{name: "commit_range whitespace only", req: DetectChangesRequest{CommitRange: "\t"}},
		{name: "commit_range newline control char", req: DetectChangesRequest{CommitRange: "main\n--foo"}},
		{name: "commit_range embedded space", req: DetectChangesRequest{CommitRange: "a b"}},
		{name: "commit_range DEL control char", req: DetectChangesRequest{CommitRange: "a..b\x7f"}},
		{name: "changed_file empty path", req: DetectChangesRequest{ChangedFiles: []ChangedFile{{Path: " ", Status: FileStatusModified}}}},
		{name: "changed_file bad status", req: DetectChangesRequest{ChangedFiles: []ChangedFile{{Path: "a.go", Status: "copied"}}}},
		{name: "changed_file start < 1", req: DetectChangesRequest{ChangedFiles: []ChangedFile{{Path: "a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 0, End: 2}}}}}},
		{name: "changed_file end < start", req: DetectChangesRequest{ChangedFiles: []ChangedFile{{Path: "a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 5, End: 3}}}}}},
	}
	for _, tc := range invalidCases {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateDetectChangesRequest(tc.req)
			if err == nil {
				t.Fatalf("ValidateDetectChangesRequest() = nil, want ErrInvalidArgument")
			}
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("ValidateDetectChangesRequest() error = %v, want wrapped ErrInvalidArgument", err)
			}
		})
	}
}

func TestValidateRepoMapRequest(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name string
		req  RepoMapRequest
	}{
		{name: "zero defaults", req: RepoMapRequest{}},
		{
			name: "at bounds",
			req: RepoMapRequest{
				MaxHubs:     MaxRepoMapHubs,
				MaxClusters: MaxRepoMapClusters,
				MaxBytes:    MinRepoMapMaxBytes,
				Fields:      []string{"hubs", "clusters"},
				RepoID:      "repo-1",
			},
		},
		{name: "max bytes cap", req: RepoMapRequest{MaxBytes: MaxRepoMapBytes}},
	}
	for _, tc := range validCases {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateRepoMapRequest(tc.req); err != nil {
				t.Fatalf("ValidateRepoMapRequest() = %v, want nil", err)
			}
		})
	}

	tooManyFields := make([]string, MaxFieldsCount+1)
	for i := range tooManyFields {
		tooManyFields[i] = "hubs"
	}

	invalidCases := []struct {
		name string
		req  RepoMapRequest
	}{
		{name: "negative max_hubs", req: RepoMapRequest{MaxHubs: -1}},
		{name: "excessive max_hubs", req: RepoMapRequest{MaxHubs: MaxRepoMapHubs + 1}},
		{name: "negative max_clusters", req: RepoMapRequest{MaxClusters: -1}},
		{name: "excessive max_clusters", req: RepoMapRequest{MaxClusters: MaxRepoMapClusters + 1}},
		{name: "negative max_bytes", req: RepoMapRequest{MaxBytes: -10}},
		{name: "below min max_bytes", req: RepoMapRequest{MaxBytes: MinRepoMapMaxBytes - 1}},
		{name: "above max_bytes", req: RepoMapRequest{MaxBytes: MaxRepoMapBytes + 1}},
		{name: "too many fields", req: RepoMapRequest{Fields: tooManyFields}},
		{name: "blank field entry", req: RepoMapRequest{Fields: []string{""}}},
	}
	for _, tc := range invalidCases {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateRepoMapRequest(tc.req)
			if err == nil {
				t.Fatalf("ValidateRepoMapRequest() = nil, want ErrInvalidArgument")
			}
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("ValidateRepoMapRequest() error = %v, want wrapped ErrInvalidArgument", err)
			}
		})
	}
}

type truthValidatorSpec struct {
	name      string
	fn        func(*wirecontract.TruthEnvelope, string) error
	localCap  string
	hostedCap string
}

func truthValidatorSpecs() []truthValidatorSpec {
	return []truthValidatorSpec{
		{"detect_changes", ValidateDetectChangesTruth, CapabilityLocalDetectChanges, CapabilityHostedDetectChanges},
		{"get_repo_map", ValidateRepoMapTruth, CapabilityLocalGetRepoMap, CapabilityHostedGetRepoMap},
	}
}

func newValidLocalTruth(capName string) *wirecontract.TruthEnvelope {
	return &wirecontract.TruthEnvelope{
		Level:      wirecontract.TruthLevelDerived,
		Capability: capName,
		Profile:    wirecontract.ProfileLocalLightweight,
		Basis:      wirecontract.TruthBasisSemanticFacts,
		Freshness:  wirecontract.TruthFreshness{State: wirecontract.FreshnessFresh},
	}
}

func newValidHostedTruth(capName string) *wirecontract.TruthEnvelope {
	return &wirecontract.TruthEnvelope{
		Level:      wirecontract.TruthLevelExact,
		Capability: capName,
		Profile:    wirecontract.ProfileProduction,
		Basis:      wirecontract.TruthBasisAuthoritativeGraph,
		Backend:    wirecontract.GraphBackendNeo4j,
		Freshness:  wirecontract.TruthFreshness{State: wirecontract.FreshnessFresh},
	}
}

func TestValidateTruthEnvelopesValid(t *testing.T) {
	t.Parallel()

	for _, vc := range truthValidatorSpecs() {
		t.Run(vc.name, func(t *testing.T) {
			t.Parallel()
			for _, lvl := range []wirecontract.TruthLevel{wirecontract.TruthLevelDerived, wirecontract.TruthLevelPartial, wirecontract.TruthLevelFallback} {
				for _, basis := range []wirecontract.TruthBasis{wirecontract.TruthBasisSemanticFacts, wirecontract.TruthBasisContentIndex, wirecontract.TruthBasisHybrid} {
					tr := newValidLocalTruth(vc.localCap)
					tr.Level = lvl
					tr.Basis = basis
					if err := vc.fn(tr, StoreSQLite); err != nil {
						t.Errorf("local valid (%s, %s) failed: %v", lvl, basis, err)
					}
				}
			}
			for _, prof := range []wirecontract.QueryProfile{wirecontract.ProfileProduction, wirecontract.ProfileLocalAuthoritative, wirecontract.ProfileLocalFullStack} {
				for _, basis := range []wirecontract.TruthBasis{
					wirecontract.TruthBasisAuthoritativeGraph,
					wirecontract.TruthBasisSemanticFacts,
					wirecontract.TruthBasisContentIndex,
					wirecontract.TruthBasisHybrid,
				} {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Profile = prof
					tr.Basis = basis
					if err := vc.fn(tr, StoreNeo4j); err != nil {
						t.Errorf("hosted valid (%s, %s) failed: %v", prof, basis, err)
					}
				}
			}
			hostedNoBackend := newValidHostedTruth(vc.hostedCap)
			hostedNoBackend.Backend = ""
			hostedNoBackend.Freshness.State = wirecontract.FreshnessStale
			hostedNoBackend.Freshness.Cause = wirecontract.FreshnessCauseReducerBacklog
			if err := vc.fn(hostedNoBackend, StoreNeo4j); err != nil {
				t.Errorf("hosted valid with empty backend and valid freshness cause failed: %v", err)
			}
		})
	}
}

func TestValidateTruthEnvelopesRejectsInvalid(t *testing.T) {
	t.Parallel()

	for _, vc := range truthValidatorSpecs() {
		t.Run(vc.name, func(t *testing.T) {
			t.Parallel()
			negatives := []struct {
				name  string
				store string
				truth *wirecontract.TruthEnvelope
			}{
				{name: "nil truth", store: StoreSQLite, truth: nil},
				{name: "unknown store", store: "postgres", truth: newValidLocalTruth(vc.localCap)},
				{name: "local rejects truth.backend", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Backend = wirecontract.GraphBackendNeo4j
					return tr
				}()},
				{name: "local rejects authoritative_graph", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Basis = wirecontract.TruthBasisAuthoritativeGraph
					return tr
				}()},
				{name: "local rejects exact level", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Level = wirecontract.TruthLevelExact
					return tr
				}()},
				{name: "local rejects hosted capability", store: StoreSQLite, truth: newValidLocalTruth(vc.hostedCap)},
				{name: "local rejects production profile", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Profile = wirecontract.ProfileProduction
					return tr
				}()},
				{name: "hosted rejects local_lightweight profile", store: StoreNeo4j, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Profile = wirecontract.ProfileLocalLightweight
					return tr
				}()},
				{name: "hosted rejects empty profile", store: StoreNeo4j, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Profile = ""
					return tr
				}()},
				{name: "hosted rejects local capability", store: StoreNeo4j, truth: newValidHostedTruth(vc.localCap)},
				{name: "hosted rejects nornicdb backend", store: StoreNeo4j, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Backend = wirecontract.GraphBackendNornicDB
					return tr
				}()},
				{name: "hosted rejects runtime_state basis", store: StoreNeo4j, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Basis = wirecontract.TruthBasisRuntimeState
					return tr
				}()},
				{name: "hosted rejects invalid level", store: StoreNeo4j, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidHostedTruth(vc.hostedCap)
					tr.Level = wirecontract.TruthLevel("guessed")
					return tr
				}()},
				{name: "invalid freshness state", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Freshness.State = wirecontract.FreshnessState("unknown")
					return tr
				}()},
				{name: "invalid freshness cause", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Freshness.State = wirecontract.FreshnessStale
					tr.Freshness.Cause = wirecontract.FreshnessCause("made_up_cause")
					return tr
				}()},
				{name: "fresh state forbids non-empty freshness cause", store: StoreSQLite, truth: func() *wirecontract.TruthEnvelope {
					tr := newValidLocalTruth(vc.localCap)
					tr.Freshness.State = wirecontract.FreshnessFresh
					tr.Freshness.Cause = wirecontract.FreshnessCauseReducerBacklog
					return tr
				}()},
			}
			for _, neg := range negatives {
				t.Run("reject/"+neg.name, func(t *testing.T) {
					t.Parallel()
					err := vc.fn(neg.truth, neg.store)
					if err == nil {
						t.Fatalf("validator(%q, %+v) = nil, want ErrInvalidTruth", neg.store, neg.truth)
					}
					if !errors.Is(err, ErrInvalidTruth) {
						t.Fatalf("validator error = %v, want wrapped ErrInvalidTruth", err)
					}
				})
			}
		})
	}
}
