// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	tfstatev1 "github.com/eshu-hq/eshu-sdk/factschema/terraformstate/v1"
)

func Example() {
	sensitive := false
	out := tfstatev1.Output{
		Name:      "vpc_id",
		Sensitive: &sensitive,
	}

	raw, err := json.Marshal(out)
	if err != nil {
		panic(err)
	}
	var decoded tfstatev1.Output
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	types := tfstatev1.DriftAllowlistResourceTypes()
	fmt.Printf("output=%s sensitive=%t allowlisted_types=%t\n",
		decoded.Name, *decoded.Sensitive, len(types) > 0)
	// Output:
	// output=vpc_id sensitive=false allowlisted_types=true
}
