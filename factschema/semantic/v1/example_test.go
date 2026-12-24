// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	semanticv1 "github.com/eshu-hq/eshu-sdk/factschema/semantic/v1"
)

func Example() {
	hint := semanticv1.CodeHint{
		HintID:             "hint-1",
		HintType:           "service_dependency",
		HintHash:           "sha256:0123456789abcdef",
		CorroborationState: "uncorroborated",
		PromotionPolicy:    "require_evidence",
		PolicyState:        "active",
		RedactionState:     "clean",
		FreshnessState:     "fresh",
	}

	raw, err := json.Marshal(hint)
	if err != nil {
		panic(err)
	}
	var decoded semanticv1.CodeHint
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s type=%s policy=%s\n", decoded.HintID, decoded.HintType, decoded.PromotionPolicy)
	// Output:
	// id=hint-1 type=service_dependency policy=require_evidence
}
