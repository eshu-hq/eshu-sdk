// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package v1_test

import (
	"encoding/json"
	"fmt"

	k8sv1 "github.com/eshu-hq/eshu-sdk/factschema/kuberneteslive/v1"
)

func Example() {
	clusterID := "prod-us-east-1"
	nsName := "payments"
	ns := k8sv1.Namespace{
		ObjectID:  "k8s:prod-us-east-1:namespace:payments",
		ClusterID: &clusterID,
		Namespace: &nsName,
		Labels:    map[string]string{"env": "production"},
	}

	raw, err := json.Marshal(ns)
	if err != nil {
		panic(err)
	}
	var decoded k8sv1.Namespace
	if err := json.Unmarshal(raw, &decoded); err != nil {
		panic(err)
	}
	fmt.Printf("object=%s namespace=%s env=%s\n", decoded.ObjectID, *decoded.Namespace, decoded.Labels["env"])
	// Output:
	// object=k8s:prod-us-east-1:namespace:payments namespace=payments env=production
}
