// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package resultshape_test

import (
	"context"
	"fmt"

	"github.com/eshu-hq/eshu-sdk/wirecontract/resultshape"
)

func ExampleParse() {
	mode, err := resultshape.Parse("STRUCTURED")
	fmt.Println(mode, err)

	_, err = resultshape.Parse("triple")
	fmt.Println(err)
	// Output:
	// structured <nil>
	// unknown MCP result shape "triple" (want dual or structured)
}

func ExampleWithOverride() {
	ctx := resultshape.WithOverride(context.Background(), resultshape.Structured)
	mode, ok := resultshape.FromContext(ctx)
	fmt.Println(mode, ok)

	_, ok = resultshape.FromContext(context.Background())
	fmt.Println(ok)
	// Output:
	// structured true
	// false
}

func ExampleOrDual() {
	fmt.Println(resultshape.OrDual(resultshape.Mode("")), resultshape.OrDual(resultshape.Structured))
	// Output: dual structured
}
