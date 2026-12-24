// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/status/shared"
)

// Added for the SDK port (eshu-sdk#143): direct tests for the clone,
// render, and JSON helpers core covers through the status root report,
// plus fact-evidence admission through RuntimeStatuses.

func TestCloneBackpressureAndJSON(t *testing.T) {
	t.Parallel()

	if CloneBackpressure(nil) != nil || RenderBackpressureLines(nil) != nil {
		t.Fatal("empty input must stay nil")
	}
	rows := []BackpressureSnapshot{
		{
			CollectorKind: "git", CollectorInstanceID: "b", SourceSystem: "git",
			OldestPendingAge: -time.Second, NextRetryDelay: 2 * time.Second,
			FailureClassCounts: []shared.NamedCount{{Name: "z", Count: 1}, {Name: "a", Count: 2}, {Name: " ", Count: 5}},
		},
		{CollectorKind: "aws", CollectorInstanceID: "a", SourceSystem: "aws", Pending: 3},
		{CollectorKind: "git", CollectorInstanceID: "a", SourceSystem: "gitlab"},
	}
	got := CloneBackpressure(rows)
	if got[0].CollectorKind != "aws" || got[1].CollectorInstanceID != "a" || got[2].CollectorInstanceID != "b" {
		t.Fatalf("sort order = %+v", got)
	}
	if got[2].OldestPendingAge != 0 || got[2].FailureClassCounts[1].Name != "a" {
		t.Fatalf("normalized row = %+v", got[2])
	}
	lines := RenderBackpressureLines(got)
	if len(lines) != 4 || !strings.Contains(lines[3], "failure_classes=a=2,z=1") {
		t.Fatalf("lines = %q", lines)
	}
	jsonRows := BackpressureJSONRows(rows)
	if len(jsonRows) != 3 || jsonRows[2].NextRetryDelaySeconds != 2 ||
		len(jsonRows[2].FailureClassCounts) != 3 {
		t.Fatalf("BackpressureJSONRows = %+v", jsonRows)
	}
	if got := BackpressureJSONRows(nil); len(got) != 0 {
		t.Fatalf("BackpressureJSONRows(nil) = %v", got)
	}
}

func TestGenerationDeadLetter(t *testing.T) {
	t.Parallel()

	snap := GenerationDeadLetterSnapshot{
		DeadLetter: -1, ReplayRequested: 2, ReplayAttempts: 3,
		OldestDeadLetterAge: -time.Second,
	}
	cloned := CloneGenerationDeadLetterSnapshot(snap)
	if cloned.DeadLetter != 0 || cloned.OldestDeadLetterAge != 0 || cloned.ReplayRequested != 2 {
		t.Fatalf("cloned = %+v", cloned)
	}
	line := RenderGenerationDeadLetterLine(GenerationDeadLetterSnapshot{DeadLetter: 1, OldestDeadLetterAge: time.Second})
	if !strings.Contains(line, "dead_letter=1") || !strings.Contains(line, "oldest=1s") {
		t.Errorf("line = %q", line)
	}
	out := GenerationDeadLetterJSONFrom(GenerationDeadLetterSnapshot{DeadLetter: 1, OldestDeadLetterAge: 2 * time.Second})
	if out.DeadLetter != 1 || out.OldestDeadLetterSeconds != 2 {
		t.Errorf("json = %+v", out)
	}
}

func TestVulnerabilitySources(t *testing.T) {
	t.Parallel()

	if RenderVulnerabilitySourceLines(nil) != nil {
		t.Fatal("empty input must render nil")
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rows := []VulnerabilitySourceState{
		{
			Source: "osv", ScopeID: "s", FreshnessState: "fresh", TerminalStatus: "ok",
			ResultCount: 3, WarningCount: 1, Ecosystem: "go",
			LastErrorClass: "throttled", NextRetryAt: ts, WindowStart: ts, UpdatedAt: ts,
		},
		{},
	}
	cloned := CloneVulnerabilitySourceStates(rows)
	cloned[0].Source = "mutated"
	if rows[0].Source != "osv" {
		t.Fatal("clone shares its backing array")
	}
	lines := RenderVulnerabilitySourceLines(rows)
	if len(lines) != 3 || !strings.Contains(lines[1], "ecosystem=go") ||
		!strings.Contains(lines[1], "error_class=throttled") ||
		!strings.Contains(lines[1], "next_retry_at=2026-01-02T03:04:05Z") ||
		strings.Contains(lines[2], "ecosystem=") {
		t.Fatalf("lines = %q", lines)
	}
	out := VulnerabilitySourcesJSON(rows)
	if len(out) != 2 || out[0].WindowStart != "2026-01-02T03:04:05Z" || out[1].UpdatedAt != "" {
		t.Fatalf("json = %+v", out)
	}
}

func TestCloneFactEvidenceAndRuntimeAdmission(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	evidence := []FactEvidence{
		{CollectorKind: " ", EvidenceSource: "facts", ObservationCount: 1},
		{CollectorKind: "git", EvidenceSource: " ", ObservationCount: 1},
		{CollectorKind: "git", EvidenceSource: "facts", ObservationCount: -1},
		{CollectorKind: "git", EvidenceSource: "facts", ObservationCount: 0},
		{CollectorKind: "git", EvidenceSource: EvidenceSourceCleanScan, ObservationCount: 0},
		{
			CollectorKind: "git", EvidenceSource: EvidenceSourceCleanScan, ObservationCount: 0, UpdatedAt: now,
			SourceSystems: []string{"git"},
		},
		{
			InstanceID: "git-1", CollectorKind: "git", EvidenceSource: "facts",
			ObservationCount: 4, LastObservedAt: now, SourceSystems: []string{"git"},
		},
	}
	cloned := CloneFactEvidence(evidence)
	cloned[5].SourceSystems[0] = "mutated"
	if evidence[5].SourceSystems[0] != "git" {
		t.Fatal("CloneFactEvidence shares SourceSystems")
	}

	statuses := RuntimeStatuses(Evidence{
		Instances: []InstanceSummary{
			{InstanceID: "git-inst", CollectorKind: "git", Enabled: true},
		},
		FactEvidence: evidence[5:],
	})
	found := map[string]bool{}
	for _, status := range statuses {
		found[status.InstanceID] = true
	}
	if !found["git-inst"] || !found["git-1"] {
		t.Fatalf("RuntimeStatuses = %+v, want coordinator + fact evidence rows", statuses)
	}
	// All malformed/zero-fact rows are admitted nowhere: a fact-evidence
	// only bundle yields no statuses at all.
	if got := RuntimeStatuses(Evidence{FactEvidence: evidence[:5]}); len(got) != 0 {
		t.Fatalf("malformed fact evidence admitted: %+v", got)
	}
}

func TestKnownKindsAndRuntimeLines(t *testing.T) {
	t.Parallel()

	kinds := KnownKinds()
	if len(kinds) == 0 || kinds[0] == "" {
		t.Fatalf("KnownKinds = %v", kinds)
	}
	if RenderRuntimeStatusLines(nil) != nil {
		t.Fatal("empty input must render nil")
	}
	lines := RenderRuntimeStatusLines([]RuntimeStatus{
		{
			InstanceID: "i1", CollectorKind: "git", StatusCategory: "observed",
			EvidenceSources: []string{"facts"}, SourceSystems: []string{"git"},
			Health: "healthy", ObservationCount: 3, LastFailureTerminal: true,
			LastFailureClass: "fetch_failed", LastFailureOperation: "clone",
			AcknowledgedFailure: &AcknowledgedFailure{FailureClass: "auth", FailureOperation: "list"},
		},
		{},
	})
	if len(lines) != 3 {
		t.Fatalf("lines = %q", lines)
	}
	for _, want := range []string{
		"source_systems=git", "health=healthy", "observations=3",
		"last_failure_class=fetch_failed", "acknowledged_failure_class=auth",
	} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("line %q missing %q", lines[1], want)
		}
	}
}
