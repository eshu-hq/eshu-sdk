// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

func TestEvalExprAllowEmptyAndPresenceHelpers(t *testing.T) {
	t.Parallel()

	if got, ok := evalExprAllowEmpty(rulepack.Expr{Literal: lit("")}, env{}, regexCache{}); !ok || got != "" {
		t.Fatalf("empty literal = (%q, %v), want (\"\", true)", got, ok)
	}
	if got, ok := evalExprAllowEmpty(rulepack.Expr{Ref: "empty"}, env{"empty": ""}, regexCache{}); !ok || got != "" {
		t.Fatalf("empty ref = (%q, %v), want (\"\", true)", got, ok)
	}
	if got, ok := evalExprAllowEmpty(rulepack.Expr{Ref: "empty", Normalize: []rulepack.Normalizer{{Op: rulepack.NormPortToken}}}, env{"empty": " "}, regexCache{}); !ok || got != "" {
		t.Fatalf("normalized empty port token = (%q, %v), want (\"\", true)", got, ok)
	}
	if _, ok := evalExprAllowEmpty(rulepack.Expr{Ref: "missing"}, env{}, regexCache{}); ok {
		t.Fatal("missing ref must remain unresolved")
	}
	if got, ok := evalExprAllowEmpty(rulepack.Expr{Coalesce: []rulepack.Expr{{Ref: "missing"}, {Ref: "empty"}}}, env{"empty": ""}, regexCache{}); !ok || got != "" {
		t.Fatalf("coalesce empty ref = (%q, %v), want (\"\", true)", got, ok)
	}
	if got, ok := evalExprAllowEmpty(rulepack.Expr{Concat: []rulepack.Expr{{Literal: lit("p:")}, {Ref: "empty"}}}, env{"empty": ""}, regexCache{}); !ok || got != "p:" {
		t.Fatalf("concat with empty ref = (%q, %v), want (\"p:\", true)", got, ok)
	}

	if v, state := evalPresence(rulepack.Expr{JoinList: "items"}, env{"items": []any{"b", "a"}}, regexCache{}); state != triTrue || v != "a,b" {
		t.Fatalf("evalPresence(join_list) = (%q, %v), want (\"a,b\", triTrue)", v, state)
	}
	if _, state := evalPresence(rulepack.Expr{JoinList: "items"}, env{}, regexCache{}); state != triFalse {
		t.Fatalf("evalPresence(join_list missing) = %v, want triFalse", state)
	}
	if v, state := evalPresence(rulepack.Expr{MapKV: "tags"}, env{"tags": map[string]any{"k": "v"}}, regexCache{}); state != triTrue || v != "k=v" {
		t.Fatalf("evalPresence(map_kv) = (%q, %v), want (\"k=v\", triTrue)", v, state)
	}
	if _, state := evalPresence(rulepack.Expr{MapKV: "tags"}, env{}, regexCache{}); state != triFalse {
		t.Fatalf("evalPresence(map_kv missing) = %v, want triFalse", state)
	}
}

func TestCollapseDuplicatePoliciesAndListProperties(t *testing.T) {
	t.Parallel()

	a := Intent{Kind: IntentNode, ID: "n1", LeftFactID: "f1", SourceOrderKey: "001", Properties: map[string]string{"v": "old"}}
	b := Intent{Kind: IntentNode, ID: "n1", LeftFactID: "f2", SourceOrderKey: "002", Properties: map[string]string{"v": "new"}}

	for _, tc := range []struct {
		name   string
		policy rulepack.DuplicatePolicy
		prev   Intent
		next   Intent
		wantID string
		wantOK bool
	}{
		{"default rejects", "", a, b, "", false},
		{"edge rejected", rulepack.DuplicateFirstWriterWins, Intent{Kind: IntentEdge, ID: "e1"}, Intent{Kind: IntentEdge, ID: "e1"}, "", false},
		{"first_writer_wins keeps earlier", rulepack.DuplicateFirstWriterWins, a, b, "f1", true},
		{"first_writer_wins swaps earlier", rulepack.DuplicateFirstWriterWins, b, a, "f1", true},
		{"last_writer_wins keeps later", rulepack.DuplicateLastWriterWins, a, b, "f2", true},
		{"last_writer_wins keeps prev when higher", rulepack.DuplicateLastWriterWins, b, a, "f2", true},
		{"max_source_order_key prefers higher key", rulepack.DuplicateMaxSourceOrderKey, a, b, "f2", true},
		{"max_source_order_key tiebreaks by LeftFactID", rulepack.DuplicateMaxSourceOrderKey, Intent{Kind: IntentNode, ID: "n1", LeftFactID: "f1", SourceOrderKey: "002"}, b, "f2", true},
		{"max_source_order_key keeps higher prev", rulepack.DuplicateMaxSourceOrderKey, b, a, "f2", true},
		{"mismatched labels reject collapse", rulepack.DuplicateFirstWriterWins, Intent{Kind: IntentNode, ID: "n1", Label: "ResourceA", LeftFactID: "f1"}, Intent{Kind: IntentNode, ID: "n1", Label: "ResourceB", LeftFactID: "f2"}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := &run{p: rulepack.Pack{DuplicatePolicy: tc.policy}}
			got, ok := r.collapseDuplicate(tc.prev, tc.next)
			if ok != tc.wantOK {
				t.Fatalf("collapseDuplicate ok = %v, want %v", ok, tc.wantOK)
			}
			if ok && got.LeftFactID != tc.wantID {
				t.Fatalf("collapseDuplicate winner LeftFactID = %q, want %q", got.LeftFactID, tc.wantID)
			}
		})
	}

	r := &run{p: rulepack.Pack{TruthCeiling: rulepack.TruthLevelDerived}}
	c := &candidate{
		scope: env{"uid": "n1", "items": []any{"z", "a"}, "tags": map[string]string{"env": "prod"}},
		d:     &Decision{TruthLevel: rulepack.TruthLevelDerived},
		match: matchRecord{left: record{fact: &Fact{SourceOrderKey: "k1"}}},
	}
	in, ok := r.render(c, rulepack.Output{
		Kind:               rulepack.OutputNode,
		Label:              "Resource",
		ID:                 &rulepack.Expr{Ref: "uid"},
		Properties:         map[string]rulepack.Expr{"items": {JoinList: "items"}},
		OptionalProperties: map[string]rulepack.Expr{"tags": {MapKV: "tags"}},
	})
	if !ok {
		t.Fatal("render() failed")
	}
	if !slices.Equal(in.ListProperties["items"], []string{"a", "z"}) {
		t.Fatalf("ListProperties[items] = %v, want [a z]", in.ListProperties["items"])
	}
	if !slices.Equal(in.ListProperties["tags"], []string{"env=prod"}) {
		t.Fatalf("ListProperties[tags] = %v, want [env=prod]", in.ListProperties["tags"])
	}

	// Normalized join_list / map_kv must omit ListProperties so it never diverges
	// from the normalized string written to Properties.
	normIn, ok := r.render(c, rulepack.Output{
		Kind:  rulepack.OutputNode,
		Label: "Resource",
		ID:    &rulepack.Expr{Ref: "uid"},
		Properties: map[string]rulepack.Expr{
			"items": {JoinList: "items", Normalize: []rulepack.Normalizer{{Op: rulepack.NormUpper}}},
		},
		OptionalProperties: map[string]rulepack.Expr{
			"tags": {MapKV: "tags", Normalize: []rulepack.Normalizer{{Op: rulepack.NormUpper}}},
		},
	})
	if !ok {
		t.Fatal("render() with normalized list expressions failed")
	}
	if normIn.Properties["items"] != "A,Z" || normIn.Properties["tags"] != "ENV=PROD" {
		t.Fatalf("normalized Properties = %v, want items=A,Z tags=ENV=PROD", normIn.Properties)
	}
	if len(normIn.ListProperties) != 0 {
		t.Fatalf("ListProperties = %v, want omitted when Normalize is set", normIn.ListProperties)
	}

	// Cover edge cases on evalJoinListItems, evalMapKVItems, evalExprAllowEmpty,
	// evalExpr proven-empty tracking, and normalizePortToken bounds.
	if _, ok := evalJoinListItems(env{"items": "not-a-list"}, "items"); ok {
		t.Fatal("non-list join_list must not resolve")
	}
	if _, ok := evalJoinListItems(env{"items": []any{map[string]any{}, "  "}}, "items"); ok {
		t.Fatal("join_list with only non-scalar/blank items must not resolve")
	}
	if _, ok := evalMapKVItems(env{"tags": "not-a-map"}, "tags"); ok {
		t.Fatal("non-map map_kv must not resolve")
	}
	if _, ok := evalMapKVItems(env{"tags": map[string]any{"": "v", "k": " ", "m": map[string]any{}}}, "tags"); ok {
		t.Fatal("map_kv with only blank/non-scalar entries must not resolve")
	}
	if _, ok := evalMapKVItems(env{"tags": map[string]string{"": "v", "k": " "}}, "tags"); ok {
		t.Fatal("string map_kv with only blank entries must not resolve")
	}
	if _, ok := evalExprAllowEmpty(rulepack.Expr{Ref: "bad"}, env{"bad": map[string]any{}}, regexCache{}); ok {
		t.Fatal("non-scalar ref must not resolve in evalExprAllowEmpty")
	}
	if _, ok := evalExprAllowEmpty(rulepack.Expr{Ref: "v", Normalize: []rulepack.Normalizer{{Op: rulepack.NormCIDRCanonical}}}, env{"v": "nope"}, regexCache{}); ok {
		t.Fatal("failing normalizer must fail evalExprAllowEmpty")
	}
	if _, ok := evalExprAllowEmpty(rulepack.Expr{Concat: []rulepack.Expr{{Ref: "missing"}}}, env{}, regexCache{}); ok {
		t.Fatal("concat with missing part must fail evalExprAllowEmpty")
	}
	if got, ok := evalExpr(rulepack.Expr{
		Coalesce:  []rulepack.Expr{{Ref: "v"}, {Literal: lit("")}},
		Normalize: []rulepack.Normalizer{{Op: rulepack.NormStripPrefix, Arg: "aws:"}},
	}, env{"v": "aws:"}, regexCache{}); ok {
		t.Fatalf("coalesce taken ref normalized to empty = (%q, true), want (_, false)", got)
	}
	if got, ok := evalExpr(rulepack.Expr{
		Coalesce: []rulepack.Expr{{Ref: "missing"}, {Literal: lit("")}},
	}, env{}, regexCache{}); !ok || got != "" {
		t.Fatalf("coalesce taking empty literal = (%q, %v), want (\"\", true)", got, ok)
	}
	if got, ok := evalExpr(rulepack.Expr{
		Concat:    []rulepack.Expr{{Literal: lit("x")}, {Literal: lit("")}},
		Normalize: []rulepack.Normalizer{{Op: rulepack.NormStripPrefix, Arg: "x"}},
	}, env{}, regexCache{}); ok {
		t.Fatalf("concat with non-empty literal normalized to empty = (%q, true), want (_, false)", got)
	}
	if got, ok := evalExpr(rulepack.Expr{Concat: []rulepack.Expr{{Literal: lit("")}, {Literal: lit("")}}}, env{}, regexCache{}); !ok || got != "" {
		t.Fatalf("concat of empty literals = (%q, %v), want (\"\", true)", got, ok)
	}
	if _, ok := evalExpr(rulepack.Expr{Coalesce: []rulepack.Expr{{Ref: "a"}}}, env{"a": ""}, regexCache{}); ok {
		t.Fatal("coalesce of empty ref must fail closed")
	}

	for _, tc := range []struct {
		in   string
		want string
	}{
		{"443.0", "443"},
		{"9223372036854774784.0", "9223372036854774784"},
		{"9223372036854775808", "9223372036854775808"},
		{"9223372036854775808.0", "9223372036854775808.0"},
		{"-9223372036854775808", "-9223372036854775808"},
		{"-9223372036854775808.0", "-9223372036854775808"},
		{"-9223372036854777856.0", "-9223372036854777856.0"},
		{"NaN", "NaN"},
		{"Inf", "Inf"},
		{"-Inf", "-Inf"},
	} {
		got, ok := normalizePortToken(tc.in)
		if !ok || got != tc.want {
			t.Errorf("normalizePortToken(%q) = (%q, %v), want (%q, true)", tc.in, got, ok, tc.want)
		}
	}
}
