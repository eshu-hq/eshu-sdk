// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
)

// TestRunCompositeEdgeOwnershipAllSixCells runs the full offline suite over a
// pack that uses composite edge endpoints (from_keys, to_keys) and parallel
// edge identity (edge_identity_keys), so the v0.2.0 DSL additions are covered
// by schema validation (including the JSON re-encoding round trip),
// admission, suppression, abstention, determinism, and retraction. The hook
// asserts that two parallel edges between the same endpoints stay distinct.
func TestRunCompositeEdgeOwnershipAllSixCells(t *testing.T) {
	t.Parallel()

	hookCalls := 0
	report, err := Run(context.Background(), Options{
		PackPath: "../testdata/composite_edge_ownership.yaml",
		RetractionHook: func(_ context.Context, ev RetractionEvent) error {
			hookCalls++
			var edges []evaluator.Intent
			for _, in := range ev.Initial.Intents {
				if in.Kind == evaluator.IntentEdge {
					edges = append(edges, in)
				}
			}
			if len(edges) != 2 {
				t.Errorf("initial edges = %d, want 2 parallel edges: %+v", len(edges), edges)
				return nil
			}
			a, b := edges[0], edges[1]
			if a.From != b.From || a.ToKeys["ref"] != b.ToKeys["ref"] || a.ToKeys["org"] != b.ToKeys["org"] {
				t.Errorf("parallel edges should share endpoints: %+v vs %+v", a, b)
			}
			if a.ID == b.ID {
				t.Errorf("parallel edges share ID %q; edge_identity_keys must keep them distinct", a.ID)
			}
			// Edge IDs Eshu core's evaluator produces for the same pack and facts.
			wantIDs := map[string]bool{
				"OWNED_BY:5e38d10202a8e33184d4dbe519e67c5e": true,
				"OWNED_BY:d67067acbc05e209e990a2637efb27fa": true,
			}
			if !wantIDs[a.ID] || !wantIDs[b.ID] {
				t.Errorf("edge IDs = %q, %q; want core IDs %v", a.ID, b.ID, wantIDs)
			}
			if a.FromKeys["repo_id"] != "repo-1" || a.FromKeys["relative_path"] != "CODEOWNERS" {
				t.Errorf("FromKeys = %v, want repo_id/relative_path resolved", a.FromKeys)
			}
			if len(ev.RetractedKeys) != 1 || ev.RetractedKeys[0] != "r-1" {
				t.Errorf("RetractedKeys = %v, want [r-1]", ev.RetractedKeys)
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Run() error = %v, report = %+v", err, report)
	}
	passed, failed, skipped := report.Counts()
	if passed != 6 || failed != 0 || skipped != 0 {
		t.Fatalf("Counts() = (%d,%d,%d), want (6,0,0); report = %+v", passed, failed, skipped, report)
	}
	if hookCalls != 1 {
		t.Fatalf("hookCalls = %d, want 1", hookCalls)
	}
}
