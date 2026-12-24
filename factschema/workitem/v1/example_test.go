// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	workitemv1 "github.com/eshu-hq/eshu-sdk/factschema/workitem/v1"
)

func Example() {
	key := "PLAT"
	meta := workitemv1.WorkItemProjectMetadata{
		Provider:   "jira",
		ProjectKey: &key,
	}

	raw, err := json.Marshal(meta)
	if err != nil {
		panic(err)
	}
	var decoded workitemv1.WorkItemProjectMetadata
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("provider=%s project_key=%s\n", decoded.Provider, *decoded.ProjectKey)
	// Output:
	// provider=jira project_key=PLAT
}
