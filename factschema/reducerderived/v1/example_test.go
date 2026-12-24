// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	reducerderivedv1 "github.com/eshu-hq/eshu-sdk/factschema/reducerderived/v1"
)

func Example() {
	finding := reducerderivedv1.CodeDriftedFinding{
		ReducerDomain: "code_drift",
		IntentID:      "intent-1",
		ScopeID:       "repo-1",
		GenerationID:  "gen-1",
		SourceSystem:  "eshu-reducer",
		Cause:         "near_duplicate_clone",
		FindingID:     "finding-1",
		RepoID:        "repo-1",
		Similarity:    0.92,
		Threshold:     0.85,
		SharedBands:   8,
		TruthLevel:    "exact",
		Evidence:      []map[string]any{{"kind": "minhash"}},
		SourceLayers:  []string{"codegraph"},
	}

	raw, err := json.Marshal(finding)
	if err != nil {
		panic(err)
	}
	var decoded reducerderivedv1.CodeDriftedFinding
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("finding=%s similarity=%.2f truth=%s\n", decoded.FindingID, decoded.Similarity, decoded.TruthLevel)
	// Output:
	// finding=finding-1 similarity=0.92 truth=exact
}
