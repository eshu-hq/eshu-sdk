// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package edgetype

import "testing"

// TestRegistryCompleteness replaces core's coverage_schema_test.go sweep
// (which scans core production Cypher and stays in core): every
// registered edge type must be non-empty, unique, and discoverable
// through IsRegistered, and unknown values must not register.
func TestRegistryCompleteness(t *testing.T) {
	t.Parallel()

	all := All()
	if len(all) == 0 {
		t.Fatal("All() returned no edge types")
	}
	seen := make(map[EdgeType]struct{}, len(all))
	for _, et := range all {
		if et.String() == "" {
			t.Error("All() contains an empty EdgeType")
		}
		if _, dup := seen[et]; dup {
			t.Errorf("All() contains duplicate EdgeType %q", et)
		}
		seen[et] = struct{}{}
		if !IsRegistered(et.String()) {
			t.Errorf("IsRegistered(%q) = false for a registered type", et)
		}
	}
	if IsRegistered("NOT_A_REAL_EDGE_TYPE") {
		t.Error("IsRegistered(NOT_A_REAL_EDGE_TYPE) = true, want false")
	}
	if IsRegistered("") {
		t.Error(`IsRegistered("") = true, want false`)
	}
}
