// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package cloud

import (
	"strings"
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): direct test for the scan-line
// renderer core covers via the status root report.

func TestRenderAWSScanLines(t *testing.T) {
	t.Parallel()

	if got := RenderAWSScanLines(nil); got != nil {
		t.Fatalf("empty = %v, want nil", got)
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	lines := RenderAWSScanLines([]AWSScanStatus{
		{
			CollectorInstanceID: "inst", AccountID: "123", Region: "us-east-1",
			ServiceKind: "ec2", Status: "failed", CommitStatus: "none",
			APICallCount: 10, ThrottleCount: 1, WarningCount: 2,
			ResourceCount: 3, RelationshipCount: 4, TagObservationCount: 5,
			FailureClass: "throttled", BudgetExhausted: true,
			CredentialFailed: true, LastCompletedAt: ts,
		},
		{},
	})
	if len(lines) != 3 || lines[0] != "AWS cloud scans:" {
		t.Fatalf("lines = %q", lines)
	}
	for _, want := range []string{
		"inst 123/us-east-1/ec2", "status=failed", "failure=throttled",
		"budget_exhausted=true", "credential_failed=true",
		"last_completed_at=2026-01-02T03:04:05Z",
	} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("line %q missing %q", lines[1], want)
		}
	}
	if strings.Contains(lines[2], "failure=") || strings.Contains(lines[2], "last_completed_at") {
		t.Errorf("bare row must omit optional fields: %q", lines[2])
	}
}

func TestCloneAWSScanStatusesDeepCopiesSlices(t *testing.T) {
	t.Parallel()

	rows := []AWSScanStatus{{DeniedServices: []string{"ec2"}, SkippedServices: []string{"eks"}}}
	cloned := CloneAWSScanStatuses(rows)
	cloned[0].DeniedServices[0] = "mutated"
	cloned[0].SkippedServices[0] = "mutated"
	if rows[0].DeniedServices[0] != "ec2" || rows[0].SkippedServices[0] != "eks" {
		t.Fatal("CloneAWSScanStatuses shares slice backing arrays")
	}
	if got := CloneAWSScanStatuses(nil); got != nil {
		t.Fatalf("nil clone = %v", got)
	}
}
