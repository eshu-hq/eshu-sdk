// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package shard

import "testing"

// Added for the SDK port (eshu-sdk#143): direct test for the shard
// lookup core covers through its org-stream callers.

func TestFor(t *testing.T) {
	t.Parallel()

	shards := Partition("scope:org:acme", "acme", []string{"acme/web", "acme/api"})
	if len(shards) == 0 {
		t.Fatal("Partition returned no shards")
	}
	leaf, ok := For(shards, "ACME/Web")
	if !ok || leaf.ScopeID != shards[0].ScopeID {
		t.Fatalf("For(acme/web) = %+v, %v", leaf, ok)
	}
	if _, ok := For(shards, "acme/missing"); ok {
		t.Error("For(missing) must report false")
	}
	if _, ok := For(shards, "  "); ok {
		t.Error("For(blank) must report false")
	}
	if _, ok := For(nil, "acme/web"); ok {
		t.Error("For with no shards must report false")
	}
}
