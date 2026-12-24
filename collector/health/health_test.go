// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package health

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

type bounds struct {
	MaxResultBytes int `json:"max_result_bytes"`
}

func TestNewMonitorStartsAliveWithBounds(t *testing.T) {
	t.Parallel()

	snapshot, resource := NewMonitor(bounds{MaxResultBytes: 7}).Snapshot()
	if !snapshot.Alive || snapshot.ConsecutiveFailures != 0 || resource.MaxResultBytes != 7 {
		t.Fatalf("Snapshot() = (%+v, %+v), want alive with the supplied bounds", snapshot, resource)
	}
}

func TestObserveSuccessAndFailure(t *testing.T) {
	t.Parallel()

	monitor := NewMonitor(bounds{})
	monitor.ObserveFailure("terminal_auth")
	monitor.ObserveFailure("terminal_auth")
	if snapshot, _ := monitor.Snapshot(); snapshot.ConsecutiveFailures != 2 || snapshot.LastError != "terminal_auth" {
		t.Fatalf("after failures = %+v", snapshot)
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	monitor.ObserveSuccess("digest-1", at)
	snapshot, _ := monitor.Snapshot()
	if snapshot.ConsecutiveFailures != 0 || snapshot.LastError != "" || snapshot.LastDigest != "digest-1" {
		t.Fatalf("after success = %+v", snapshot)
	}
	if !snapshot.LastSuccessAt.Equal(at) || snapshot.LastSuccessAt.Location() != time.UTC {
		t.Fatalf("LastSuccessAt = %v, want %v in UTC", snapshot.LastSuccessAt, at)
	}
}

func TestObserveRetryAttemptIsBounded(t *testing.T) {
	t.Parallel()

	monitor := NewMonitor(bounds{})
	for i := range DefaultMaxRetryQueueDepth {
		if err := monitor.ObserveRetryAttempt(); err != nil {
			t.Fatalf("attempt %d error = %v, want nil within the bound", i, err)
		}
	}
	err := monitor.ObserveRetryAttempt()
	if err == nil || !strings.Contains(err.Error(), "fail terminal") {
		t.Fatalf("attempt past the bound error = %v, want a fail-terminal error", err)
	}
	snapshot, _ := monitor.Snapshot()
	if snapshot.RetryQueueDepth != DefaultMaxRetryQueueDepth || snapshot.MaxRetryQueueDepth != DefaultMaxRetryQueueDepth {
		t.Fatalf("snapshot = %+v, want the queue held at the bound", snapshot)
	}
	if snapshot.ConsecutiveFailures != 0 {
		t.Fatalf("ConsecutiveFailures = %d, want ObserveRetryAttempt to leave the streak alone", snapshot.ConsecutiveFailures)
	}
	monitor.ObserveSuccess("d", time.Now())
	if err := monitor.ObserveRetryAttempt(); err != nil {
		t.Fatalf("after a success drained one slot error = %v, want nil", err)
	}
}

func TestSetMaxRetryQueueDepth(t *testing.T) {
	t.Parallel()

	monitor := NewMonitor(bounds{})
	monitor.SetMaxRetryQueueDepth(0)
	monitor.SetMaxRetryQueueDepth(-3)
	if snapshot, _ := monitor.Snapshot(); snapshot.MaxRetryQueueDepth != 0 {
		t.Fatalf("MaxRetryQueueDepth = %d, want a bound below one ignored", snapshot.MaxRetryQueueDepth)
	}
	monitor.SetMaxRetryQueueDepth(2)
	_ = monitor.ObserveRetryAttempt()
	_ = monitor.ObserveRetryAttempt()
	if err := monitor.ObserveRetryAttempt(); err == nil {
		t.Fatal("third attempt succeeded past a bound of 2")
	}
}

func TestObserveRetrySaturatesAndRecordsFailure(t *testing.T) {
	t.Parallel()

	monitor := NewMonitor(bounds{})
	monitor.ObserveRetry("rate limited")
	snapshot, _ := monitor.Snapshot()
	if snapshot.RetryQueueDepth != 1 || snapshot.ConsecutiveFailures != 1 || snapshot.LastError != "rate limited" {
		t.Fatalf("after one retry = %+v", snapshot)
	}
	monitor.SetMaxRetryQueueDepth(2)
	for range 5 {
		monitor.ObserveRetry("again")
	}
	if snapshot, _ := monitor.Snapshot(); snapshot.RetryQueueDepth != 2 || snapshot.ConsecutiveFailures != 6 {
		t.Fatalf("after saturation = %+v, want depth held at 2 and 6 failures", snapshot)
	}
}

// TestHealthJSONGolden pins the stderr line bytes every collector writes: tag
// names, order, and the omission of a zero LastSuccessAt.
func TestHealthJSONGolden(t *testing.T) {
	t.Parallel()

	fresh, err := json.Marshal(Health{Alive: true})
	if err != nil {
		t.Fatal(err)
	}
	const wantFresh = `{"alive":true,"consecutive_failures":0,"retry_queue_depth":0,"max_retry_queue_depth":0}`
	if string(fresh) != wantFresh {
		t.Errorf("fresh health = %s, want %s", fresh, wantFresh)
	}

	full, err := json.Marshal(Health{
		Alive: true, LastSuccessAt: time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC), LastDigest: "sha256:ab",
		ConsecutiveFailures: 2, LastError: "terminal_auth", RetryQueueDepth: 1, MaxRetryQueueDepth: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	const wantFull = `{"alive":true,"last_success_at":"2026-05-06T07:08:09Z","last_digest":"sha256:ab",` +
		`"consecutive_failures":2,"last_error":"terminal_auth","retry_queue_depth":1,"max_retry_queue_depth":8}`
	if string(full) != wantFull {
		t.Errorf("full health = %s, want %s", full, wantFull)
	}
}

func TestMonitorIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	monitor := NewMonitor(bounds{})
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			monitor.ObserveFailure("x")
			_ = monitor.ObserveRetryAttempt()
			monitor.ObserveRetry("y")
			monitor.SetResource(bounds{MaxResultBytes: 1})
			monitor.SetMaxRetryQueueDepth(4)
			monitor.ObserveSuccess("d", time.Now())
			_, _ = monitor.Snapshot()
		}()
	}
	wg.Wait()
}
