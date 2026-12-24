// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package changedsince

import (
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): direct tests for filter
// normalization and selector predicates.

func TestFilterNormalizeAndPredicates(t *testing.T) {
	t.Parallel()

	f := Filter{ScopeID: " s ", SampleLimit: 0, Offset: -1}.Normalize()
	if f.ScopeID != "s" || f.SampleLimit != DefaultSampleLimit || f.Offset != 0 {
		t.Errorf("Normalize defaults = %+v", f)
	}
	f = Filter{Repository: " r ", SinceGenerationID: " g ", SampleLimit: MaxSampleLimit + 1, Offset: MaxSampleOffset + 1}.Normalize()
	if f.Repository != "r" || f.SinceGenerationID != "g" || f.SampleLimit != MaxSampleLimit || f.Offset != MaxSampleOffset {
		t.Errorf("Normalize clamps = %+v", f)
	}

	if (Filter{}).HasScopeSelector() || !(Filter{ScopeID: "s"}).HasScopeSelector() ||
		!(Filter{Repository: "r"}).HasScopeSelector() {
		t.Error("HasScopeSelector mismatch")
	}
	if (Filter{ScopeID: "s"}).HasConflictingScopeSelectors() ||
		!(Filter{ScopeID: "s", Repository: "r"}).HasConflictingScopeSelectors() {
		t.Error("HasConflictingScopeSelectors mismatch")
	}
	if (Filter{}).HasSinceReference() || !(Filter{SinceGenerationID: "g"}).HasSinceReference() ||
		!(Filter{SinceObservedAt: time.Unix(1, 0)}).HasSinceReference() {
		t.Error("HasSinceReference mismatch")
	}
}

func TestCountsTotalAndTimestamp(t *testing.T) {
	t.Parallel()

	if got := (Counts{Added: 1, Updated: 2, Unchanged: 3, Retired: 4, Superseded: 5}).Total(); got != 15 {
		t.Errorf("Total = %d, want 15", got)
	}
	if Timestamp(time.Time{}) != "" {
		t.Error("zero time must format empty")
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	if got := Timestamp(ts); got != "2026-01-02T02:04:05Z" {
		t.Errorf("Timestamp = %q", got)
	}
	if len(Classifications) == 0 || len(Categories) == 0 || len(ServiceCategories) != 7 {
		t.Error("classification/category registries must be populated")
	}
}

func TestServiceFilterNormalizeAndPredicates(t *testing.T) {
	t.Parallel()

	f := ServiceFilter{ServiceID: " svc ", SampleLimit: -1, Offset: -1}.Normalize()
	if f.ServiceID != "svc" || f.SampleLimit != DefaultSampleLimit || f.Offset != 0 {
		t.Errorf("Normalize defaults = %+v", f)
	}
	f = ServiceFilter{ScopeID: " s ", SinceGenerationID: " g ", SampleLimit: MaxSampleLimit + 1, Offset: MaxSampleOffset + 1}.Normalize()
	if f.ScopeID != "s" || f.SinceGenerationID != "g" || f.SampleLimit != MaxSampleLimit || f.Offset != MaxSampleOffset {
		t.Errorf("Normalize clamps = %+v", f)
	}
	if (ServiceFilter{}).HasServiceSelector() || !(ServiceFilter{ServiceID: "s"}).HasServiceSelector() {
		t.Error("HasServiceSelector mismatch")
	}
	if (ServiceFilter{}).HasSinceReference() || !(ServiceFilter{SinceGenerationID: "g"}).HasSinceReference() {
		t.Error("HasSinceReference mismatch")
	}
	if (ServiceSummary{}).Ambiguous() || !(ServiceSummary{AmbiguousScopeIDs: []string{"s"}}).Ambiguous() {
		t.Error("Ambiguous mismatch")
	}
}
