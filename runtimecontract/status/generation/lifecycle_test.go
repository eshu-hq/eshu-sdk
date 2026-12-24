// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package generation

import (
	"strings"
	"testing"
	"time"
)

// Added for the SDK port (eshu-sdk#143): direct tests for the transition
// projection and filter normalization contract.

func TestCloneTransitions(t *testing.T) {
	t.Parallel()

	if CloneTransitions(nil) != nil {
		t.Fatal("empty input must clone to nil")
	}
	rows := []TransitionSnapshot{{ScopeID: "s1"}}
	cloned := CloneTransitions(rows)
	cloned[0].ScopeID = "mutated"
	if rows[0].ScopeID != "s1" {
		t.Fatal("CloneTransitions shares its backing array")
	}
}

func TestTransitionsTextAndJSON(t *testing.T) {
	t.Parallel()

	if TransitionsText(nil) != "none" || TransitionsJSON(nil) != nil {
		t.Fatal("empty input must render none/nil")
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	rows := []TransitionSnapshot{
		{ScopeID: " s ", GenerationID: "g", Status: "active", TriggerKind: "push", ObservedAt: ts},
		{},
	}
	text := TransitionsText(rows)
	if !strings.Contains(text, "scope=s generation=g status=active") ||
		!strings.Contains(text, "observed=2026-01-02T02:04:05Z") ||
		!strings.Contains(text, "; ") {
		t.Errorf("TransitionsText = %q", text)
	}
	jsonRows := TransitionsJSON(rows)
	if len(jsonRows) != 2 || jsonRows[0].ScopeID != "s" || jsonRows[0].ObservedAt != "2026-01-02T02:04:05Z" ||
		jsonRows[0].ActivatedAt != "" {
		t.Errorf("TransitionsJSON = %+v", jsonRows)
	}
}

func TestLifecycleFilterNormalize(t *testing.T) {
	t.Parallel()

	f := LifecycleFilter{ScopeID: " s ", Status: " active ", Limit: 0, Offset: -1}.Normalize()
	if f.ScopeID != "s" || f.Status != "active" || f.Limit != DefaultLifecycleLimit || f.Offset != 0 {
		t.Errorf("Normalize defaults = %+v", f)
	}
	f = LifecycleFilter{Limit: MaxLifecycleLimit + 1, Offset: MaxLifecycleOffset + 1}.Normalize()
	if f.Limit != MaxLifecycleLimit || f.Offset != MaxLifecycleOffset {
		t.Errorf("Normalize clamps = %+v", f)
	}
	f = LifecycleFilter{Repository: " r ", CollectorKind: " c ", SourceSystem: " ss ", GenerationID: " g ", Limit: 5}.Normalize()
	if f.Repository != "r" || f.CollectorKind != "c" || f.SourceSystem != "ss" || f.GenerationID != "g" || f.Limit != 5 {
		t.Errorf("Normalize trims = %+v", f)
	}
}

func TestLifecycleFilterHasScopeSelector(t *testing.T) {
	t.Parallel()

	if (LifecycleFilter{}).HasScopeSelector() || (LifecycleFilter{CollectorKind: "c"}).HasScopeSelector() {
		t.Error("broad filter must not report a scope selector")
	}
	for _, f := range []LifecycleFilter{
		{ScopeID: "s"}, {Repository: "r"}, {GenerationID: "g"},
	} {
		if !f.HasScopeSelector() {
			t.Errorf("%+v must report a scope selector", f)
		}
	}
}

func TestLifecycleTimestamp(t *testing.T) {
	t.Parallel()

	if LifecycleTimestamp(time.Time{}) != "" {
		t.Error("zero time must format empty")
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := LifecycleTimestamp(ts); got != "2026-01-02T03:04:05Z" {
		t.Errorf("LifecycleTimestamp = %q", got)
	}
}
