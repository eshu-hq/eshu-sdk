// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package identity_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/factschema/identity"
)

func Example() {
	first := identity.StableID("aws_resource", map[string]any{
		"account_id": "123456789012",
		"arn":        "arn:aws:s3:::example-bucket",
	})
	second := identity.StableID("aws_resource", map[string]any{
		"arn":        "arn:aws:s3:::example-bucket",
		"account_id": "123456789012",
	})

	fmt.Printf("deterministic=%t non_empty=%t\n", first == second, len(first) > 0)
	// Output:
	// deterministic=true non_empty=true
}
