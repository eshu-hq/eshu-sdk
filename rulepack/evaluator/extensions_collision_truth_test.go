// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"errors"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func TestSameContentRejectsCollidingCompositeKeys(t *testing.T) {
	t.Parallel()

	const raw = `
api_version: correlation-pack/v1
metadata: {name: composite_collision, version: 1.0.0, domain: composite_collision}
limits: {max_rules: 8, max_matches: 4, max_for_each: 4, max_intents: 100, max_expression_depth: 6, max_input_facts: 100}
inputs:
  - {name: src, fact_kind: src_fact}
rules:
  - name: extract-src
    kind: extract_key
    input: src
    key: {ref: fact.id}
  - name: match-src
    kind: match
    left: extract-src
    max_matches: 1
  - name: admit-src
    kind: admit
    match: match-src
    when: {op: exists, left: {ref: left.attributes.a}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-src
    kind: derive
    from: admit-src
    emit: [comp-edge]
outputs:
  - name: comp-edge
    kind: edge
    label: LINKS_TO
    from_keys:
      a: {ref: left.attributes.a}
      b: {ref: left.attributes.b}
    to_keys:
      c: {ref: left.attributes.c}
      d: {ref: left.attributes.d}
retraction:
  key: {ref: left.id}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	// Both facts produce identical NUL-joined From = "a=1\x00b=2\x00b=3" and
	// identical edge ID, but carry distinct FromKeys maps.
	_, err = evaluator.Evaluate(p, []evaluator.Fact{
		fact("src_fact", "s1", "f-1", map[string]any{"a": "1\x00b=2", "b": "3", "c": "x", "d": "y"}),
		fact("src_fact", "s1", "f-2", map[string]any{"a": "1", "b": "2\x00b=3", "c": "x", "d": "y"}),
	})
	if !errors.Is(err, evaluator.ErrIntentCollision) {
		t.Fatalf("FromKeys NUL collision err = %v, want ErrIntentCollision", err)
	}
	// Same check on ToKeys.
	_, err = evaluator.Evaluate(p, []evaluator.Fact{
		fact("src_fact", "s1", "f-1", map[string]any{"a": "1", "b": "2", "c": "x\x00d=y", "d": "z"}),
		fact("src_fact", "s1", "f-2", map[string]any{"a": "1", "b": "2", "c": "x", "d": "y\x00d=z"}),
	})
	if !errors.Is(err, evaluator.ErrIntentCollision) {
		t.Fatalf("ToKeys NUL collision err = %v, want ErrIntentCollision", err)
	}
}

func TestGroupByKeyPropagatesStaleAndPartialTruth(t *testing.T) {
	t.Parallel()

	const raw = `
api_version: correlation-pack/v1
metadata: {name: group_truth, version: 1.0.0, domain: group_truth}
limits: {max_rules: 16, max_matches: 4, max_for_each: 4, max_intents: 100, max_expression_depth: 6, max_input_facts: 100}
inputs:
  - {name: rules_in, fact_kind: owner_rule}
rules:
  - name: extract-owners
    kind: extract_key
    input: rules_in
    key: {ref: fact.attributes.group_key}
  - name: match-owners
    kind: match
    left: extract-owners
    max_matches: 1
  - name: rollup-owners
    kind: rollup
    left: extract-owners
    items: match-owners
    group_by_key: true
    classes:
      - name: active
        when: {op: exists, left: {ref: left.attributes.order_index}}
    collect:
      max_order:
        class: active
        mode: max_int
        expr: {ref: left.attributes.order_index}
  - name: admit-owner
    kind: admit
    match: rollup-owners
    when: {op: exists, left: {ref: rollup.values.max_order}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-owner
    kind: derive
    from: admit-owner
    emit: [declares-edge]
outputs:
  - name: declares-edge
    kind: edge
    label: DECLARES_CODEOWNER
    from: {ref: left.attributes.repo_id}
    to: {ref: left.attributes.owner}
    properties:
      order_index: {ref: rollup.values.max_order}
retraction:
  key: {ref: key}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// Higher-ID fact sharing group_key is Stale -> folded decision becomes stale.
	staleRes := mustEvaluate(t, p, []evaluator.Fact{
		fact("owner_rule", "s1", "f-1", map[string]any{"group_key": "g1", "repo_id": "r1", "owner": "@team-a", "order_index": 1}),
		{ID: "f-2", Kind: "owner_rule", ScopeID: "s1", Stale: true, Attributes: map[string]any{"group_key": "g1", "repo_id": "r1", "owner": "@team-a", "order_index": 2}},
	})
	if d := decisionByLeft(t, staleRes, "f-1"); d.State != model.CandidateStateStale {
		t.Fatalf("stale group_by_key decision = %s/%s, want stale", d.State, d.Reason)
	}
	if edges := intentsOfKind(staleRes, evaluator.IntentEdge); len(edges) != 0 {
		t.Fatalf("stale group_by_key emitted %d edges, want 0", len(edges))
	}

	// Higher-ID fact sharing group_key is TruthLevelPartial -> folded decision
	// and emitted edge clamp to partial.
	partialRes := mustEvaluate(t, p, []evaluator.Fact{
		fact("owner_rule", "s1", "f-1", map[string]any{"group_key": "g2", "repo_id": "r1", "owner": "@team-a", "order_index": 1}),
		{ID: "f-2", Kind: "owner_rule", ScopeID: "s1", TruthLevel: rulepack.TruthLevelPartial, Attributes: map[string]any{"group_key": "g2", "repo_id": "r1", "owner": "@team-a", "order_index": 2}},
	})
	if d := decisionByLeft(t, partialRes, "f-1"); d.State != model.CandidateStateAdmitted || d.TruthLevel != rulepack.TruthLevelPartial {
		t.Fatalf("partial group_by_key decision = %s/%q, want admitted/partial", d.State, d.TruthLevel)
	}
	edges := intentsOfKind(partialRes, evaluator.IntentEdge)
	if len(edges) != 1 || edges[0].TruthLevel != rulepack.TruthLevelPartial {
		t.Fatalf("partial group_by_key edges = %+v, want 1 edge with partial truth", edges)
	}
}
