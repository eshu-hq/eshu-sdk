// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package workflowv1_test

import (
	"fmt"
	"strconv"

	"github.com/eshu-hq/eshu-sdk/workflowv1"
)

func ExampleRouteFor() {
	if err := workflowv1.CheckVersion(strconv.Itoa(workflowv1.ProtocolVersion)); err != nil {
		panic(err)
	}
	route, ok := workflowv1.RouteFor(workflowv1.OpClaimNext)
	fmt.Println(ok, route.Method, route.Path)
	// Output:
	// true POST /workflow.v1/ClaimNext
}
