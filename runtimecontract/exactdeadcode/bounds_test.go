// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package exactdeadcode

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestEvaluateOffsetAppliesAcrossAllBucketsAndPreservesTotalsAndTestRoots(t *testing.T) {
	t.Parallel()

	snap := Snapshot{
		Files: []FileRecord{
			{Path: "pkg/svc/svc.go", Language: "go", ContentHash: "h1", Extractor: "go_ast"},
			{Path: "tests/svc_test.go", Language: "go", ContentHash: "h2", Extractor: "go_ast", IsTest: true},
		},
		Coverage: []FileCoverage{
			{Path: "pkg/svc/svc.go", CoverageMethod: CoverageCompilerGo, ContentHash: "h1"},
			{Path: "tests/svc_test.go", CoverageMethod: CoverageCompilerGo, ContentHash: "h2"},
		},
		Nodes: []NodeRecord{
			{UID: "pkg/svc/svc.go:function:PublicA", Path: "pkg/svc/svc.go", Name: "PublicA", Kind: "function", Language: "go", Exported: true, StartLine: 1},
			{UID: "pkg/svc/svc.go:function:PublicB", Path: "pkg/svc/svc.go", Name: "PublicB", Kind: "function", Language: "go", Exported: true, StartLine: 2},
			{UID: "pkg/svc/svc.go:function:PublicC", Path: "pkg/svc/svc.go", Name: "PublicC", Kind: "function", Language: "go", Exported: true, StartLine: 3},
			{UID: "pkg/svc/svc.go:function:testOnlyA", Path: "pkg/svc/svc.go", Name: "testOnlyA", Kind: "function", Language: "go", StartLine: 10},
			{UID: "pkg/svc/svc.go:function:testOnlyB", Path: "pkg/svc/svc.go", Name: "testOnlyB", Kind: "function", Language: "go", StartLine: 11},
			{UID: "pkg/svc/svc.go:function:testOnlyC", Path: "pkg/svc/svc.go", Name: "testOnlyC", Kind: "function", Language: "go", StartLine: 12},
			{UID: "pkg/svc/svc.go:function:deadA", Path: "pkg/svc/svc.go", Name: "deadA", Kind: "function", Language: "go", StartLine: 20},
			{UID: "pkg/svc/svc.go:function:deadB", Path: "pkg/svc/svc.go", Name: "deadB", Kind: "function", Language: "go", StartLine: 21},
			{UID: "pkg/svc/svc.go:function:deadC", Path: "pkg/svc/svc.go", Name: "deadC", Kind: "function", Language: "go", StartLine: 22},
			{UID: "tests/svc_test.go:function:TestSvc", Path: "tests/svc_test.go", Name: "TestSvc", Kind: "function", Language: "go", IsTest: true, StartLine: 5},
		},
		Edges: []EdgeRecord{
			{SourceUID: "tests/svc_test.go:function:TestSvc", TargetUID: "pkg/svc/svc.go:function:testOnlyA", EdgeKind: EdgeKindCalls, SourcePath: "tests/svc_test.go"},
			{SourceUID: "tests/svc_test.go:function:TestSvc", TargetUID: "pkg/svc/svc.go:function:testOnlyB", EdgeKind: EdgeKindCalls, SourcePath: "tests/svc_test.go"},
			{SourceUID: "tests/svc_test.go:function:TestSvc", TargetUID: "pkg/svc/svc.go:function:testOnlyC", EdgeKind: EdgeKindCalls, SourcePath: "tests/svc_test.go"},
		},
	}

	base := Evaluate(snap, Options{ScopePrefix: "pkg/svc"})
	if base.Truth.Level != TruthExact || base.Truncated || base.SuppressedTruncated {
		t.Fatalf("baseline should be exact and untruncated, got truth=%+v truncated=%v suppressedTruncated=%v", base.Truth, base.Truncated, base.SuppressedTruncated)
	}
	if base.TotalDead != 3 || base.TotalTestOnly != 3 || len(base.Suppressed) != 3 {
		t.Fatalf("unexpected baseline counts: totalDead=%d totalTestOnly=%d suppressed=%d", base.TotalDead, base.TotalTestOnly, len(base.Suppressed))
	}
	if !slices.Contains(base.Analysis.RootCategoriesUsed, RootCategoryTestRoots) {
		t.Fatalf("baseline should include %q in RootCategoriesUsed=%v", RootCategoryTestRoots, base.Analysis.RootCategoriesUsed)
	}

	t.Run("limit 1 offset 1 slices all three buckets from index 1", func(t *testing.T) {
		t.Parallel()

		rep := Evaluate(snap, Options{ScopePrefix: "pkg/svc", Limit: 1, Offset: 1})
		if !rep.Truncated || !rep.SuppressedTruncated {
			t.Fatalf("expected Truncated=true and SuppressedTruncated=true, got truncated=%v suppressedTruncated=%v", rep.Truncated, rep.SuppressedTruncated)
		}
		if rep.Truth.Level != TruthDerived || rep.Analysis.ExactnessCertified {
			t.Fatalf("offset pagination must downgrade truth to derived, got %+v", rep.Truth)
		}
		if rep.TotalDead != 3 || rep.TotalTestOnly != 3 {
			t.Fatalf("pre-slice totals not preserved: TotalDead=%d TotalTestOnly=%d, want 3 and 3", rep.TotalDead, rep.TotalTestOnly)
		}
		if len(rep.Dead) != 1 || rep.Dead[0].Name != "deadB" {
			t.Fatalf("Dead = %+v, want [deadB]", rep.Dead)
		}
		if len(rep.TestOnlyConsumers) != 1 || rep.TestOnlyConsumers[0].Name != "testOnlyB" {
			t.Fatalf("TestOnlyConsumers = %+v, want [testOnlyB]", rep.TestOnlyConsumers)
		}
		if len(rep.Suppressed) != 1 || rep.Suppressed[0].Name != "PublicB" {
			t.Fatalf("Suppressed = %+v, want [PublicB]", rep.Suppressed)
		}
		if !slices.Contains(rep.Analysis.RootCategoriesUsed, RootCategoryTestRoots) {
			t.Fatalf("RootCategoriesUsed = %v, want %q preserved", rep.Analysis.RootCategoriesUsed, RootCategoryTestRoots)
		}
	})

	t.Run("offset past all buckets returns non-nil empty slices and preserves test_roots", func(t *testing.T) {
		t.Parallel()

		rep := Evaluate(snap, Options{ScopePrefix: "pkg/svc", Limit: 1, Offset: 5})
		if !rep.Truncated || !rep.SuppressedTruncated {
			t.Fatalf("expected Truncated=true and SuppressedTruncated=true, got truncated=%v suppressedTruncated=%v", rep.Truncated, rep.SuppressedTruncated)
		}
		if rep.Dead == nil || len(rep.Dead) != 0 {
			t.Fatalf("Dead = %#v, want non-nil empty slice", rep.Dead)
		}
		if rep.TestOnlyConsumers == nil || len(rep.TestOnlyConsumers) != 0 {
			t.Fatalf("TestOnlyConsumers = %#v, want non-nil empty slice", rep.TestOnlyConsumers)
		}
		if rep.Suppressed == nil || len(rep.Suppressed) != 0 {
			t.Fatalf("Suppressed = %#v, want non-nil empty slice", rep.Suppressed)
		}
		if rep.TotalDead != 3 || rep.TotalTestOnly != 3 {
			t.Fatalf("pre-slice totals not preserved: TotalDead=%d TotalTestOnly=%d, want 3 and 3", rep.TotalDead, rep.TotalTestOnly)
		}
		if !slices.Contains(rep.Analysis.RootCategoriesUsed, RootCategoryTestRoots) {
			t.Fatalf("RootCategoriesUsed = %v, want %q preserved when offset skips past test_only_consumers", rep.Analysis.RootCategoriesUsed, RootCategoryTestRoots)
		}

		raw, err := json.Marshal(rep)
		if err != nil {
			t.Fatalf("json.Marshal(rep): %v", err)
		}
		js := string(raw)
		for _, want := range []string{`"dead":[]`, `"test_only_consumers":[]`, `"suppressed":[]`} {
			if !strings.Contains(js, want) {
				t.Fatalf("expected JSON to contain %s, got %s", want, js)
			}
		}
	})
}

func TestApplyBoundsOffsetAndSuppressedDecoupling(t *testing.T) {
	t.Parallel()

	t.Run("offset zero capping suppressed at default limit does not mark truncated", func(t *testing.T) {
		t.Parallel()

		suppressed := make([]SuppressedSymbol, defaultSuppressedLimit+5)
		for i := range suppressed {
			suppressed[i] = SuppressedSymbol{UID: fmt.Sprintf("u%d", i), Name: fmt.Sprintf("Fn%d", i)}
		}
		dead := []Candidate{{UID: "d1", Name: "d1"}}
		testOnly := []Candidate{{UID: "t1", Name: "t1"}}

		gotDead, gotTestOnly, gotSupp, truncated, suppTruncated := applyBounds(dead, testOnly, suppressed, Options{})
		if truncated {
			t.Fatalf("offset-0 default suppressed cap must not set truncated=true")
		}
		if !suppTruncated {
			t.Fatalf("expected suppressedTruncated=true when suppressed exceeds default limit")
		}
		if len(gotDead) != 1 || len(gotTestOnly) != 1 || len(gotSupp) != defaultSuppressedLimit {
			t.Fatalf("unexpected lengths: dead=%d testOnly=%d suppressed=%d", len(gotDead), len(gotTestOnly), len(gotSupp))
		}
	})

	t.Run("offset greater than zero with empty suppressed keeps suppressedTruncated false", func(t *testing.T) {
		t.Parallel()

		dead := []Candidate{{UID: "d1", Name: "d1"}, {UID: "d2", Name: "d2"}}
		testOnly := []Candidate{{UID: "t1", Name: "t1"}}
		suppressed := []SuppressedSymbol{}

		gotDead, gotTestOnly, gotSupp, truncated, suppTruncated := applyBounds(dead, testOnly, suppressed, Options{Offset: 1})
		if !truncated {
			t.Fatalf("expected truncated=true when offset > 0")
		}
		if suppTruncated {
			t.Fatalf("expected suppressedTruncated=false when origSuppressedLen == 0")
		}
		if len(gotDead) != 1 || gotDead[0].UID != "d2" {
			t.Fatalf("unexpected dead slice: %+v", gotDead)
		}
		if gotTestOnly == nil || len(gotTestOnly) != 0 {
			t.Fatalf("testOnly = %#v, want non-nil empty slice", gotTestOnly)
		}
		if gotSupp == nil || len(gotSupp) != 0 {
			t.Fatalf("suppressed = %#v, want non-nil empty slice", gotSupp)
		}
	})

	t.Run("paging past suppressed preserves root categories and frameworks from UID-matched roots", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "internal/srv/srv.go", Language: "go", ContentHash: "h1", Extractor: "go_ast"},
			},
			Coverage: []FileCoverage{
				{Path: "internal/srv/srv.go", CoverageMethod: CoverageCompilerGo, ContentHash: "h1"},
			},
			Nodes: []NodeRecord{
				{UID: "internal/srv/srv.go:function:handleA", Path: "internal/srv/srv.go", Name: "handleA", Kind: "function", Language: "go", StartLine: 5},
				{UID: "internal/srv/srv.go:function:deadA", Path: "internal/srv/srv.go", Name: "deadA", Kind: "function", Language: "go", StartLine: 15},
			},
			Roots: []SymbolRootRecord{
				// Path omitted so summarizeRootsAndFrameworks discovers category/framework via suppressed slice.
				{UID: "internal/srv/srv.go:function:handleA", Path: "", Category: RootCategoryHTTPAndRPCRoots, Kind: "go.http_handler", Framework: FrameworkChi},
			},
		}

		report := Evaluate(snap, Options{ScopePrefix: "internal/srv/", Limit: 1, Offset: 5})
		if len(report.Suppressed) != 0 {
			t.Fatalf("expected empty suppressed after offset=5, got %+v", report.Suppressed)
		}
		if !slices.Contains(report.Analysis.RootCategoriesUsed, RootCategoryHTTPAndRPCRoots) {
			t.Fatalf("RootCategoriesUsed = %v, want %q preserved across paging", report.Analysis.RootCategoriesUsed, RootCategoryHTTPAndRPCRoots)
		}
		if !slices.Contains(report.Analysis.FrameworksRecognized, FrameworkChi) {
			t.Fatalf("FrameworksRecognized = %v, want %q preserved across paging", report.Analysis.FrameworksRecognized, FrameworkChi)
		}
	})
}
