// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	securityfindingv1 "github.com/eshu-hq/eshu-sdk/factschema/securityfinding/v1"
)

func Example() {
	check := securityfindingv1.CloudTrustedAdvisorCheck{
		Provider:  "aws",
		AccountID: "123456789012",
		CheckID:   "s3-public-access",
		DedupKey:  "aws:123456789012:s3-public-access",
		Name:      "Amazon S3 Bucket Permissions",
		Status:    securityfindingv1.TrustedAdvisorStatusError,
		Source:    securityfindingv1.TrustedAdvisorSourceTACheck,
	}

	raw, err := json.Marshal(check)
	if err != nil {
		panic(err)
	}
	var decoded securityfindingv1.CloudTrustedAdvisorCheck
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("check=%s status=%s source=%s\n", decoded.CheckID, decoded.Status, decoded.Source)
	// Output:
	// check=s3-public-access status=ERROR source=ta_check
}
