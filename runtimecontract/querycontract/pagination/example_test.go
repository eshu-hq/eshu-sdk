// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package pagination_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract/pagination"
)

func Example() {
	meta := pagination.OffsetExact(50, 50, 0, 120, true, "count_security_findings")
	fmt.Println(meta.Mode, meta.TotalPages, meta.CurrentPage, meta.HasMore, meta.NextArgs["offset"])
	// Output:
	// offset 3 1 true 50
}
