// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	runtimev1 "github.com/eshu-hq/eshu-sdk/factschema/runtimedeclaration/v1"
)

func Example() {
	ver := runtimev1.Version{
		RepoID:       "github.com/example/service",
		RelativePath: "go.mod",
		ScopeDir:     ".",
		LineNumber:   3,
		OrderIndex:   0,
		SourceKind:   "go_mod",
		Runtime:      "go",
		RawSpec:      "1.26.12",
		SpecKind:     runtimev1.SpecKindExact,
	}

	raw, err := json.Marshal(ver)
	if err != nil {
		panic(err)
	}
	var decoded runtimev1.Version
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("runtime=%s spec=%s kind=%s\n", decoded.Runtime, decoded.RawSpec, decoded.SpecKind)
	// Output:
	// runtime=go spec=1.26.12 kind=exact
}
