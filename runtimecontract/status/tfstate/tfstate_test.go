// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package tfstate

import (
	"fmt"
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): direct tests for the clone,
// sort, bound, group, summarize, and JSON contract.

func TestCloneWarningsFillsClassification(t *testing.T) {
	t.Parallel()

	if CloneWarnings(nil) != nil || CloneSerials(nil) != nil {
		t.Fatal("empty input must clone to nil")
	}
	rows := []LocatorWarning{
		{WarningKind: "state_missing", Reason: "source_missing"},
		{WarningKind: "state_missing", Reason: "source_missing", Severity: "custom"},
		{WarningKind: "unknown", Reason: "unknown"},
		{WarningKind: "tag_map_dropped", Reason: "null_tag_map", Severity: "info", Actionability: "x"},
	}
	got := CloneWarnings(rows)
	if got[0].Severity != "blocking" || got[0].Actionability != "blocking_evidence" {
		t.Errorf("classified row = %+v", got[0])
	}
	if got[1].Severity != "custom" || got[1].Actionability != "blocking_evidence" {
		t.Errorf("partially classified row = %+v", got[1])
	}
	if got[2].Severity != "" || got[3].Actionability != "x" {
		t.Errorf("unclassified/preset rows = %+v", got[2:])
	}
	if rows[0].Severity != "" {
		t.Error("CloneWarnings mutated its input")
	}
}

func TestBoundRecentWarnings(t *testing.T) {
	t.Parallel()

	small := []LocatorWarning{{SafeLocatorHash: "a"}}
	if got, truncated := BoundRecentWarnings(small); truncated || len(got) != 1 {
		t.Fatalf("small input = %d, %v", len(got), truncated)
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := make([]LocatorWarning, 0, MaxRecentWarningsTotal+5)
	for i := range MaxRecentWarningsTotal + 5 {
		rows = append(rows, LocatorWarning{
			SafeLocatorHash: fmt.Sprintf("h%03d", i),
			WarningKind:     "state_missing",
			ObservedAt:      base.Add(time.Duration(i) * time.Minute),
		})
	}
	// Ties at the newest instant order by hash, then kind.
	rows = append(rows, LocatorWarning{
		SafeLocatorHash: "aaa", WarningKind: "a_kind",
		ObservedAt: rows[len(rows)-1].ObservedAt,
	})
	got, truncated := BoundRecentWarnings(rows)
	if !truncated || len(got) != MaxRecentWarningsTotal {
		t.Fatalf("bound = %d rows, truncated=%v", len(got), truncated)
	}
	if got[0].SafeLocatorHash != "aaa" {
		t.Errorf("newest tie must order by hash first, got %q", got[0].SafeLocatorHash)
	}
}

func TestSortSerialsAndWarnings(t *testing.T) {
	t.Parallel()

	serials := SortSerials([]LocatorSerial{
		{SafeLocatorHash: "b", Serial: 2}, {SafeLocatorHash: " a ", Serial: 1},
	})
	if serials[0].Serial != 1 || serials[1].Serial != 2 {
		t.Errorf("SortSerials = %+v", serials)
	}
	old := time.Unix(100, 0)
	recent := time.Unix(200, 0)
	warnings := SortWarnings([]LocatorWarning{
		{SafeLocatorHash: "b", WarningKind: "k"},
		{SafeLocatorHash: "a", WarningKind: "z"},
		{SafeLocatorHash: "a", WarningKind: "k", ObservedAt: old},
		{SafeLocatorHash: "a", WarningKind: "k", ObservedAt: recent},
	})
	if warnings[0].WarningKind != "k" || !warnings[0].ObservedAt.Equal(recent) ||
		warnings[1].WarningKind != "k" || warnings[2].WarningKind != "z" ||
		warnings[3].SafeLocatorHash != "b" {
		t.Errorf("SortWarnings = %+v", warnings)
	}
}

func TestGroupAndSummarizeWarnings(t *testing.T) {
	t.Parallel()

	if got := GroupWarningsByKind(nil); got == nil || len(got) != 0 {
		t.Fatalf("GroupWarningsByKind(nil) = %v, want empty map", got)
	}
	if SummarizeWarnings(nil) != nil {
		t.Fatal("SummarizeWarnings(nil) must be nil")
	}
	rows := []LocatorWarning{
		{SafeLocatorHash: "h1", WarningKind: "state_missing", Reason: "source_missing", BackendKind: "S3"},
		{SafeLocatorHash: "h1", WarningKind: "state_missing", Reason: "source_missing", BackendKind: "s3"},
		{SafeLocatorHash: "h1", WarningKind: "state_missing", Reason: "s3_not_found"},
		{SafeLocatorHash: " ", WarningKind: "state_missing", Reason: "source_missing"},
		{SafeLocatorHash: "h2", WarningKind: "", Reason: "source_missing"},
		{SafeLocatorHash: "h2", WarningKind: "tag_map_dropped", Reason: ""},
		{
			SafeLocatorHash: "h2", WarningKind: "tag_map_dropped", Reason: "null_tag_map",
			BackendKind: "local", Severity: "info", Actionability: "custom",
		},
	}
	grouped := GroupWarningsByKind(rows)
	if len(grouped) != 2 || len(grouped["h1"]["state_missing"]) != 3 ||
		len(grouped["h2"]["tag_map_dropped"]) != 2 {
		t.Fatalf("grouped = %+v", grouped)
	}
	summary := SummarizeWarnings(rows)
	// Summarize keys on kind/reason/backend only, so the blank-hash and
	// blank-backend rows also count: state_missing/s3_not_found(unknown),
	// state_missing/source_missing(s3, count 2),
	// state_missing/source_missing(unknown, the blank-hash row), and
	// tag_map_dropped/null_tag_map(local).
	if len(summary) != 4 {
		t.Fatalf("summary = %+v, want 4 buckets", summary)
	}
	if summary[0].Reason != "s3_not_found" || summary[0].ScopeClass != "unknown" ||
		summary[0].Severity != "blocking" {
		t.Errorf("summary[0] = %+v", summary[0])
	}
	if summary[1].Count != 2 || summary[1].ScopeClass != "s3" {
		t.Errorf("summary[1] = %+v", summary[1])
	}
	if summary[2].Count != 1 || summary[2].ScopeClass != "unknown" {
		t.Errorf("summary[2] = %+v", summary[2])
	}
	if summary[3].Actionability != "custom" {
		t.Errorf("summary[3] = %+v", summary[3])
	}
	if got := SummarizeWarnings([]LocatorWarning{{WarningKind: "k"}}); got != nil {
		t.Errorf("rows without reasons summarize to %v, want nil", got)
	}
}

func TestReportJSONFrom(t *testing.T) {
	t.Parallel()

	if ReportJSONFrom(Report{}) != nil {
		t.Fatal("empty report must project to nil")
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	report := Report{
		LastSerials:    []LocatorSerial{{SafeLocatorHash: "h", Serial: 7, ObservedAt: ts}},
		RecentWarnings: []LocatorWarning{{SafeLocatorHash: "h", WarningKind: "k", ObservedAt: ts}},
		WarningSummary: []WarningSummary{{WarningKind: "k", Reason: "r", ScopeClass: "s3", Count: 2}},
		WarningsByKind: map[string]map[string][]LocatorWarning{
			"h": {"k": {{SafeLocatorHash: "h", WarningKind: "k"}}},
		},
	}
	got := ReportJSONFrom(report)
	if got == nil || len(got.LastSerials) != 1 || got.LastSerials[0].ObservedAt != "2026-01-02T03:04:05Z" ||
		len(got.RecentWarnings) != 1 || len(got.WarningSummary) != 1 ||
		got.WarningSummary[0].Count != 2 || len(got.WarningsByKind["h"]["k"]) != 1 {
		t.Fatalf("ReportJSONFrom = %+v", got)
	}
}
