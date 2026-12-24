// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package health_test

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/health"
)

// resourceUse is the collector's own bounds type; the monitor only carries it.
type resourceUse struct {
	MaxResultBytes int `json:"max_result_bytes"`
}

func ExampleMonitor() {
	monitor := health.NewMonitor(resourceUse{MaxResultBytes: 1 << 20})
	monitor.ObserveSuccess("sha256:ab", time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC))

	snapshot, resource := monitor.Snapshot()
	line, _ := json.Marshal(map[string]any{"health": snapshot, "resource": resource})
	fmt.Printf("collector health: %s\n", line)
	// Output: collector health: {"health":{"alive":true,"last_success_at":"2026-05-06T07:08:09Z","last_digest":"sha256:ab","consecutive_failures":0,"retry_queue_depth":0,"max_retry_queue_depth":0},"resource":{"max_result_bytes":1048576}}
}

func ExampleMonitor_ObserveRetryAttempt() {
	monitor := health.NewMonitor(resourceUse{})
	monitor.SetMaxRetryQueueDepth(1)

	fmt.Println(monitor.ObserveRetryAttempt())
	fmt.Println(monitor.ObserveRetryAttempt())
	// Output:
	// <nil>
	// retry queue bound 1 reached: fail terminal
}
