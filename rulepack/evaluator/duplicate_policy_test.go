// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"fmt"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

func TestDuplicatePolicyEvaluateOrderIndependent(t *testing.T) {
	t.Parallel()

	policies := []struct {
		policy rulepack.DuplicatePolicy
		want   string
	}{
		// Three facts with values X, Y, X where X has both the earliest and
		// latest LeftFactID/SourceOrderKey so X must always win regardless of
		// decision-hash evaluation order.
		{rulepack.DuplicateFirstWriterWins, "X"},
		{rulepack.DuplicateLastWriterWins, "X"},
		{rulepack.DuplicateMaxSourceOrderKey, "X"},
	}

	for _, tc := range policies {
		t.Run(string(tc.policy), func(t *testing.T) {
			t.Parallel()
			packYAML := fmt.Sprintf(`
api_version: correlation-pack/v1
metadata:
  name: dup_policy_test
  version: 0.1.0
  domain: test_domain
inputs:
  - name: item
    fact_kind: test.item
    scope: same_scope
duplicate_policy: %s
limits:
  max_rules: 8
  max_matches: 4
  max_for_each: 8
  max_intents: 64
  max_expression_depth: 6
  max_input_facts: 64
rules:
  - name: key_item
    kind: extract_key
    input: item
    key: { ref: fact.attributes.uid }
  - name: match_item
    kind: match
    left: key_item
    max_matches: 1
  - name: admit_item
    kind: admit
    match: match_item
    when: { op: exists, left: { ref: left.attributes.val } }
    confidence: 0.9
    min_confidence: 0.5
  - name: emit_item
    kind: derive
    from: admit_item
    emit: [item_node]
outputs:
  - name: item_node
    kind: node
    label: TestNode
    id: { ref: left.attributes.uid }
    properties:
      val: { ref: left.attributes.val }
retraction:
  key: { ref: left.attributes.uid }
`, tc.policy)
			p, err := rulepack.Decode([]byte(packYAML))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			for trial := range 64 {
				prefix := fmt.Sprintf("t%02d", trial)
				facts := []Fact{
					{ID: prefix + "-a", Kind: "test.item", ScopeID: "s1", SourceOrderKey: "001", Attributes: map[string]any{"uid": "node-1", "val": "X"}},
					{ID: prefix + "-m", Kind: "test.item", ScopeID: "s1", SourceOrderKey: "002", Attributes: map[string]any{"uid": "node-1", "val": "Y"}},
					{ID: prefix + "-z", Kind: "test.item", ScopeID: "s1", SourceOrderKey: "003", Attributes: map[string]any{"uid": "node-1", "val": "X"}},
				}
				res, err := Evaluate(p, facts)
				if err != nil {
					t.Fatalf("trial %d Evaluate() error = %v", trial, err)
				}
				var got string
				for _, in := range res.Intents {
					if in.Kind == IntentNode && in.ID == "node-1" {
						got = in.Properties["val"]
					}
				}
				if got != tc.want {
					t.Fatalf("trial %d policy=%s got val=%q, want %q", trial, tc.policy, got, tc.want)
				}
			}
		})
	}
}

func TestPresenceJoinListAndMapKVFailClosed(t *testing.T) {
	t.Parallel()

	notExists := func(expr rulepack.Expr) rulepack.Predicate {
		return rulepack.Predicate{
			Op: rulepack.PredNot,
			Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: &expr}},
		}
	}

	cases := []struct {
		name string
		expr rulepack.Expr
		env  env
		want tri
	}{
		{"join_list corrupt parent is unknown", rulepack.Expr{JoinList: "a.b"}, env{"a": "not-a-map"}, triUnknown},
		{"join_list wrong type scalar is unknown", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": 42}}, triUnknown},
		{"join_list wrong type map is unknown", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": map[string]any{}}}, triUnknown},
		{"join_list object elements are unknown", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": []any{map[string]any{"id": "sg-1"}}}}, triUnknown},
		{"join_list nil element is unknown", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": []any{nil}}}, triUnknown},
		{"join_list blank strings stay absent under not(exists)", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": []any{"  ", ""}}}, triTrue},
		{"join_list absent key is true under not(exists)", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{}}, triTrue},
		{"join_list empty slice is true under not(exists)", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": []any{}}}, triTrue},
		{"join_list non-empty is false under not(exists)", rulepack.Expr{JoinList: "a.b"}, env{"a": map[string]any{"b": []any{"x"}}}, triFalse},
		{"map_kv corrupt parent is unknown", rulepack.Expr{MapKV: "a.b"}, env{"a": "not-a-map"}, triUnknown},
		{"map_kv wrong type list is unknown", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": []any{"x"}}}, triUnknown},
		{"map_kv wrong type scalar is unknown", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": "str"}}, triUnknown},
		{"map_kv nested map value is unknown", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]any{"k": map[string]any{"x": "y"}}}}, triUnknown},
		{"map_kv nil value is unknown", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]any{"k": nil}}}, triUnknown},
		{"map_kv blank string value stays absent under not(exists)", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]any{"k": "  "}}}, triTrue},
		{"map_kv empty string map stays absent under not(exists)", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]string{}}}, triTrue},
		{"map_kv absent key is true under not(exists)", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{}}, triTrue},
		{"map_kv empty map is true under not(exists)", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]any{}}}, triTrue},
		{"map_kv non-empty is false under not(exists)", rulepack.Expr{MapKV: "a.b"}, env{"a": map[string]any{"b": map[string]any{"k": "v"}}}, triFalse},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := evalPredicate(notExists(tc.expr), tc.env, regexCache{}); got != tc.want {
				t.Fatalf("evalPredicate(not(exists)) = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOptionalPropertyNormalizerFailureDropsProperty(t *testing.T) {
	t.Parallel()

	coalesceBad := rulepack.Expr{
		Coalesce:  []rulepack.Expr{{Ref: "c"}},
		Normalize: []rulepack.Normalizer{{Op: rulepack.NormCIDRCanonical}},
	}
	if got, ok := evalExprAllowEmpty(coalesceBad, env{"c": "garbage"}, regexCache{}); ok {
		t.Fatalf("coalesce with failing normalizer = (%q, true), want (_, false)", got)
	}
	if got, ok := evalExprAllowEmpty(coalesceBad, env{"c": "10.1.2.3/8"}, regexCache{}); !ok || got != "10.0.0.0/8" {
		t.Fatalf("coalesce with valid CIDR = (%q, %v), want (10.0.0.0/8, true)", got, ok)
	}

	concatBad := rulepack.Expr{
		Concat:    []rulepack.Expr{{Ref: "a"}, {Ref: "b"}},
		Normalize: []rulepack.Normalizer{{Op: rulepack.NormCIDRCanonical}},
	}
	if got, ok := evalExprAllowEmpty(concatBad, env{"a": "not-", "b": "cidr"}, regexCache{}); ok {
		t.Fatalf("concat with failing normalizer = (%q, true), want (_, false)", got)
	}
	if got, ok := evalExprAllowEmpty(concatBad, env{"a": "10.1.2.3", "b": "/8"}, regexCache{}); !ok || got != "10.0.0.0/8" {
		t.Fatalf("concat with valid CIDR = (%q, %v), want (10.0.0.0/8, true)", got, ok)
	}
}
