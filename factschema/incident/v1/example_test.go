// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	incidentv1 "github.com/eshu-hq/eshu-sdk/factschema/incident/v1"
)

func Example() {
	id := "PSVC123"
	kind := "service_reference"
	summary := "Checkout API"
	ref := incidentv1.ServiceReference{
		ID:      &id,
		Type:    &kind,
		Summary: &summary,
	}

	raw, err := json.Marshal(ref)
	if err != nil {
		panic(err)
	}
	var decoded incidentv1.ServiceReference
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s type=%s summary=%s\n", *decoded.ID, *decoded.Type, *decoded.Summary)
	// Output:
	// id=PSVC123 type=service_reference summary=Checkout API
}
