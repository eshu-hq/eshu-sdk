// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package health

import (
	"fmt"
	"sync"
	"time"
)

// DefaultMaxRetryQueueDepth is the retry bound ObserveRetryAttempt applies the
// first time it runs when none was set with SetMaxRetryQueueDepth.
const DefaultMaxRetryQueueDepth = 8

// Health is the collector's debug summary, written once per claim as part of
// the "collector health:" line on stderr. It is not an operator signal: the
// extension host keeps a process's stderr only as a byte count, so only the
// failure class reaches the work item. The line lets a local run of the binary
// answer: is it alive, is its evidence fresh, what is failing.
type Health struct {
	// Alive is true once the process has started and its config validated.
	Alive bool `json:"alive"`
	// LastSuccessAt is the last complete-claim timestamp, omitted when none.
	LastSuccessAt time.Time `json:"last_success_at,omitzero"`
	// LastDigest is the last emitted report digest for freshness comparison.
	LastDigest string `json:"last_digest,omitempty"`
	// ConsecutiveFailures counts failures since the last success.
	ConsecutiveFailures int `json:"consecutive_failures"`
	// LastError is the last failure reason without credentials or payloads.
	LastError string `json:"last_error,omitempty"`
	// RetryQueueDepth is the bounded pending-retry count.
	RetryQueueDepth int `json:"retry_queue_depth"`
	// MaxRetryQueueDepth is the configured bound; retries past it go terminal.
	MaxRetryQueueDepth int `json:"max_retry_queue_depth"`
}

// Monitor is a goroutine-safe health tracker for one collector process. R is
// the collector's own resource-bounds type, reported beside the health in the
// stderr line; each collector keeps its own bounds (result bytes, records per
// claim, timeouts), so the monitor only stores and returns it.
type Monitor[R any] struct {
	mu       sync.Mutex
	health   Health
	resource R
}

// NewMonitor returns an alive monitor reporting resource as its bounds.
func NewMonitor[R any](resource R) *Monitor[R] {
	return &Monitor[R]{health: Health{Alive: true}, resource: resource}
}

// SetResource records the effective bounds for the mode in use so the reported
// resource reflects the active bound, not just the default.
func (m *Monitor[R]) SetResource(resource R) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resource = resource
}

// SetMaxRetryQueueDepth sets the retry queue bound. A value below one is
// ignored, so the bound can never be configured away.
func (m *Monitor[R]) SetMaxRetryQueueDepth(limit int) {
	if limit < 1 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.health.MaxRetryQueueDepth = limit
}

// ObserveSuccess records a completed claim: it clears the failure streak and
// last error and drains one queued retry.
func (m *Monitor[R]) ObserveSuccess(digest string, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.health.LastSuccessAt = at.UTC()
	m.health.LastDigest = digest
	m.health.ConsecutiveFailures = 0
	m.health.LastError = ""
	if m.health.RetryQueueDepth > 0 {
		m.health.RetryQueueDepth--
	}
}

// ObserveFailure records a retryable or terminal failure. reason must carry no
// credentials, URLs, or provider payloads.
func (m *Monitor[R]) ObserveFailure(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.health.ConsecutiveFailures++
	m.health.LastError = reason
}

// ObserveRetry records a failure like ObserveFailure and queues one pending
// retry. The queue saturates at the bound when one is set; it never errors.
// Use ObserveRetryAttempt when the caller must fail terminal past the bound.
func (m *Monitor[R]) ObserveRetry(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.health.ConsecutiveFailures++
	m.health.LastError = reason
	m.health.RetryQueueDepth++
	if m.health.MaxRetryQueueDepth > 0 && m.health.RetryQueueDepth > m.health.MaxRetryQueueDepth {
		m.health.RetryQueueDepth = m.health.MaxRetryQueueDepth
	}
}

// ObserveRetryAttempt queues one bounded retry and does not touch the failure
// streak. Past the bound (DefaultMaxRetryQueueDepth unless set) it queues
// nothing and returns an error so the caller fails terminal instead of
// queuing forever. It replaces the ObserveRetryNevertheless method that
// several collectors copied.
func (m *Monitor[R]) ObserveRetryAttempt() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.health.MaxRetryQueueDepth == 0 {
		m.health.MaxRetryQueueDepth = DefaultMaxRetryQueueDepth
	}
	if m.health.RetryQueueDepth >= m.health.MaxRetryQueueDepth {
		return fmt.Errorf("retry queue bound %d reached: fail terminal", m.health.MaxRetryQueueDepth)
	}
	m.health.RetryQueueDepth++
	return nil
}

// Snapshot returns a copy of the current health plus the configured bounds.
func (m *Monitor[R]) Snapshot() (Health, R) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.health, m.resource
}
