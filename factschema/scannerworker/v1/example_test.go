// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	scannerworkerv1 "github.com/eshu-hq/eshu-sdk/factschema/scannerworker/v1"
)

func Example() {
	warn := scannerworkerv1.Warning{
		Analyzer:          "os_package",
		TargetKind:        "oci_image",
		TargetLocatorHash: "sha256:abcdef0123456789",
		Reason:            "empty_layer_manifest",
		WarningClass:      "incomplete_coverage",
		AnalysisStatus:    "partial",
		CoverageStatus:    "degraded",
	}

	raw, err := json.Marshal(warn)
	if err != nil {
		panic(err)
	}
	var decoded scannerworkerv1.Warning
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("analyzer=%s status=%s coverage=%s\n", decoded.Analyzer, decoded.AnalysisStatus, decoded.CoverageStatus)
	// Output:
	// analyzer=os_package status=partial coverage=degraded
}
