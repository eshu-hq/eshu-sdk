// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry_test

import (
	"testing"

	"github.com/eshu-hq/eshu-sdk/registry"
)

func TestPublisherNamespaceGranted(t *testing.T) {
	t.Parallel()

	cases := []struct {
		componentID string
		publisher   string
		want        bool
	}{
		{"acme.rulepack.s3", "acme", true},
		{"dev.acme.rulepack.s3", "acme", true},
		{"eshu.rulepack.aws", "eshu-hq", true},
		{"dev.eshu.rulepack.aws", "eshu-hq", true},
		{"eshu-hq.rulepack.aws", "eshu-hq", true},
		{"dev.eshu-hq.rulepack.aws", "eshu-hq", true},
		{"evil.eshu-hq.rulepack", "eshu-hq", false},
		{"other.rulepack.s3", "acme", false},
		{"barename", "acme", false},
		{"", "acme", false},
		{"acme.pack", "", false},
	}
	for _, tc := range cases {
		got := registry.PublisherNamespaceGranted(tc.componentID, tc.publisher)
		if got != tc.want {
			t.Errorf("PublisherNamespaceGranted(%q, %q) = %v, want %v", tc.componentID, tc.publisher, got, tc.want)
		}
		err := registry.ValidatePublisherNamespace(tc.componentID, tc.publisher)
		if (err == nil) != tc.want {
			t.Errorf("ValidatePublisherNamespace(%q, %q) err = %v, want ok=%v", tc.componentID, tc.publisher, err, tc.want)
		}
	}
}
