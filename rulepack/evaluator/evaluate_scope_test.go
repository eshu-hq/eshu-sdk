// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
)

func selfJoinPack() rulepack.Pack {
	return rulepack.Pack{
		APIVersion:   "correlation-pack/v1",
		Metadata:     rulepack.Metadata{Name: "scope-self-join", Version: "1.0.0", Domain: "test"},
		TiePolicy:    rulepack.TieAbstainAmbiguous,
		TruthCeiling: rulepack.TruthLevelDerived,
		Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: 100, MaxForEach: 8, MaxMatches: 4, MaxIntents: 100},
		Inputs: []rulepack.Input{
			{Name: "left", FactKind: "thing", Scope: rulepack.ScopeSame},
			{Name: "right", FactKind: "thing", Scope: rulepack.ScopeCross},
		},
		Indexes: []rulepack.Index{{Name: "by_key", Rule: "right_key", ConflictPolicy: rulepack.ConflictMarkAmbiguous}},
		Rules: []rulepack.Rule{
			{Name: "left_key", Kind: rulepack.RuleKindExtractKey, Input: "left", Key: &rulepack.Expr{Ref: "fact.attributes.peer"}},
			{Name: "right_key", Kind: rulepack.RuleKindExtractKey, Input: "right", Key: &rulepack.Expr{Ref: "fact.attributes.name"}},
			{Name: "join", Kind: rulepack.RuleKindMatch, Left: "left_key", Index: "by_key", MaxMatches: ptr(2)},
			{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
		},
		Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
	}
}

func TestEvaluateForScopeRestrictsSameScopeInputToTarget(t *testing.T) {
	t.Parallel()

	facts := []evaluator.Fact{
		fact("thing", "scope-1", "a1", map[string]any{"name": "a", "peer": "b"}),
		fact("thing", "scope-1", "b1", map[string]any{"name": "b", "peer": "a"}),
		fact("thing", "scope-2", "a2", map[string]any{"name": "a", "peer": "b"}),
	}
	p := selfJoinPack()

	got, err := evaluator.EvaluateForScope(p, "scope-1", facts)
	if err != nil {
		t.Fatalf("EvaluateForScope() error = %v", err)
	}
	lefts := map[string]bool{}
	for _, d := range got.Decisions {
		lefts[d.LeftFactID] = true
	}
	if lefts["a2"] {
		t.Fatalf("scope-1 run decided on a scope-2 fact through the same_scope input: %v", lefts)
	}
	if !lefts["a1"] || !lefts["b1"] {
		t.Fatalf("scope-1 run lost its own facts: %v", lefts)
	}
	cross := []evaluator.Fact{
		fact("thing", "scope-1", "a1", map[string]any{"name": "a", "peer": "z"}),
		fact("thing", "scope-2", "z2", map[string]any{"name": "z", "peer": "a"}),
	}
	res, err := evaluator.EvaluateForScope(p, "scope-1", cross)
	if err != nil {
		t.Fatalf("EvaluateForScope(cross) error = %v", err)
	}
	d := decisionByLeft(t, res, "a1")
	if d.RightFactID != "z2" {
		t.Fatalf("cross_scope input lost the foreign fact: %+v", d)
	}
	if d.LeftScopeID != "scope-1" || d.RightScopeID != "scope-2" {
		t.Fatalf("decision scopes = %q/%q, want scope-1/scope-2", d.LeftScopeID, d.RightScopeID)
	}

	all, err := evaluator.EvaluateForScope(p, "", facts)
	if err != nil {
		t.Fatal(err)
	}
	ref := mustEvaluate(t, p, facts)
	if len(all.Decisions) != len(ref.Decisions) || len(all.Decisions) <= len(got.Decisions) {
		t.Fatalf("empty target decisions = %d, Evaluate = %d, scoped = %d", len(all.Decisions), len(ref.Decisions), len(got.Decisions))
	}
}
