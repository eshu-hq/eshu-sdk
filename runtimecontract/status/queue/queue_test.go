// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package queue

import (
	"strings"
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): direct tests for the clone,
// ordering, and rendering contract core covers via the status root.

func TestCloneBlockagesOrderingAndFiltering(t *testing.T) {
	t.Parallel()

	rows := []Blockage{
		{Stage: " ", Blocked: 99},
		{Stage: "reducer", Domain: "b", ConflictKey: "k2", Blocked: 5, OldestAge: -time.Second},
		{Stage: "reducer", Domain: "a", ConflictKey: "k1", Blocked: 5, OldestAge: time.Minute},
		{Stage: "projector", Domain: "a", Blocked: 5, OldestAge: time.Minute},
		{Stage: "reducer", Domain: "a", ConflictKey: "k0", Blocked: 5, OldestAge: time.Minute},
		{Stage: "ingest", Blocked: 9},
		{Stage: "reducer", Domain: "a", ConflictKey: "k0", ConflictDomain: "x", Blocked: 5, OldestAge: time.Minute},
	}
	got := CloneBlockages(rows)
	if len(got) != 6 {
		t.Fatalf("CloneBlockages kept %d rows, want 6: %v", len(got), got)
	}
	if got[0].Stage != "ingest" {
		t.Errorf("first = %q, want highest Blocked first", got[0].Stage)
	}
	// Among the Blocked=5, OldestAge=1m rows: stage, then domain, then key.
	if got[1].Stage != "projector" || got[2].ConflictKey != "k0" || got[4].ConflictKey != "k1" {
		t.Errorf("tie order = %+v", got[1:5])
	}
	if got[5].OldestAge != 0 {
		t.Errorf("negative age normalized to %v, want 0", got[5].OldestAge)
	}
	if rows[1].OldestAge != -time.Second {
		t.Error("CloneBlockages mutated its input")
	}
}

func TestRenderBlockageLines(t *testing.T) {
	t.Parallel()

	if got := RenderBlockageLines(nil); got != nil {
		t.Fatalf("empty = %v, want nil", got)
	}
	lines := RenderBlockageLines([]Blockage{
		{Stage: "reducer", Domain: "d", ConflictDomain: "cd", ConflictKey: "k", Blocked: 2, OldestAge: time.Second},
		{Stage: "reducer", HolderDomain: "holder", Blocked: 1},
	})
	if len(lines) != 3 || lines[0] != "Blocked queue work:" {
		t.Fatalf("lines = %q", lines)
	}
	if !strings.Contains(lines[1], "blocked=2") || strings.Contains(lines[1], "holder_domain") {
		t.Errorf("line1 = %q", lines[1])
	}
	if !strings.Contains(lines[2], "holder_domain=holder") {
		t.Errorf("line2 = %q", lines[2])
	}
}

func TestCloneFailureAndText(t *testing.T) {
	t.Parallel()

	if CloneFailure(nil) != nil || FailureText(nil) != "" {
		t.Fatal("nil snapshot must stay nil/empty")
	}
	snap := &FailureSnapshot{Stage: "s", Domain: "d", Status: "failed", FailureClass: "boom"}
	cloned := CloneFailure(snap)
	cloned.Stage = "mutated"
	if snap.Stage != "s" {
		t.Fatal("CloneFailure shares state with the original")
	}
	if got := FailureText(snap); got != "stage=s domain=d status=failed class=boom" {
		t.Errorf("FailureText = %q", got)
	}
	snap.FailureMessage = "  msg  "
	snap.FailureDetails = strings.Repeat("x", 300)
	got := FailureText(snap)
	if !strings.Contains(got, `message="msg"`) || !strings.Contains(got, "...") {
		t.Errorf("FailureText = %q, want trimmed message and truncated details", got)
	}
}
