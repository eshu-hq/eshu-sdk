// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/scope"

	statuscollector "github.com/eshu-hq/eshu-sdk/runtimecontract/status/collector"
)

// TestTerminalFailureDocTableMatchesTheCode stays in Eshu core: it reads the
// core operator doc by relative path and pins this port from the core side.

// failureClassCardinality is the number of distinct non-unknown values the
// failure_class label of eshu_runtime_coordinator_collector_terminal_failure_instances
// can take (the label adds unknown on top). Raising it is a deliberate
// decision: update the docs and the metric description with it.
const failureClassCardinality = 51

// TestBoundedFailureClassesStayBounded pins the label cardinality and the
// shape of every class: the set stays a small closed list of lowercase
// tokens, so the failure_class label can never grow with persisted text.
func TestBoundedFailureClassesStayBounded(t *testing.T) {
	t.Parallel()
	classes := statuscollector.BoundedFailureClasses()
	if len(classes) != failureClassCardinality {
		t.Fatalf("len(BoundedFailureClasses()) = %d, want %d (%v)", len(classes), failureClassCardinality, classes)
	}
	if slices.Contains(classes, statuscollector.UnknownFailureToken) {
		t.Fatalf("BoundedFailureClasses() holds %q, want it reported separately", statuscollector.UnknownFailureToken)
	}
	shape := regexp.MustCompile(`^[a-z][a-z_]{1,47}$`)
	for _, class := range classes {
		if !shape.MatchString(class) {
			t.Errorf("class %q is not a short lowercase snake_case token", class)
		}
	}
	if !slices.IsSorted(classes) || len(slices.Compact(slices.Clone(classes))) != len(classes) {
		t.Fatalf("BoundedFailureClasses() = %v, want sorted and unique", classes)
	}
	// Every kind's own set is inside the union, so no kind reports a class the
	// OpenAPI enum does not publish.
	for _, kind := range append(scope.AllCollectorKinds(), "hosted_vendor") {
		for _, class := range statuscollector.FailureClassesForKind(string(kind)) {
			if !slices.Contains(classes, class) {
				t.Errorf("kind %q reports %q, outside the published set", kind, class)
			}
		}
	}
}

// TestTerminalFailureDocTableMatchesTheCode stays in Eshu core: it reads core docs/source files by
// relative path and pins the SDK port against them from the core side.
