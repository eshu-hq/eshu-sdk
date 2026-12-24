// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	sbomv1 "github.com/eshu-hq/eshu-sdk/factschema/sbom/v1"
)

func Example() {
	name := "stdlib"
	version := "1.26.12"
	comp := sbomv1.Component{
		DocumentID: "sbom:doc:1",
		Name:       &name,
		Version:    &version,
	}

	raw, err := json.Marshal(comp)
	if err != nil {
		panic(err)
	}
	var decoded sbomv1.Component
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("doc=%s name=%s version=%s\n", decoded.DocumentID, *decoded.Name, *decoded.Version)
	// Output:
	// doc=sbom:doc:1 name=stdlib version=1.26.12
}
