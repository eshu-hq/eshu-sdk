// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rowvalue_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract/rowvalue"
)

func Example() {
	row := map[string]any{
		"name":       "eshu-api",
		"count":      int64(3),
		"active":     true,
		"confidence": float32(0.5),
		"labels":     []any{"Service", 42, "Repository"},
	}
	fmt.Println(
		rowvalue.StringVal(row, "name"),
		rowvalue.IntVal(row, "count"),
		rowvalue.BoolVal(row, "active"),
		rowvalue.FloatVal(row, "confidence"),
		rowvalue.StringSliceVal(row, "labels"),
	)
	// Output:
	// eshu-api 3 true 0.5 [Service Repository]
}
