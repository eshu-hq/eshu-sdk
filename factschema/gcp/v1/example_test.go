// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	gcpv1 "github.com/eshu-hq/eshu-sdk/factschema/gcp/v1"
)

func Example() {
	obs := gcpv1.TagObservation{
		FullResourceName:     "//compute.googleapis.com/projects/demo-proj/zones/us-central1-a/instances/web-1",
		AssetType:            "compute.googleapis.com/Instance",
		TagValueFingerprints: map[string]string{"env": "sha256:prod"},
	}

	raw, err := json.Marshal(obs)
	if err != nil {
		panic(err)
	}
	var decoded gcpv1.TagObservation
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("asset=%s tags=%d\n", decoded.AssetType, len(decoded.TagValueFingerprints))
	// Output:
	// asset=compute.googleapis.com/Instance tags=1
}
