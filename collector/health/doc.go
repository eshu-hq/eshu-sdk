// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package health is the collector process health monitor behind the
// "collector health:" stderr line.
//
// Collectors each hand-copied health.go (110 lines apiece) with one local
// ResourceUse type. Monitor is generic over that type, so a collector keeps its
// own bounds and the package owns the state machine: the failure streak, the
// last digest and success time, and the bounded retry queue.
//
// ObserveRetryAttempt is the corrected name for the ObserveRetryNevertheless
// method copied into the loki, pagerduty, aws-cloud, and terraform-state
// collectors. ObserveRetry keeps the cloudflare behavior: it records a failure
// and saturates the queue instead of returning an error.
//
// The Health JSON tags are the wire bytes of the stderr line. LastSuccessAt is
// omitted while it is zero (omitzero); collectors that used omitempty wrote
// "0001-01-01T00:00:00Z" for a time.Time, which carried no information.
package health
