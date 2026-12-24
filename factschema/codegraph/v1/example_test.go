// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	codegraphv1 "github.com/eshu-hq/eshu-sdk/factschema/codegraph/v1"
)

func Example() {
	ref := codegraphv1.GitRef{
		Name:      "refs/heads/main",
		Kind:      "branch",
		HeadSHA:   "0123456789abcdef0123456789abcdef01234567",
		IsDefault: true,
	}

	raw, err := json.Marshal(ref)
	if err != nil {
		panic(err)
	}
	var decoded codegraphv1.GitRef
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("name=%s kind=%s default=%t\n", decoded.Name, decoded.Kind, decoded.IsDefault)
	// Output:
	// name=refs/heads/main kind=branch default=true
}
