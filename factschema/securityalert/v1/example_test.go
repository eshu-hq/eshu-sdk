// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	securityalertv1 "github.com/eshu-hq/eshu-sdk/factschema/securityalert/v1"
)

func Example() {
	cov := securityalertv1.ScanningCoverage{
		AlertKind:               securityalertv1.ScanningAlertKindCodeScanning,
		Provider:                "github",
		CollectionCoverageState: securityalertv1.ScanningCoverageStateComplete,
		CollectionTruncated:     false,
	}

	raw, err := json.Marshal(cov)
	if err != nil {
		panic(err)
	}
	var decoded securityalertv1.ScanningCoverage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("kind=%s provider=%s state=%s\n", decoded.AlertKind, decoded.Provider, decoded.CollectionCoverageState)
	// Output:
	// kind=code_scanning provider=github state=complete
}
