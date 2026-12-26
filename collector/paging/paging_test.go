// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package paging_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/paging"
)

func testContract() collector.Contract {
	return collector.Contract{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		Facts: []collector.FactDeclaration{
			{
				Kind:             "sample.record",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []collector.SourceConfidence{collector.SourceConfidenceObserved},
			},
		},
	}
}

func testClaim(genID string) collector.Claim {
	return collector.Claim{
		ComponentID:   "collector-sample",
		InstanceID:    "sample-1",
		CollectorKind: "sample",
		SourceSystem:  "sample-api",
		Scope:         collector.Scope{ID: "scope-1", Kind: "tenant"},
		SourceRunID:   "run-1",
		GenerationID:  genID,
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC),
		ConfigHandle:  "cfg-1",
	}
}

func makeFacts(genID string, count int, padBytes int) []collector.Fact {
	obs := time.Date(2026, 12, 26, 0, 30, 0, 0, time.UTC)
	facts := make([]collector.Fact, count)
	for i := 0; i < count; i++ {
		key := fmt.Sprintf("item-%03d", count-i)
		facts[i] = collector.Fact{
			Kind:             "sample.record",
			SchemaVersion:    "1.0.0",
			StableKey:        key,
			SourceConfidence: collector.SourceConfidenceObserved,
			ObservedAt:       obs,
			SourceRef: collector.SourceRef{
				SourceSystem: "sample-api",
				ScopeID:      "scope-1",
				GenerationID: genID,
				FactKey:      key,
				URI:          "https://api.example.invalid/items/" + key,
				RecordID:     key,
			},
			Payload: map[string]any{
				"id":   key,
				"blob": strings.Repeat("x", padBytes),
			},
		}
	}
	return facts
}

func TestHeadroomParityWithCollectorPageBoundForStdout(t *testing.T) {
	t.Parallel()

	bound, err := collector.PageBoundForStdout(paging.DefaultStdoutLimitBytes)
	if err != nil {
		t.Fatalf("PageBoundForStdout() error = %v", err)
	}
	if bound != paging.DefaultMaxPageBytes {
		t.Fatalf("PageBoundForStdout(%d) = %d, want DefaultMaxPageBytes %d",
			paging.DefaultStdoutLimitBytes, bound, paging.DefaultMaxPageBytes)
	}
	if paging.DefaultStdoutLimitBytes-paging.PageEnvelopeHeadroomBytes != paging.DefaultMaxPageBytes {
		t.Fatalf("DefaultMaxPageBytes constant drifted from stdout limit minus headroom")
	}
}

func TestCanonicalFactOrderDoesNotMutateInputAndBreaksTiesByWireJSON(t *testing.T) {
	t.Parallel()

	obs := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	input := []collector.Fact{
		{Kind: "b", StableKey: "2", ObservedAt: obs, Payload: map[string]any{"v": "2"}},
		{Kind: "a", StableKey: "1", ObservedAt: obs, Payload: map[string]any{"v": "z"}},
		{Kind: "a", StableKey: "1", ObservedAt: obs, Payload: map[string]any{"v": "a"}},
	}
	origFirstKind := input[0].Kind

	ordered := paging.CanonicalFactOrder(input)
	if input[0].Kind != origFirstKind {
		t.Fatal("CanonicalFactOrder mutated caller slice")
	}
	if len(ordered) != 3 {
		t.Fatalf("len(ordered) = %d, want 3", len(ordered))
	}
	if ordered[0].Kind != "a" || ordered[0].Payload["v"] != "a" || ordered[1].Payload["v"] != "z" || ordered[2].Kind != "b" {
		t.Fatalf("unexpected canonical order: %+v", ordered)
	}
	if paging.CanonicalFactOrder(nil) != nil {
		t.Fatal("CanonicalFactOrder(nil) != nil")
	}
}

func TestPageDigestIsOrderIndependentPayloadInclusiveAndFailsClosed(t *testing.T) {
	t.Parallel()

	factsA := makeFacts("gen-1", 4, 8)
	factsB := []collector.Fact{factsA[3], factsA[1], factsA[0], factsA[2]}

	digestA, err := paging.PageDigest(factsA)
	if err != nil {
		t.Fatalf("PageDigest(factsA) error = %v", err)
	}
	digestB, err := paging.PageDigest(factsB)
	if err != nil {
		t.Fatalf("PageDigest(factsB) error = %v", err)
	}
	if digestA != digestB {
		t.Fatalf("PageDigest differed across reorderings: %s vs %s", digestA, digestB)
	}
	if !strings.HasPrefix(digestA, "sha256:") {
		t.Fatalf("PageDigest = %q, want sha256: prefix", digestA)
	}

	mutated := makeFacts("gen-1", 4, 8)
	mutated[0].Payload["blob"] = "CHANGED!"
	digestMutated, err := paging.PageDigest(mutated)
	if err != nil {
		t.Fatalf("PageDigest(mutated) error = %v", err)
	}
	if digestMutated == digestA {
		t.Fatal("PageDigest ignored payload mutation")
	}

	badFacts := []collector.Fact{{Kind: "k", StableKey: "sk", Payload: map[string]any{"bad": func() {}}}}
	if _, err := paging.PageDigest(badFacts); err == nil {
		t.Fatal("PageDigest(unmarshalable payload) = nil, want error")
	}
}

func TestCursorCodecRoundTripAndStrictRejection(t *testing.T) {
	t.Parallel()

	rawCursor := paging.Cursor{
		Version:         paging.CursorVersion,
		NextPage:        1,
		TotalFacts:      5,
		GenerationID:    "gen-42",
		ObservedAtNanos: time.Date(2026, 12, 26, 1, 2, 3, 4, time.UTC).UnixNano(),
		FreshnessHint:   "fresh",
		TrustedDeletion: true,
		Digest:          "sha256:deadbeef",
		PageSizes:       []int{2, 2, 1},
		Offset:          2,
		Ext:             json.RawMessage(`{"source":"nvd"}`),
	}
	token, err := paging.EncodeCursor(rawCursor)
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}
	decoded, err := paging.DecodeCursor(token)
	if err != nil {
		t.Fatalf("DecodeCursor() error = %v", err)
	}
	if decoded.GenerationID != rawCursor.GenerationID || decoded.Offset != 2 || string(decoded.Ext) != `{"source":"nvd"}` {
		t.Fatalf("DecodeCursor() = %+v, want %+v", decoded, rawCursor)
	}

	// Default Version=0 in EncodeCursor stamps CursorVersion.
	zeroVer := rawCursor
	zeroVer.Version = 0
	tokenZero, err := paging.EncodeCursor(zeroVer)
	if err != nil {
		t.Fatalf("EncodeCursor(Version=0) error = %v", err)
	}
	if got, err := paging.DecodeCursor(tokenZero); err != nil || got.Version != paging.CursorVersion {
		t.Fatalf("DecodeCursor(Version=0) = %+v, %v", got, err)
	}

	const cursorCanary = "SECRET-CURSOR-CANARY-9911"
	badTokens := map[string]string{
		"blank":          "   ",
		"bad base64":     "!!!" + cursorCanary,
		"unknown field":  base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":"g","digest":"d","extra":"` + cursorCanary + `"}`)),
		"trailing json":  base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":"g","digest":"d"}{"a":1}`)),
		"wrong version":  base64.RawURLEncoding.EncodeToString([]byte(`{"version":1,"next_page":1,"total_facts":2,"generation_id":"g","digest":"d"}`)),
		"zero next_page": base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":0,"total_facts":2,"generation_id":"g","digest":"d"}`)),
		"zero total":     base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":0,"generation_id":"g","digest":"d"}`)),
		"blank gen":      base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":" ","digest":"d"}`)),
		"blank digest":   base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":"g","digest":" "}`)),
		"bad page size":  base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":"g","digest":"d","page_sizes":[2,0]}`)),
		"sum mismatch":   base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":5,"generation_id":"g","digest":"d","page_sizes":[2,2]}`)),
		"next out range": base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":2,"total_facts":4,"generation_id":"g","digest":"d","page_sizes":[2,2]}`)),
		"neg offset":     base64.RawURLEncoding.EncodeToString([]byte(`{"version":2,"next_page":1,"total_facts":2,"generation_id":"g","digest":"d","offset":-1}`)),
	}
	for name, bad := range badTokens {
		_, err := paging.DecodeCursor(bad)
		if !errors.Is(err, paging.ErrInvalidCursor) {
			t.Fatalf("DecodeCursor(%s) error = %v, want ErrInvalidCursor", name, err)
		}
		if strings.Contains(err.Error(), cursorCanary) {
			t.Fatalf("DecodeCursor(%s) leaked raw cursor canary in error %q", name, err.Error())
		}
	}
}

func TestSplitFactsWithLimitAndBounds(t *testing.T) {
	t.Parallel()

	facts := makeFacts("gen-1", 6, 32)
	singleWire, err := collector.FactWireBytes(facts[0])
	if err != nil {
		t.Fatalf("FactWireBytes() error = %v", err)
	}

	// Each page fits 2 facts by byte size -> 3 pages.
	pages, err := paging.SplitFactsWithLimit(facts, int64(singleWire*2+16), 3)
	if err != nil {
		t.Fatalf("SplitFactsWithLimit() error = %v", err)
	}
	if len(pages) != 3 {
		t.Fatalf("len(pages) = %d, want 3", len(pages))
	}

	// Lower maxPages to 2 -> ErrPageLimitExceeded.
	if _, err := paging.SplitFactsWithLimit(facts, int64(singleWire*2+16), 2); !errors.Is(err, paging.ErrPageLimitExceeded) {
		t.Fatalf("SplitFactsWithLimit(exceeded) error = %v, want ErrPageLimitExceeded", err)
	}

	// MaxPageFacts = 2 with huge byte limit -> 3 pages of 2 facts each.
	bounded, err := paging.SplitFactsWithBounds(facts, paging.DefaultMaxPageBytes, 10, 2)
	if err != nil {
		t.Fatalf("SplitFactsWithBounds() error = %v", err)
	}
	if len(bounded) != 3 || len(bounded[0]) != 2 || len(bounded[1]) != 2 || len(bounded[2]) != 2 {
		t.Fatalf("unexpected bounded page sizes: %d pages", len(bounded))
	}

	// Oversized single fact preserves collector.ErrPageBoundExceeded.
	if _, err := paging.SplitFactsWithBounds(facts, 16, 10, 2); !errors.Is(err, collector.ErrPageBoundExceeded) {
		t.Fatalf("SplitFactsWithBounds(oversized) error = %v, want collector.ErrPageBoundExceeded", err)
	}
}

func TestPaginateResultMultiPageConformanceAndGuards(t *testing.T) {
	t.Parallel()

	validator := collector.NewValidator(testContract())
	genID := "gen-multi-1"
	obs := time.Date(2026, 12, 26, 2, 0, 0, 0, time.UTC)
	facts := makeFacts(genID, 5, 16)
	baseResult := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		State:           collector.ResultComplete,
		Claim:           testClaim(genID),
		Generation: collector.Generation{
			ID:              genID,
			ObservedAt:      obs,
			FreshnessHint:   "fresh",
			TrustedDeletion: true,
		},
		Facts: facts,
	}

	var reassembled []collector.Fact
	var cont *collector.PageContinuation
	var savedToken string
	for pageNum := 0; ; pageNum++ {
		pageRes, err := paging.PaginateResult(baseResult, paging.Options{
			ProtocolVersion: collector.ProtocolVersionV1Alpha3,
			Continuation:    cont,
			MaxPageFacts:    2,
			Ext:             json.RawMessage(`{"pin":"v1"}`),
		})
		if err != nil {
			t.Fatalf("PaginateResult(page %d) error = %v", pageNum, err)
		}
		if _, err := validator.ValidateResult(pageRes); err != nil {
			t.Fatalf("ValidateResult(page %d) error = %v", pageNum, err)
		}
		if pageRes.Page == nil {
			t.Fatalf("page %d: Page == nil, want non-nil", pageNum)
		}
		if pageRes.Page.PageIndex != pageNum || pageRes.Page.TotalFacts != 5 {
			t.Fatalf("page %d: unexpected metadata %+v", pageNum, pageRes.Page)
		}
		if !pageRes.Generation.ObservedAt.Equal(obs) || !pageRes.Generation.TrustedDeletion || pageRes.Generation.FreshnessHint != "fresh" {
			t.Fatalf("page %d: generation metadata not preserved: %+v", pageNum, pageRes.Generation)
		}
		reassembled = append(reassembled, pageRes.Facts...)
		if !pageRes.Page.More {
			if pageRes.Page.Cursor != "" {
				t.Fatalf("final page carried non-empty cursor")
			}
			break
		}
		if pageNum == 0 {
			savedToken = pageRes.Page.Cursor
		}
		cont = &collector.PageContinuation{Cursor: pageRes.Page.Cursor}
	}
	if len(reassembled) != 5 {
		t.Fatalf("reassembled %d facts, want 5", len(reassembled))
	}

	// Re-collected digest drift fails closed with ErrDigestMismatch.
	drifted := baseResult
	drifted.Facts = makeFacts(genID, 5, 16)
	drifted.Facts[0].Payload["blob"] = "DRIFTED"
	if _, err := paging.PaginateResult(drifted, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: savedToken},
	}); !errors.Is(err, paging.ErrDigestMismatch) {
		t.Fatalf("PaginateResult(drifted) error = %v, want ErrDigestMismatch", err)
	}

	// Lowered byte ceiling on resume fails closed with collector.ErrPageBoundExceeded.
	if _, err := paging.PaginateResult(baseResult, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: savedToken},
		MaxPageBytes: 400, // fits 1 fact, not the 2-fact resumed slice
	}); !errors.Is(err, collector.ErrPageBoundExceeded) {
		t.Fatalf("PaginateResult(lowered ceiling) error = %v, want collector.ErrPageBoundExceeded", err)
	}

	// Generation mismatch on resume fails closed with ErrInvalidCursor.
	otherGen := baseResult
	otherGen.Claim.GenerationID = "gen-other"
	if _, err := paging.PaginateResult(otherGen, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: savedToken},
	}); !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("PaginateResult(mismatched gen) error = %v, want ErrInvalidCursor", err)
	}

	// Partial state with no base statuses gets a standalone-valid warning status.
	partialRes := baseResult
	partialRes.State = collector.ResultPartial
	partialPage, err := paging.PaginateResult(partialRes, paging.Options{MaxPageFacts: 2})
	if err != nil {
		t.Fatalf("PaginateResult(partial) error = %v", err)
	}
	if _, err := validator.ValidateResult(partialPage); err != nil {
		t.Fatalf("ValidateResult(partial page) error = %v", err)
	}

	// Multi-page result on v1alpha1 fails closed.
	v1Res := baseResult
	v1Res.ProtocolVersion = collector.ProtocolVersionV1Alpha1
	if _, err := paging.PaginateResult(v1Res, paging.Options{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		MaxPageFacts:    2,
	}); !errors.Is(err, collector.ErrInvalidPage) {
		t.Fatalf("PaginateResult(v1alpha1 multi-page) error = %v, want collector.ErrInvalidPage", err)
	}

	// Single-page result leaves Page == nil and validates cleanly.
	singlePage, err := paging.PaginateResult(baseResult, paging.Options{})
	if err != nil {
		t.Fatalf("PaginateResult(single) error = %v", err)
	}
	if singlePage.Page != nil {
		t.Fatalf("single-page result unexpectedly set Page = %+v", singlePage.Page)
	}
	if _, err := validator.ValidateResult(singlePage); err != nil {
		t.Fatalf("ValidateResult(single page) error = %v", err)
	}
}

func TestPaginateResultEdgeCasesAndCustomStatusBuilder(t *testing.T) {
	t.Parallel()

	genID := "gen-edge-1"
	obs := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)

	// Non-pageable state returns untouched without Page.
	unchanged, err := paging.PaginateResult(collector.Result{
		State: collector.ResultUnchanged,
		Claim: testClaim(genID),
	}, paging.Options{
		GenerationID:    genID,
		ObservedAt:      obs,
		FreshnessHint:   "unchanged",
		TrustedDeletion: true,
	})
	if err != nil || unchanged.Page != nil || unchanged.Generation.ID != genID || !unchanged.Generation.TrustedDeletion {
		t.Fatalf("PaginateResult(unchanged) = %+v, %v", unchanged, err)
	}

	// Complete with zero facts leaves Page nil and produces a complete status.
	emptyRes, err := paging.PaginateResult(collector.Result{
		State: collector.ResultComplete,
		Claim: testClaim(genID),
	}, paging.Options{ObservedAt: obs})
	if err != nil || emptyRes.Page != nil || len(emptyRes.Statuses) != 1 || emptyRes.Statuses[0].Class != collector.StatusComplete {
		t.Fatalf("PaginateResult(empty) = %+v, %v", emptyRes, err)
	}

	// Custom StatusBuilder and existing StatusComplete fact-count rewrite.
	facts := makeFacts(genID, 3, 8)
	builtCustom := false
	customRes, err := paging.PaginateResult(collector.Result{
		State:      collector.ResultComplete,
		Claim:      testClaim(genID),
		Generation: collector.Generation{ID: genID, ObservedAt: obs},
		Facts:      facts,
		Statuses:   []collector.Status{{Class: collector.StatusComplete, FactCount: 99}},
	}, paging.Options{
		MaxPageFacts: 2,
		StatusBuilder: func(state collector.ResultState, pageFacts []collector.Fact, base []collector.Status) []collector.Status {
			builtCustom = true
			return []collector.Status{{Class: collector.StatusComplete, FactCount: len(pageFacts)}}
		},
	})
	if err != nil || !builtCustom || customRes.Statuses[0].FactCount != 2 {
		t.Fatalf("PaginateResult(custom StatusBuilder) = %+v, %v", customRes.Statuses, err)
	}

	// Default builder preserves existing statuses and updates StatusComplete.FactCount,
	// and appends warning status when ResultPartial has only StatusComplete.
	partialWithComplete, err := paging.PaginateResult(collector.Result{
		State:      collector.ResultPartial,
		Claim:      testClaim(genID),
		Generation: collector.Generation{ID: genID, ObservedAt: obs},
		Facts:      facts,
		Statuses:   []collector.Status{{Class: collector.StatusComplete, FactCount: 99}},
	}, paging.Options{MaxPageFacts: 2})
	if err != nil || len(partialWithComplete.Statuses) != 2 || partialWithComplete.Statuses[0].FactCount != 2 || !partialWithComplete.Statuses[1].Partial {
		t.Fatalf("PaginateResult(partial with complete status) = %+v, %v", partialWithComplete.Statuses, err)
	}

	// Resume guards: non-v1alpha3, non-pageable state, cursor without PageSizes.
	noPageSizesToken, err := paging.EncodeCursor(paging.Cursor{
		Version:      paging.CursorVersion,
		NextPage:     1,
		TotalFacts:   3,
		GenerationID: genID,
		Digest:       "sha256:abc",
		Offset:       2,
	})
	if err != nil {
		t.Fatalf("EncodeCursor(offset-only) error = %v", err)
	}
	if _, err := paging.PaginateResult(collector.Result{
		State: collector.ResultComplete,
		Claim: testClaim(genID),
		Facts: facts,
	}, paging.Options{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		Continuation:    &collector.PageContinuation{Cursor: noPageSizesToken},
	}); !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("resume on v1alpha1 error = %v, want ErrInvalidCursor", err)
	}
	if _, err := paging.PaginateResult(collector.Result{
		State: collector.ResultUnchanged,
		Claim: testClaim(genID),
	}, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: noPageSizesToken},
	}); !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("resume on unchanged error = %v, want ErrInvalidCursor", err)
	}
	if _, err := paging.PaginateResult(collector.Result{
		State: collector.ResultComplete,
		Claim: testClaim(genID),
		Facts: facts,
	}, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: noPageSizesToken},
	}); !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("resume without page_sizes error = %v, want ErrInvalidCursor", err)
	}

	// SplitFactsWithBounds errors: empty facts and exceeding maxPages.
	if _, err := paging.SplitFactsWithBounds(nil, paging.DefaultMaxPageBytes, 2, 1); !errors.Is(err, collector.ErrInvalidPage) {
		t.Fatalf("SplitFactsWithBounds(nil) error = %v, want ErrInvalidPage", err)
	}
	if _, err := paging.SplitFactsWithBounds(facts, paging.DefaultMaxPageBytes, 1, 1); !errors.Is(err, paging.ErrPageLimitExceeded) {
		t.Fatalf("SplitFactsWithBounds(exceeded maxPages) error = %v, want ErrPageLimitExceeded", err)
	}

	// EncodeCursor rejects wrong explicit version.
	if _, err := paging.EncodeCursor(paging.Cursor{Version: 99, NextPage: 1, TotalFacts: 1, GenerationID: "g", Digest: "d"}); !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("EncodeCursor(Version=99) error = %v, want ErrInvalidCursor", err)
	}
}
