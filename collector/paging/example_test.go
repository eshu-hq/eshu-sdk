// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package paging_test

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/paging"
)

func Example() {
	obs := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	result := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha3,
		State:           collector.ResultComplete,
		Generation:      collector.Generation{ID: "gen-1", ObservedAt: obs},
		Facts: []collector.Fact{
			{Kind: "demo.item", StableKey: "b", Payload: map[string]any{"name": "b"}},
			{Kind: "demo.item", StableKey: "a", Payload: map[string]any{"name": "a"}},
			{Kind: "demo.item", StableKey: "c", Payload: map[string]any{"name": "c"}},
		},
	}

	page0, err := paging.PaginateResult(result, paging.Options{MaxPageFacts: 2})
	if err != nil {
		panic(err)
	}
	page1, err := paging.PaginateResult(result, paging.Options{
		Continuation: &collector.PageContinuation{Cursor: page0.Page.Cursor},
		MaxPageFacts: 2,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("page0=%d more=%t page1=%d more=%t\n",
		len(page0.Facts), page0.Page.More, len(page1.Facts), page1.Page.More)
	// Output:
	// page0=2 more=true page1=1 more=false
}
