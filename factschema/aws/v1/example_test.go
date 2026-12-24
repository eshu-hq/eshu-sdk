// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	awsv1 "github.com/eshu-hq/eshu-sdk/factschema/aws/v1"
)

func Example() {
	platform := awsv1.SSMHostPlatform{
		Partition:       "aws",
		AccountID:       "123456789012",
		Region:          "us-east-1",
		InstanceID:      "i-0123456789abcdef0",
		ResourceType:    "ec2_instance",
		SourceType:      awsv1.SSMHostPlatformSourceInventory,
		ObservationTime: "2026-06-09T15:00:00Z",
	}

	raw, err := json.Marshal(platform)
	if err != nil {
		panic(err)
	}
	var decoded awsv1.SSMHostPlatform
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("key=%s instance=%s\n", awsv1.SSMHostPlatformStableKey(decoded), decoded.InstanceID)
	// Output:
	// key=aws_ssm_host_platform/aws/123456789012/us-east-1/i-0123456789abcdef0/ssm_inventory instance=i-0123456789abcdef0
}
