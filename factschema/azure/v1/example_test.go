// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	azurev1 "github.com/eshu-hq/eshu-sdk/factschema/azure/v1"
)

func Example() {
	obs := azurev1.TagObservation{
		ARMResourceID:        "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-prod/providers/Microsoft.Compute/virtualMachines/vm-1",
		NormalizedResourceID: "azure:vm:vm-1",
		ResourceType:         "microsoft.compute/virtualmachines",
		TagValueFingerprints: map[string]string{"env": "sha256:prod"},
	}

	raw, err := json.Marshal(obs)
	if err != nil {
		panic(err)
	}
	var decoded azurev1.TagObservation
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("id=%s tags=%d\n", decoded.NormalizedResourceID, len(decoded.TagValueFingerprints))
	// Output:
	// id=azure:vm:vm-1 tags=1
}
