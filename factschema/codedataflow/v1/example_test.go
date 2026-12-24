// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	codedataflowv1 "github.com/eshu-hq/eshu-sdk/factschema/codedataflow/v1"
)

func Example() {
	repoID := "github.com/example/service"
	reason := "completed"
	scanned := codedataflowv1.DataflowScanned{
		RepoID: &repoID,
		Reason: &reason,
	}

	raw, err := json.Marshal(scanned)
	if err != nil {
		panic(err)
	}
	var decoded codedataflowv1.DataflowScanned
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("repo=%s reason=%s\n", *decoded.RepoID, *decoded.Reason)
	// Output:
	// repo=github.com/example/service reason=completed
}
