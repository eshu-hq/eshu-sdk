// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package shared

import (
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): core exercises this package
// through the status root tests; the SDK module tests it directly so
// its statement coverage stands on its own.

func TestCountMap(t *testing.T) {
	t.Parallel()

	got := CountMap([]NamedCount{
		{Name: "active", Count: 2},
		{Name: " active ", Count: 3},
		{Name: "", Count: 9},
		{Name: "  ", Count: 9},
		{Name: "failed", Count: 1},
	})
	if got["active"] != 5 || got["failed"] != 1 || len(got) != 2 {
		t.Fatalf("CountMap = %v, want active=5 failed=1 only", got)
	}
	if got := CountMap(nil); len(got) != 0 {
		t.Fatalf("CountMap(nil) = %v, want empty", got)
	}
}

func TestFormatTotals(t *testing.T) {
	t.Parallel()

	if got := FormatTotals(nil); got != "none" {
		t.Errorf("FormatTotals(nil) = %q, want none", got)
	}
	if got := FormatTotals(map[string]int{"active": 0, "failed": -1}); got != "none" {
		t.Errorf("FormatTotals(non-positive) = %q, want none", got)
	}
	got := FormatTotals(map[string]int{
		"zeta": 1, "failed": 2, "active": 3, "pending": 4,
		"completed": 5, "succeeded": 6, "alpha": 7,
	})
	want := "active=3 pending=4 completed=5 succeeded=6 failed=2 alpha=7 zeta=1"
	if got != want {
		t.Errorf("FormatTotals = %q, want %q", got, want)
	}
}

func TestNamedCountsJSON(t *testing.T) {
	t.Parallel()

	got := NamedCountsJSON([]NamedCount{{Name: "a", Count: 1}})
	if len(got) != 1 || got[0].Name != "a" || got[0].Count != 1 {
		t.Fatalf("NamedCountsJSON = %v", got)
	}
	if got := NamedCountsJSON(nil); got == nil || len(got) != 0 {
		t.Fatalf("NamedCountsJSON(nil) = %v, want non-nil empty", got)
	}
}

func TestNullableRFC3339Value(t *testing.T) {
	t.Parallel()

	if got := NullableRFC3339Value(time.Time{}); got != "" {
		t.Errorf("zero = %q, want empty", got)
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	if got := NullableRFC3339Value(ts); got != "2026-01-02T02:04:05Z" {
		t.Errorf("value = %q", got)
	}
}

func TestNonNegativeDuration(t *testing.T) {
	t.Parallel()

	if got := NonNegativeDuration(-time.Second); got != 0 {
		t.Errorf("negative = %v, want 0", got)
	}
	if got := NonNegativeDuration(time.Second); got != time.Second {
		t.Errorf("positive = %v", got)
	}
}
