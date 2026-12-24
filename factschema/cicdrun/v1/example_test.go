// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	cicdrunv1 "github.com/eshu-hq/eshu-sdk/factschema/cicdrun/v1"
)

func Example() {
	name := "build-tarball"
	artifact := cicdrunv1.Artifact{
		Provider:     "github_actions",
		RunID:        "9001",
		ArtifactName: &name,
	}

	raw, err := json.Marshal(artifact)
	if err != nil {
		panic(err)
	}
	var decoded cicdrunv1.Artifact
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("provider=%s run=%s artifact=%s\n", decoded.Provider, decoded.RunID, *decoded.ArtifactName)
	// Output:
	// provider=github_actions run=9001 artifact=build-tarball
}
