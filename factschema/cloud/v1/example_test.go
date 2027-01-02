// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
)

func Example() {
	region := "us-east-1"
	res := cloudv1.Resource{
		Provider:     "aws",
		AccountID:    "123456789012",
		ResourceID:   "arn:aws:s3:::example-bucket",
		ResourceType: "aws_s3_bucket",
		Region:       &region,
	}

	raw, err := json.Marshal(res)
	if err != nil {
		panic(err)
	}
	var decoded cloudv1.Resource
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("provider=%s type=%s region=%s\n", decoded.Provider, decoded.ResourceType, *decoded.Region)
	// Output:
	// provider=aws type=aws_s3_bucket region=us-east-1
}
