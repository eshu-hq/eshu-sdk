// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package truth_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

func ExampleEvidence_Validate() {
	evidence := truth.Evidence{
		Kind:       "deployment",
		Confidence: 0.9,
		Citation: truth.Citation{
			RepoID:       "repo-1",
			RelativePath: "deploy/app.yaml",
			StartLine:    1,
			EndLine:      4,
			ContentHash:  "sha256:abc",
			CommitSHA:    "deadbeef",
		},
		Provenance: truth.Provenance{Basis: truth.ProvenanceBasisSourceContent},
	}
	fmt.Println(evidence.Validate() == nil)

	invalid := truth.Evidence{Kind: "deployment", Confidence: 2}
	fmt.Println(invalid.Validate() != nil)

	// Output:
	// true
	// true
}
