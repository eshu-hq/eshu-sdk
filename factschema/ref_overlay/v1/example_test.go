// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	refoverlayv1 "github.com/eshu-hq/eshu-sdk/factschema/ref_overlay/v1"
)

func Example() {
	obs := refoverlayv1.BranchObservation{
		RepoID:        "github.com/example/service",
		Ref:           "refs/heads/release/2026-06",
		RefKind:       refoverlayv1.RefKindBranch,
		Resolvability: refoverlayv1.ResolvabilityPinned,
	}

	raw, err := json.Marshal(obs)
	if err != nil {
		panic(err)
	}
	var decoded refoverlayv1.BranchObservation
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	sanitized := refoverlayv1.StripURLUserinfo("https://user:secret@git.example.invalid/org/repo.git")
	fmt.Printf("ref=%s kind=%s url=%s\n", decoded.Ref, decoded.RefKind, sanitized)
	// Output:
	// ref=refs/heads/release/2026-06 kind=branch url=https://git.example.invalid/org/repo.git
}
