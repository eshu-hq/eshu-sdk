// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	secretsiamv1 "github.com/eshu-hq/eshu-sdk/factschema/secretsiam/v1"
)

func Example() {
	irsa := secretsiamv1.EKSIRSAAnnotation{
		ServiceAccountJoinKey: "prod-us-east-1/payments/checkout-sa",
		RoleARN:               "arn:aws:iam::123456789012:role/checkout-irsa",
	}

	raw, err := json.Marshal(irsa)
	if err != nil {
		panic(err)
	}
	var decoded secretsiamv1.EKSIRSAAnnotation
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("sa=%s role=%s\n", decoded.ServiceAccountJoinKey, decoded.RoleARN)
	// Output:
	// sa=prod-us-east-1/payments/checkout-sa role=arn:aws:iam::123456789012:role/checkout-irsa
}
