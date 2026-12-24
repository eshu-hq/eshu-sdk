// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	codeownersv1 "github.com/eshu-hq/eshu-sdk/factschema/codeowners/v1"
)

func Example() {
	rule := codeownersv1.Ownership{
		RepoID:     "github.com/example/service",
		SourcePath: ".github/CODEOWNERS",
		Pattern:    "/cmd/",
		Owners:     []string{"@example/platform"},
		OrderIndex: 0,
	}

	raw, err := json.Marshal(rule)
	if err != nil {
		panic(err)
	}
	var decoded codeownersv1.Ownership
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("pattern=%s owners=%v\n", decoded.Pattern, decoded.Owners)
	// Output:
	// pattern=/cmd/ owners=[@example/platform]
}
