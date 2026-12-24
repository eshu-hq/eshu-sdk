// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package scope

import (
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): the generation lifecycle
// shortcuts and terminal predicates core exercises through its
// storage/worker tests, plus the shard lookup and metadata copy.

func validGeneration(status GenerationStatus) ScopeGeneration {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return ScopeGeneration{
		GenerationID: "gen-1",
		ScopeID:      "scope-1",
		ObservedAt:   now,
		IngestedAt:   now,
		Status:       status,
		TriggerKind:  TriggerKindSnapshot,
	}
}

func TestGenerationLifecycleShortcuts(t *testing.T) {
	t.Parallel()

	pending := validGeneration(GenerationStatusPending)
	if pending.IsTerminal() || GenerationStatusPending.IsTerminal() {
		t.Fatal("pending must not be terminal")
	}
	active, err := pending.MarkActive()
	if err != nil || active.Status != GenerationStatusActive {
		t.Fatalf("MarkActive = %+v, %v", active, err)
	}
	if _, err := pending.MarkCompleted(); err == nil {
		t.Fatal("pending -> completed must be rejected")
	}
	failed, err := pending.MarkFailed()
	if err != nil || failed.Status != GenerationStatusFailed || !failed.IsTerminal() {
		t.Fatalf("MarkFailed = %+v, %v", failed, err)
	}
	completed, err := active.MarkCompleted()
	if err != nil || !completed.IsTerminal() || !GenerationStatusCompleted.IsTerminal() {
		t.Fatalf("MarkCompleted = %+v, %v", completed, err)
	}
	superseded, err := active.MarkSuperseded()
	if err != nil || !superseded.IsTerminal() || !GenerationStatusSuperseded.IsTerminal() {
		t.Fatalf("MarkSuperseded = %+v, %v", superseded, err)
	}
	if !GenerationStatusFailed.IsTerminal() || GenerationStatusActive.IsTerminal() {
		t.Fatal("terminal set must be superseded/completed/failed only")
	}
	if pending.Status != GenerationStatusPending {
		t.Fatal("lifecycle shortcuts must not mutate the receiver")
	}
}

func TestIngestionScopeMetadataCopy(t *testing.T) {
	t.Parallel()

	if got := (IngestionScope{}).MetadataCopy(); got != nil {
		t.Fatalf("empty metadata copy = %v, want nil", got)
	}
	s := IngestionScope{Metadata: map[string]string{"k": "v"}}
	copied := s.MetadataCopy()
	copied["k"] = "mutated"
	if s.Metadata["k"] != "v" {
		t.Fatal("MetadataCopy shares its map with the scope")
	}
}
