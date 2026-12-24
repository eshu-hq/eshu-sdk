// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	submodulev1 "github.com/eshu-hq/eshu-sdk/factschema/submodule/v1"
)

func Example() {
	sha := "0123456789abcdef0123456789abcdef01234567"
	pin := submodulev1.Pin{
		ParentRepoID:  "github.com/example/platform",
		SubmodulePath: "third_party/proto",
		PinnedSHA:     &sha,
	}

	raw, err := json.Marshal(pin)
	if err != nil {
		panic(err)
	}
	var decoded submodulev1.Pin
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("parent=%s path=%s pinned=%t\n", decoded.ParentRepoID, decoded.SubmodulePath, decoded.PinnedSHA != nil)
	// Output:
	// parent=github.com/example/platform path=third_party/proto pinned=true
}
