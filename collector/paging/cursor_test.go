// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package paging_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/paging"
)

func TestDecodeCursorRejectsPageSizesOverflow(t *testing.T) {
	t.Parallel()

	// On 64-bit platforms, MaxInt64 + MaxInt64 + 7 wraps modulo 2^64 to 5,
	// matching total_facts unless overflow is checked before accumulation.
	overflowPayload := fmt.Sprintf(
		`{"version":2,"next_page":1,"total_facts":5,"generation_id":"gen-1","digest":"sha256:deadbeef","page_sizes":[%d,%d,7]}`,
		int64(math.MaxInt64),
		int64(math.MaxInt64),
	)
	overflowToken := base64.RawURLEncoding.EncodeToString([]byte(overflowPayload))

	_, err := paging.DecodeCursor(overflowToken)
	if !errors.Is(err, paging.ErrInvalidCursor) {
		t.Fatalf("DecodeCursor(overflow page_sizes) error = %v, want ErrInvalidCursor", err)
	}

	// Positive pair: valid page_sizes summing to total_facts decodes cleanly.
	validPayload := `{"version":2,"next_page":1,"total_facts":5,"generation_id":"gen-1","digest":"sha256:deadbeef","page_sizes":[2,2,1]}`
	validToken := base64.RawURLEncoding.EncodeToString([]byte(validPayload))
	got, err := paging.DecodeCursor(validToken)
	if err != nil {
		t.Fatalf("DecodeCursor(valid page_sizes) error = %v, want nil", err)
	}
	if got.TotalFacts != 5 || len(got.PageSizes) != 3 {
		t.Fatalf("DecodeCursor(valid) = %+v, want total_facts=5 and 3 pages", got)
	}
}

func TestPaginateResultEnforcesMaxPagesOnResume(t *testing.T) {
	t.Parallel()

	genID := "gen-max-pages-1"
	obs := time.Date(2026, 12, 26, 4, 0, 0, 0, time.UTC)
	baseResult := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		State:           collector.ResultComplete,
		Claim:           testClaim(genID),
		Generation: collector.Generation{
			ID:         genID,
			ObservedAt: obs,
		},
		Facts: makeFacts(genID, 4, 16),
	}

	page0, err := paging.PaginateResult(baseResult, paging.Options{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		MaxPageFacts:    1,
		MaxPages:        4,
	})
	if err != nil {
		t.Fatalf("PaginateResult(page 0) error = %v", err)
	}
	if page0.Page == nil || !page0.Page.More {
		t.Fatalf("page 0 Page = %+v, want continuation cursor", page0.Page)
	}

	// Lowered MaxPages on resume must fail closed with ErrPageLimitExceeded.
	_, err = paging.PaginateResult(baseResult, paging.Options{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		Continuation:    &collector.PageContinuation{Cursor: page0.Page.Cursor},
		MaxPages:        2,
	})
	if !errors.Is(err, paging.ErrPageLimitExceeded) {
		t.Fatalf("PaginateResult(resume MaxPages=2 on 4-page cursor) error = %v, want ErrPageLimitExceeded", err)
	}

	// Positive pair: resuming with MaxPages >= cursor page count succeeds.
	page1, err := paging.PaginateResult(baseResult, paging.Options{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		Continuation:    &collector.PageContinuation{Cursor: page0.Page.Cursor},
		MaxPages:        4,
	})
	if err != nil {
		t.Fatalf("PaginateResult(resume MaxPages=4) error = %v, want nil", err)
	}
	if page1.Page == nil || page1.Page.PageIndex != 1 {
		t.Fatalf("page 1 metadata = %+v, want PageIndex=1", page1.Page)
	}
}

type countingMarshaler struct {
	value string
	calls *atomic.Int64
}

func (c countingMarshaler) MarshalJSON() ([]byte, error) {
	c.calls.Add(1)
	return json.Marshal(c.value)
}

func TestCanonicalFactOrderOnlyMarshalsTiedRuns(t *testing.T) {
	t.Parallel()

	obs := time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)

	var uniqueCalls atomic.Int64
	uniqueFacts := []collector.Fact{
		{Kind: "b", StableKey: "2", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "2", calls: &uniqueCalls}}},
		{Kind: "a", StableKey: "1", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "1", calls: &uniqueCalls}}},
		{Kind: "a", StableKey: "2", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "3", calls: &uniqueCalls}}},
	}
	orderedUnique := paging.CanonicalFactOrder(uniqueFacts)
	if uniqueCalls.Load() != 0 {
		t.Fatalf("CanonicalFactOrder marshaled %d unique facts, want 0", uniqueCalls.Load())
	}
	if orderedUnique[0].Kind != "a" || orderedUnique[0].StableKey != "1" ||
		orderedUnique[1].Kind != "a" || orderedUnique[1].StableKey != "2" ||
		orderedUnique[2].Kind != "b" || orderedUnique[2].StableKey != "2" {
		t.Fatalf("unexpected order for unique facts: %+v", orderedUnique)
	}

	var tiedCalls atomic.Int64
	var untiedCalls atomic.Int64
	mixedFacts := []collector.Fact{
		{Kind: "c", StableKey: "solo", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "solo", calls: &untiedCalls}}},
		{Kind: "a", StableKey: "dup", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "z", calls: &tiedCalls}}},
		{Kind: "a", StableKey: "dup", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "a", calls: &tiedCalls}}},
		{Kind: "b", StableKey: "dup2", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "m", calls: &tiedCalls}}},
		{Kind: "b", StableKey: "dup2", ObservedAt: obs, Payload: map[string]any{"v": countingMarshaler{value: "b", calls: &tiedCalls}}},
	}
	orderedMixed := paging.CanonicalFactOrder(mixedFacts)
	if untiedCalls.Load() != 0 {
		t.Fatalf("CanonicalFactOrder marshaled untied fact %d times, want 0", untiedCalls.Load())
	}
	if tiedCalls.Load() != 4 {
		t.Fatalf("CanonicalFactOrder marshaled tied facts %d times, want 4", tiedCalls.Load())
	}
	if orderedMixed[0].Payload["v"].(countingMarshaler).value != "a" ||
		orderedMixed[1].Payload["v"].(countingMarshaler).value != "z" ||
		orderedMixed[2].Payload["v"].(countingMarshaler).value != "b" ||
		orderedMixed[3].Payload["v"].(countingMarshaler).value != "m" ||
		orderedMixed[4].Kind != "c" {
		t.Fatalf("unexpected tie-broken order: %+v", orderedMixed)
	}
}
