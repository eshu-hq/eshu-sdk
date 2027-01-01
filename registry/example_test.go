// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/registry"
)

func ExamplePublisherNamespaceGranted() {
	fmt.Println(registry.PublisherNamespaceGranted("dev.example.rulepack.s3", "example"))
	fmt.Println(registry.PublisherNamespaceGranted("dev.other.rulepack.s3", "example"))
	// Output:
	// true
	// false
}
