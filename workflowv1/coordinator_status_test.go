// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package workflowv1

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func validCoordinatorStatusSnapshot() CoordinatorStatusSnapshot {
	now := time.Now().UTC().Truncate(time.Second)
	return CoordinatorStatusSnapshot{
		CollectorInstances:      []CollectorInstance{validCollectorInstance()},
		RunStatusCounts:         []NamedCount{{Name: "complete", Count: 3}},
		WorkItemStatusCounts:    []NamedCount{{Name: "pending", Count: 4}},
		CompletenessCounts:      []NamedCount{{Name: "complete", Count: 2}},
		ActiveClaims:            5,
		OverdueClaims:           1,
		OldestPendingAgeSeconds: 42.5,
		RecentFailures: &CoordinatorRecentFailures{
			WindowSeconds:       1800,
			FailedRuns:          1,
			BlockedCompleteness: 2,
			TerminalWorkItems:   3,
		},
		CollectorBackpressure: []CollectorBackpressureRow{{
			CollectorKind:           "jira",
			CollectorInstanceID:     "jira-primary",
			SourceSystem:            "jira.example.com",
			Pending:                 4,
			Claimed:                 1,
			Retrying:                2,
			TerminalFailed:          1,
			Expired:                 0,
			ActiveClaims:            1,
			OverdueClaims:           0,
			OldestPendingAgeSeconds: 42.5,
			FailureClassCounts:      []NamedCount{{Name: "rate_limited", Count: 2}},
		}},
		UnresolvedTerminalFailures: []UnresolvedTerminalFailure{{
			CollectorKind:    "jira",
			InstanceID:       "jira-primary",
			ScopeID:          "scope-1",
			WorkItemID:       "work-1",
			FailureClass:     "auth",
			FailureOperation: "search",
			ObservedAt:       now,
		}},
		RegistryCollectors: []RegistryCollectorWorkCounts{{
			CollectorKind:              "oci_registry",
			ConfiguredInstances:        1,
			ActiveScopes:               3,
			RecentCompletedGenerations: 7,
			RetryableFailures:          1,
			TerminalFailures:           0,
			LastCompletedAt:            now,
		}},
		RegistryMetadataTargets: []RegistryMetadataEcosystemCounts{{
			Ecosystem: "npm", Planned: 10, Completed: 8, Stale: 1, Failed: 1, RateLimited: 0,
		}},
		AsOf: now,
	}
}

func TestCoordinatorStatusSnapshotRoute(t *testing.T) {
	route, ok := RouteFor(OpCoordinatorStatusSnapshot)
	if !ok {
		t.Fatal("CoordinatorStatusSnapshot has no route")
	}
	if route.Method != "POST" || route.Path != "/workflow.v1/CoordinatorStatusSnapshot" {
		t.Fatalf("route = %+v", route)
	}
}

func TestCoordinatorStatusSnapshotRoundTrip(t *testing.T) {
	snapshot := validCoordinatorStatusSnapshot()
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var decoded CoordinatorStatusSnapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatal(err)
	}
	if decoded.ActiveClaims != 5 || decoded.CollectorBackpressure[0].Pending != 4 ||
		decoded.UnresolvedTerminalFailures[0].WorkItemID != "work-1" ||
		decoded.RegistryMetadataTargets[0].Ecosystem != "npm" ||
		decoded.RecentFailures == nil || decoded.RecentFailures.FailedRuns != 1 {
		t.Fatalf("round trip = %+v", decoded)
	}
	// An empty snapshot with only as_of is valid: every aggregate is absent.
	if err := (CoordinatorStatusSnapshot{AsOf: time.Now()}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCoordinatorStatusSnapshotRequestValidate(t *testing.T) {
	if err := (CoordinatorStatusSnapshotRequest{}).Validate(); err != nil {
		t.Fatal(err)
	}
	if got := (CoordinatorStatusSnapshotRequest{}).EffectiveRecentFailureWindowSeconds(); got != DefaultRecentFailureWindowSeconds {
		t.Fatalf("default window = %d", got)
	}
	if got := (CoordinatorStatusSnapshotRequest{RecentFailureWindowSeconds: 60}).EffectiveRecentFailureWindowSeconds(); got != 60 {
		t.Fatalf("window = %d, want 60", got)
	}
	valid := CoordinatorStatusSnapshotRequest{
		RecentFailureWindowSeconds: 900,
		TerminalFailureCutoffs: []TerminalFailureCutoff{{
			CollectorKind: "jira", InstanceID: "jira-primary", Cutoff: time.Now(),
		}},
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (CoordinatorStatusSnapshotRequest{RecentFailureWindowSeconds: -1}).Validate(), "recent_failure_window_seconds")
	wantErrContaining(t, (CoordinatorStatusSnapshotRequest{
		TerminalFailureCutoffs: []TerminalFailureCutoff{{InstanceID: "a", Cutoff: time.Now()}},
	}).Validate(), "terminal_failure_cutoffs[0]")
	wantErrContaining(t, (CoordinatorStatusSnapshotRequest{
		TerminalFailureCutoffs: []TerminalFailureCutoff{{CollectorKind: "jira", Cutoff: time.Now()}},
	}).Validate(), "instance_id")
	wantErrContaining(t, (CoordinatorStatusSnapshotRequest{
		TerminalFailureCutoffs: []TerminalFailureCutoff{{CollectorKind: "jira", InstanceID: "a"}},
	}).Validate(), "cutoff")
	// Request JSON round trip.
	raw, err := json.Marshal(valid)
	if err != nil {
		t.Fatal(err)
	}
	var decoded CoordinatorStatusSnapshotRequest
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestNamedCountValidate(t *testing.T) {
	if err := (NamedCount{Name: "pending", Count: 0}).Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (NamedCount{}).Validate(), "name")
	wantErrContaining(t, (NamedCount{Name: "  "}).Validate(), "name")
	wantErrContaining(t, (NamedCount{Name: "pending", Count: -1}).Validate(), "count")
}

func TestCoordinatorRecentFailuresValidate(t *testing.T) {
	if err := (CoordinatorRecentFailures{WindowSeconds: 1800}).Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (CoordinatorRecentFailures{WindowSeconds: -1}).Validate(), "window_seconds")
	wantErrContaining(t, (CoordinatorRecentFailures{FailedRuns: -1}).Validate(), "failed_runs")
	wantErrContaining(t, (CoordinatorRecentFailures{BlockedCompleteness: -1}).Validate(), "blocked_completeness")
	wantErrContaining(t, (CoordinatorRecentFailures{TerminalWorkItems: -1}).Validate(), "terminal_work_items")
}

func TestCollectorBackpressureRowValidate(t *testing.T) {
	base := validCoordinatorStatusSnapshot().CollectorBackpressure[0]
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	// Instance and source system are optional: family-level rows omit them.
	if err := (CollectorBackpressureRow{CollectorKind: "jira"}).Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (CollectorBackpressureRow{}).Validate(), "collector_kind")
	for name, mutate := range map[string]func(*CollectorBackpressureRow){
		"pending":         func(r *CollectorBackpressureRow) { r.Pending = -1 },
		"claimed":         func(r *CollectorBackpressureRow) { r.Claimed = -1 },
		"retrying":        func(r *CollectorBackpressureRow) { r.Retrying = -1 },
		"terminal_failed": func(r *CollectorBackpressureRow) { r.TerminalFailed = -1 },
		"expired":         func(r *CollectorBackpressureRow) { r.Expired = -1 },
		"active_claims":   func(r *CollectorBackpressureRow) { r.ActiveClaims = -1 },
		"overdue_claims":  func(r *CollectorBackpressureRow) { r.OverdueClaims = -1 },
	} {
		row := base
		mutate(&row)
		wantErrContaining(t, row.Validate(), name)
	}
	for name, mutate := range map[string]func(*CollectorBackpressureRow){
		"oldest_pending_age_seconds": func(r *CollectorBackpressureRow) { r.OldestPendingAgeSeconds = -0.1 },
		"oldest_retry_age_seconds":   func(r *CollectorBackpressureRow) { r.OldestRetryAgeSeconds = math.NaN() },
		"oldest_claim_age_seconds":   func(r *CollectorBackpressureRow) { r.OldestClaimAgeSeconds = math.Inf(1) },
		"next_retry_delay_seconds":   func(r *CollectorBackpressureRow) { r.NextRetryDelaySeconds = math.Inf(-1) },
	} {
		row := base
		mutate(&row)
		wantErrContaining(t, row.Validate(), name)
	}
	row := base
	row.FailureClassCounts = []NamedCount{{Count: 1}}
	wantErrContaining(t, row.Validate(), "failure_class_counts[0]")
}

func TestUnresolvedTerminalFailureValidate(t *testing.T) {
	base := validCoordinatorStatusSnapshot().UnresolvedTerminalFailures[0]
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	withPrior := base
	withPrior.PriorCompletedAt = base.ObservedAt.Add(-time.Minute)
	if err := withPrior.Validate(); err != nil {
		t.Fatalf("prior_completed_at strictly before observed_at failed: %v", err)
	}
	for name, mutate := range map[string]func(*UnresolvedTerminalFailure){
		"collector_kind":          func(f *UnresolvedTerminalFailure) { f.CollectorKind = "" },
		"instance_id":             func(f *UnresolvedTerminalFailure) { f.InstanceID = "" },
		"scope_id":                func(f *UnresolvedTerminalFailure) { f.ScopeID = " " },
		"work_item_id":            func(f *UnresolvedTerminalFailure) { f.WorkItemID = "" },
		"observed_at":             func(f *UnresolvedTerminalFailure) { f.ObservedAt = time.Time{} },
		"prior_completed_at":      func(f *UnresolvedTerminalFailure) { f.PriorCompletedAt = f.ObservedAt },
		"prior_completed_at_late": func(f *UnresolvedTerminalFailure) { f.PriorCompletedAt = f.ObservedAt.Add(time.Second) },
	} {
		failure := base
		mutate(&failure)
		want := name
		if want == "prior_completed_at_late" {
			want = "prior_completed_at"
		}
		wantErrContaining(t, failure.Validate(), want)
	}
}

func TestRegistryCountsValidate(t *testing.T) {
	valid := validCoordinatorStatusSnapshot().RegistryCollectors[0]
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	// Zero last_completed_at is valid: the collector may never have completed.
	never := valid
	never.LastCompletedAt = time.Time{}
	if err := never.Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (RegistryCollectorWorkCounts{}).Validate(), "collector_kind")
	for name, mutate := range map[string]func(*RegistryCollectorWorkCounts){
		"configured_instances":         func(c *RegistryCollectorWorkCounts) { c.ConfiguredInstances = -1 },
		"active_scopes":                func(c *RegistryCollectorWorkCounts) { c.ActiveScopes = -1 },
		"recent_completed_generations": func(c *RegistryCollectorWorkCounts) { c.RecentCompletedGenerations = -1 },
		"retryable_failures":           func(c *RegistryCollectorWorkCounts) { c.RetryableFailures = -1 },
		"terminal_failures":            func(c *RegistryCollectorWorkCounts) { c.TerminalFailures = -1 },
	} {
		counts := valid
		mutate(&counts)
		wantErrContaining(t, counts.Validate(), name)
	}
	bad := valid
	bad.FailureClassCounts = []NamedCount{{Name: "x", Count: -1}}
	wantErrContaining(t, bad.Validate(), "failure_class_counts[0]")

	eco := validCoordinatorStatusSnapshot().RegistryMetadataTargets[0]
	if err := eco.Validate(); err != nil {
		t.Fatal(err)
	}
	wantErrContaining(t, (RegistryMetadataEcosystemCounts{}).Validate(), "ecosystem")
	for name, mutate := range map[string]func(*RegistryMetadataEcosystemCounts){
		"planned":      func(c *RegistryMetadataEcosystemCounts) { c.Planned = -1 },
		"completed":    func(c *RegistryMetadataEcosystemCounts) { c.Completed = -1 },
		"stale":        func(c *RegistryMetadataEcosystemCounts) { c.Stale = -1 },
		"failed":       func(c *RegistryMetadataEcosystemCounts) { c.Failed = -1 },
		"rate_limited": func(c *RegistryMetadataEcosystemCounts) { c.RateLimited = -1 },
	} {
		counts := eco
		mutate(&counts)
		wantErrContaining(t, counts.Validate(), name)
	}
}

func TestCoordinatorStatusSnapshotValidateNegatives(t *testing.T) {
	base := validCoordinatorStatusSnapshot()
	for name, mutate := range map[string]func(*CoordinatorStatusSnapshot){
		"collector_instances[0]":          func(s *CoordinatorStatusSnapshot) { s.CollectorInstances = []CollectorInstance{{}} },
		"run_status_counts[0]":            func(s *CoordinatorStatusSnapshot) { s.RunStatusCounts = []NamedCount{{}} },
		"work_item_status_counts[0]":      func(s *CoordinatorStatusSnapshot) { s.WorkItemStatusCounts = []NamedCount{{Name: "x", Count: -1}} },
		"completeness_counts[0]":          func(s *CoordinatorStatusSnapshot) { s.CompletenessCounts = []NamedCount{{Name: ""}} },
		"active_claims":                   func(s *CoordinatorStatusSnapshot) { s.ActiveClaims = -1 },
		"overdue_claims":                  func(s *CoordinatorStatusSnapshot) { s.OverdueClaims = -1 },
		"oldest_pending_age_seconds":      func(s *CoordinatorStatusSnapshot) { s.OldestPendingAgeSeconds = math.NaN() },
		"recent_failures":                 func(s *CoordinatorStatusSnapshot) { s.RecentFailures = &CoordinatorRecentFailures{FailedRuns: -1} },
		"collector_backpressure[0]":       func(s *CoordinatorStatusSnapshot) { s.CollectorBackpressure = []CollectorBackpressureRow{{}} },
		"unresolved_terminal_failures[0]": func(s *CoordinatorStatusSnapshot) { s.UnresolvedTerminalFailures = []UnresolvedTerminalFailure{{}} },
		"registry_collectors[0]":          func(s *CoordinatorStatusSnapshot) { s.RegistryCollectors = []RegistryCollectorWorkCounts{{}} },
		"registry_metadata_targets[0]":    func(s *CoordinatorStatusSnapshot) { s.RegistryMetadataTargets = []RegistryMetadataEcosystemCounts{{}} },
		"as_of":                           func(s *CoordinatorStatusSnapshot) { s.AsOf = time.Time{} },
	} {
		snapshot := base
		mutate(&snapshot)
		wantErrContaining(t, snapshot.Validate(), name)
	}
	// Negative and infinite ages both fail.
	snapshot := base
	snapshot.OldestPendingAgeSeconds = -1
	wantErrContaining(t, snapshot.Validate(), "oldest_pending_age_seconds")
	snapshot.OldestPendingAgeSeconds = math.Inf(1)
	wantErrContaining(t, snapshot.Validate(), "oldest_pending_age_seconds")
	// Absent recent failures stays valid.
	snapshot = base
	snapshot.RecentFailures = nil
	if err := snapshot.Validate(); err != nil {
		t.Fatal(err)
	}
}
