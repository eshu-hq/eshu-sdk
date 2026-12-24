// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	documentationv1 "github.com/eshu-hq/eshu-sdk/factschema/documentation/v1"
)

func Example() {
	display := "Engineering Runbooks"
	src := documentationv1.Source{
		SourceID:     "docs:runbooks",
		SourceSystem: "confluence",
		ExternalID:   "SPACE-OPS",
		DisplayName:  &display,
	}

	raw, err := json.Marshal(src)
	if err != nil {
		panic(err)
	}
	var decoded documentationv1.Source
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s system=%s display=%s\n", decoded.SourceID, decoded.SourceSystem, *decoded.DisplayName)
	// Output:
	// id=docs:runbooks system=confluence display=Engineering Runbooks
}
