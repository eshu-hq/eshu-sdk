// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	iamv1 "github.com/eshu-hq/eshu-sdk/factschema/iam/v1"
)

func Example() {
	principal := iamv1.Principal{
		AccountID:     "123456789012",
		Region:        "global",
		PrincipalARN:  "arn:aws:iam::123456789012:role/app-reader",
		PrincipalType: "role",
	}

	raw, err := json.Marshal(principal)
	if err != nil {
		panic(err)
	}
	var decoded iamv1.Principal
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("account=%s type=%s\n", decoded.AccountID, decoded.PrincipalType)
	// Output:
	// account=123456789012 type=role
}
