// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package workflowv1

import (
	"fmt"
	"time"
)

// DefaultRecentFailureWindowSeconds is the recent-failure window the server
// applies when a CoordinatorStatusSnapshotRequest omits one: 30 minutes.
const DefaultRecentFailureWindowSeconds int64 = 1800

// TerminalFailureCutoff bounds the unresolved terminal failures reported
// for one collector instance: only failures observed at or after Cutoff
// count. Callers pass per-instance windows (core uses the greater of three
// scan intervals and 30 minutes); the server derives a cutoff from the
// instance configuration or the 30-minute default when none is supplied.
type TerminalFailureCutoff struct {
	CollectorKind CollectorKind `json:"collector_kind"`
	InstanceID    string        `json:"instance_id"`
	Cutoff        time.Time     `json:"cutoff"`
}

// Validate checks the terminal-failure cutoff.
func (c TerminalFailureCutoff) Validate() error {
	if err := c.CollectorKind.Validate(); err != nil {
		return err
	}
	if err := validateIdentifier("instance_id", c.InstanceID); err != nil {
		return err
	}
	return validateTime("cutoff", c.Cutoff)
}

// CoordinatorStatusSnapshotRequest asks for every workflow-DB-owned
// coordinator status aggregate in one read, so core builds collector
// status without reaching into the workflow service's database.
type CoordinatorStatusSnapshotRequest struct {
	// RecentFailureWindowSeconds bounds the recent-failure aggregates.
	// Zero selects the server default (DefaultRecentFailureWindowSeconds).
	RecentFailureWindowSeconds int64                   `json:"recent_failure_window_seconds,omitempty"`
	TerminalFailureCutoffs     []TerminalFailureCutoff `json:"terminal_failure_cutoffs,omitempty"`
}

// Validate checks the coordinator-status request.
func (r CoordinatorStatusSnapshotRequest) Validate() error {
	if r.RecentFailureWindowSeconds < 0 {
		return fmt.Errorf("recent_failure_window_seconds must not be negative")
	}
	for i := range r.TerminalFailureCutoffs {
		if err := r.TerminalFailureCutoffs[i].Validate(); err != nil {
			return fmt.Errorf("terminal_failure_cutoffs[%d]: %w", i, err)
		}
	}
	return nil
}

// EffectiveRecentFailureWindowSeconds returns the server-applied window.
func (r CoordinatorStatusSnapshotRequest) EffectiveRecentFailureWindowSeconds() int64 {
	if r.RecentFailureWindowSeconds <= 0 {
		return DefaultRecentFailureWindowSeconds
	}
	return r.RecentFailureWindowSeconds
}

// NamedCount is one labelled aggregate count. The label is an open
// vocabulary owned by the producer of the aggregate (a run status, a
// work-item status, a completeness status, a failure class), so readers
// accept names they have never seen.
type NamedCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// Validate checks the named count.
func (c NamedCount) Validate() error {
	if err := validateIdentifier("name", c.Name); err != nil {
		return err
	}
	return validateNonNegativeCount("count", c.Count)
}

// CoordinatorRecentFailures aggregates failures inside the request window.
type CoordinatorRecentFailures struct {
	WindowSeconds       int64 `json:"window_seconds"`
	FailedRuns          int64 `json:"failed_runs"`
	BlockedCompleteness int64 `json:"blocked_completeness"`
	TerminalWorkItems   int64 `json:"terminal_work_items"`
}

// Validate checks the recent-failure aggregates.
func (f CoordinatorRecentFailures) Validate() error {
	if err := validateNonNegativeCount("window_seconds", f.WindowSeconds); err != nil {
		return err
	}
	if err := validateNonNegativeCount("failed_runs", f.FailedRuns); err != nil {
		return err
	}
	if err := validateNonNegativeCount("blocked_completeness", f.BlockedCompleteness); err != nil {
		return err
	}
	return validateNonNegativeCount("terminal_work_items", f.TerminalWorkItems)
}

// CollectorBackpressureRow is the queue depth and claim pressure of one
// collector instance (or one collector family when the instance is empty).
type CollectorBackpressureRow struct {
	CollectorKind           CollectorKind `json:"collector_kind"`
	CollectorInstanceID     string        `json:"collector_instance_id,omitempty"`
	SourceSystem            string        `json:"source_system,omitempty"`
	Pending                 int64         `json:"pending"`
	Claimed                 int64         `json:"claimed"`
	Retrying                int64         `json:"retrying"`
	TerminalFailed          int64         `json:"terminal_failed"`
	Expired                 int64         `json:"expired"`
	ActiveClaims            int64         `json:"active_claims"`
	OverdueClaims           int64         `json:"overdue_claims"`
	OldestPendingAgeSeconds float64       `json:"oldest_pending_age_seconds"`
	OldestRetryAgeSeconds   float64       `json:"oldest_retry_age_seconds"`
	OldestClaimAgeSeconds   float64       `json:"oldest_claim_age_seconds"`
	NextRetryDelaySeconds   float64       `json:"next_retry_delay_seconds"`
	FailureClassCounts      []NamedCount  `json:"failure_class_counts,omitempty"`
}

// Validate checks the backpressure row.
func (r CollectorBackpressureRow) Validate() error {
	if err := r.CollectorKind.Validate(); err != nil {
		return err
	}
	counts := []struct {
		field string
		value int64
	}{
		{"pending", r.Pending},
		{"claimed", r.Claimed},
		{"retrying", r.Retrying},
		{"terminal_failed", r.TerminalFailed},
		{"expired", r.Expired},
		{"active_claims", r.ActiveClaims},
		{"overdue_claims", r.OverdueClaims},
	}
	for _, count := range counts {
		if err := validateNonNegativeCount(count.field, count.value); err != nil {
			return err
		}
	}
	ages := []struct {
		field string
		value float64
	}{
		{"oldest_pending_age_seconds", r.OldestPendingAgeSeconds},
		{"oldest_retry_age_seconds", r.OldestRetryAgeSeconds},
		{"oldest_claim_age_seconds", r.OldestClaimAgeSeconds},
		{"next_retry_delay_seconds", r.NextRetryDelaySeconds},
	}
	for _, age := range ages {
		if err := validateNonNegativeAge(age.field, age.value); err != nil {
			return err
		}
	}
	return validateNamedCounts("failure_class_counts", r.FailureClassCounts)
}

// UnresolvedTerminalFailure is one failed_terminal work item with no later
// completed work item for the same (collector_kind, collector_instance_id,
// scope_id). Core filters these against its own terminal-failure
// acknowledgements, which the workflow service cannot see. PriorCompletedAt
// carries the latest completed work-item updated_at strictly before ObservedAt
// for the same target (zero when none exists) so core can lapse an older
// acknowledgement when the target recovered and later failed again.
type UnresolvedTerminalFailure struct {
	CollectorKind    CollectorKind `json:"collector_kind"`
	InstanceID       string        `json:"instance_id"`
	ScopeID          string        `json:"scope_id"`
	WorkItemID       string        `json:"work_item_id"`
	FailureClass     string        `json:"failure_class,omitempty"`
	FailureOperation string        `json:"failure_operation,omitempty"`
	ObservedAt       time.Time     `json:"observed_at"`
	PriorCompletedAt time.Time     `json:"prior_completed_at,omitempty"`
}

// Validate checks the unresolved terminal failure.
func (f UnresolvedTerminalFailure) Validate() error {
	if err := f.CollectorKind.Validate(); err != nil {
		return err
	}
	if err := validateIdentifier("instance_id", f.InstanceID); err != nil {
		return err
	}
	if err := validateIdentifier("scope_id", f.ScopeID); err != nil {
		return err
	}
	if err := validateIdentifier("work_item_id", f.WorkItemID); err != nil {
		return err
	}
	if err := validateTime("observed_at", f.ObservedAt); err != nil {
		return err
	}
	if !f.PriorCompletedAt.IsZero() && !f.PriorCompletedAt.Before(f.ObservedAt) {
		return fmt.Errorf("prior_completed_at must be strictly before observed_at")
	}
	return nil
}

// RegistryCollectorWorkCounts aggregates registry collector work
// (oci_registry and package_registry) for supply-chain status.
type RegistryCollectorWorkCounts struct {
	CollectorKind              CollectorKind `json:"collector_kind"`
	ConfiguredInstances        int64         `json:"configured_instances"`
	ActiveScopes               int64         `json:"active_scopes"`
	RecentCompletedGenerations int64         `json:"recent_completed_generations"`
	RetryableFailures          int64         `json:"retryable_failures"`
	TerminalFailures           int64         `json:"terminal_failures"`
	// LastCompletedAt is zero when the collector has never completed.
	LastCompletedAt    time.Time    `json:"last_completed_at,omitempty"`
	FailureClassCounts []NamedCount `json:"failure_class_counts,omitempty"`
}

// Validate checks the registry collector counts.
func (c RegistryCollectorWorkCounts) Validate() error {
	if err := c.CollectorKind.Validate(); err != nil {
		return err
	}
	counts := []struct {
		field string
		value int64
	}{
		{"configured_instances", c.ConfiguredInstances},
		{"active_scopes", c.ActiveScopes},
		{"recent_completed_generations", c.RecentCompletedGenerations},
		{"retryable_failures", c.RetryableFailures},
		{"terminal_failures", c.TerminalFailures},
	}
	for _, count := range counts {
		if err := validateNonNegativeCount(count.field, count.value); err != nil {
			return err
		}
	}
	return validateNamedCounts("failure_class_counts", c.FailureClassCounts)
}

// RegistryMetadataEcosystemCounts aggregates registry metadata targets for
// one package ecosystem.
type RegistryMetadataEcosystemCounts struct {
	Ecosystem   string `json:"ecosystem"`
	Planned     int64  `json:"planned"`
	Completed   int64  `json:"completed"`
	Stale       int64  `json:"stale"`
	Failed      int64  `json:"failed"`
	RateLimited int64  `json:"rate_limited"`
}

// Validate checks the ecosystem counts.
func (c RegistryMetadataEcosystemCounts) Validate() error {
	if err := validateIdentifier("ecosystem", c.Ecosystem); err != nil {
		return err
	}
	counts := []struct {
		field string
		value int64
	}{
		{"planned", c.Planned},
		{"completed", c.Completed},
		{"stale", c.Stale},
		{"failed", c.Failed},
		{"rate_limited", c.RateLimited},
	}
	for _, count := range counts {
		if err := validateNonNegativeCount(count.field, count.value); err != nil {
			return err
		}
	}
	return nil
}

// CoordinatorStatusSnapshot is every workflow-DB-owned coordinator status
// aggregate observed at AsOf: collector instances, run/work-item/completeness
// status counts, claim pressure, recent failures, per-collector
// backpressure, unresolved terminal failures, and registry status. Slices
// are absent when the server has nothing to report for that aggregate.
type CoordinatorStatusSnapshot struct {
	CollectorInstances         []CollectorInstance               `json:"collector_instances,omitempty"`
	RunStatusCounts            []NamedCount                      `json:"run_status_counts,omitempty"`
	WorkItemStatusCounts       []NamedCount                      `json:"work_item_status_counts,omitempty"`
	CompletenessCounts         []NamedCount                      `json:"completeness_counts,omitempty"`
	ActiveClaims               int64                             `json:"active_claims"`
	OverdueClaims              int64                             `json:"overdue_claims"`
	OldestPendingAgeSeconds    float64                           `json:"oldest_pending_age_seconds"`
	RecentFailures             *CoordinatorRecentFailures        `json:"recent_failures,omitempty"`
	CollectorBackpressure      []CollectorBackpressureRow        `json:"collector_backpressure,omitempty"`
	UnresolvedTerminalFailures []UnresolvedTerminalFailure       `json:"unresolved_terminal_failures,omitempty"`
	RegistryCollectors         []RegistryCollectorWorkCounts     `json:"registry_collectors,omitempty"`
	RegistryMetadataTargets    []RegistryMetadataEcosystemCounts `json:"registry_metadata_targets,omitempty"`
	AsOf                       time.Time                         `json:"as_of"`
}

// Validate checks the coordinator status snapshot.
func (s CoordinatorStatusSnapshot) Validate() error {
	for i := range s.CollectorInstances {
		if err := s.CollectorInstances[i].Validate(); err != nil {
			return fmt.Errorf("collector_instances[%d]: %w", i, err)
		}
	}
	if err := validateNamedCounts("run_status_counts", s.RunStatusCounts); err != nil {
		return err
	}
	if err := validateNamedCounts("work_item_status_counts", s.WorkItemStatusCounts); err != nil {
		return err
	}
	if err := validateNamedCounts("completeness_counts", s.CompletenessCounts); err != nil {
		return err
	}
	if err := validateNonNegativeCount("active_claims", s.ActiveClaims); err != nil {
		return err
	}
	if err := validateNonNegativeCount("overdue_claims", s.OverdueClaims); err != nil {
		return err
	}
	if err := validateNonNegativeAge("oldest_pending_age_seconds", s.OldestPendingAgeSeconds); err != nil {
		return err
	}
	if s.RecentFailures != nil {
		if err := s.RecentFailures.Validate(); err != nil {
			return fmt.Errorf("recent_failures: %w", err)
		}
	}
	for i := range s.CollectorBackpressure {
		if err := s.CollectorBackpressure[i].Validate(); err != nil {
			return fmt.Errorf("collector_backpressure[%d]: %w", i, err)
		}
	}
	for i := range s.UnresolvedTerminalFailures {
		if err := s.UnresolvedTerminalFailures[i].Validate(); err != nil {
			return fmt.Errorf("unresolved_terminal_failures[%d]: %w", i, err)
		}
	}
	for i := range s.RegistryCollectors {
		if err := s.RegistryCollectors[i].Validate(); err != nil {
			return fmt.Errorf("registry_collectors[%d]: %w", i, err)
		}
	}
	for i := range s.RegistryMetadataTargets {
		if err := s.RegistryMetadataTargets[i].Validate(); err != nil {
			return fmt.Errorf("registry_metadata_targets[%d]: %w", i, err)
		}
	}
	return validateTime("as_of", s.AsOf)
}

func validateNonNegativeCount(field string, value int64) error {
	if value < 0 {
		return fmt.Errorf("%s must not be negative", field)
	}
	return nil
}

// maxFiniteFloat64 is math.MaxFloat64 inlined: "math" sits outside the
// closed stdlib import set boundary_test.go pins for this package.
const maxFiniteFloat64 = 1.7976931348623157e308

// validateNonNegativeAge rejects ages and delays a JSON number cannot
// honestly carry: negative, NaN (the only value unequal to itself), or
// beyond the finite float64 range (an infinity).
func validateNonNegativeAge(field string, value float64) error {
	if value != value || value > maxFiniteFloat64 || value < -maxFiniteFloat64 {
		return fmt.Errorf("%s must be finite", field)
	}
	if value < 0 {
		return fmt.Errorf("%s must not be negative", field)
	}
	return nil
}

func validateNamedCounts(field string, counts []NamedCount) error {
	for i := range counts {
		if err := counts[i].Validate(); err != nil {
			return fmt.Errorf("%s[%d]: %w", field, i, err)
		}
	}
	return nil
}
