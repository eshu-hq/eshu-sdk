// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

func TestScalarAndAsListAllNumericAndSliceTypes(t *testing.T) {
	t.Parallel()

	scalarCases := []struct {
		in   any
		want string
	}{
		{float32(2.5), "2.5"},
		{int8(-8), "-8"},
		{int16(16), "16"},
		{int32(32), "32"},
		{int64(64), "64"},
		{uint(1), "1"},
		{uint8(8), "8"},
		{uint16(16), "16"},
		{uint32(32), "32"},
		{uint64(64), "64"},
	}
	for _, tc := range scalarCases {
		got, ok := scalar(tc.in)
		if !ok || got != tc.want {
			t.Errorf("scalar(%T(%v)) = (%q, %v), want (%q, true)", tc.in, tc.in, got, ok, tc.want)
		}
	}

	if list, ok := asList([]map[string]any{{"a": 1}, {"b": 2}}); !ok || len(list) != 2 {
		t.Fatalf("asList([]map[string]any) = (%v, %v), want len 2", list, ok)
	}
	if list, ok := asList([]string{"x", "y"}); !ok || len(list) != 2 {
		t.Fatalf("asList([]string) = (%v, %v), want len 2", list, ok)
	}
	if _, ok := asList(123); ok {
		t.Fatal("asList(int) = true, want false")
	}
}

func TestEvalPredicateInAndPresenceBranches(t *testing.T) {
	t.Parallel()

	pr := rulepack.Predicate{Op: rulepack.PredIn, Left: &rulepack.Expr{Ref: "v"}, Values: []string{"a", "b"}}
	if got := evalPredicate(pr, env{"v": "a"}, regexCache{}); got != triTrue {
		t.Fatalf("PredIn hit = %v, want true", got)
	}
	if got := evalPredicate(pr, env{"v": "c"}, regexCache{}); got != triFalse {
		t.Fatalf("PredIn miss = %v, want false", got)
	}
	if got := evalPredicate(pr, env{}, regexCache{}); got != triUnknown {
		t.Fatalf("PredIn missing = %v, want unknown", got)
	}

	// evalPresence over concat and stable_id (parts & fields)
	concatExpr := rulepack.Expr{Concat: []rulepack.Expr{{Ref: "a"}, {Literal: lit(":")}, {Ref: "b"}}}
	if _, st := evalPresence(concatExpr, env{"a": "x", "b": "y"}, regexCache{}); st != triTrue {
		t.Fatalf("evalPresence(concat present) = %v, want true", st)
	}
	if _, st := evalPresence(concatExpr, env{"a": "x"}, regexCache{}); st != triFalse {
		t.Fatalf("evalPresence(concat missing) = %v, want false", st)
	}
	sidParts := rulepack.Expr{StableID: &rulepack.StableID{Namespace: "ns", Parts: []rulepack.Expr{{Ref: "a"}}}}
	if _, st := evalPresence(sidParts, env{"a": "x"}, regexCache{}); st != triTrue {
		t.Fatalf("evalPresence(stable_id parts) = %v, want true", st)
	}
	if _, st := evalPresence(sidParts, env{}, regexCache{}); st != triFalse {
		t.Fatalf("evalPresence(stable_id parts missing) = %v, want false", st)
	}
	sidFields := rulepack.Expr{StableID: &rulepack.StableID{Namespace: "ns", Fields: map[string]rulepack.Expr{"k": {Ref: "a"}}}}
	if _, st := evalPresence(sidFields, env{}, regexCache{}); st != triFalse {
		t.Fatalf("evalPresence(stable_id fields missing) = %v, want false", st)
	}
	if _, ok := applyNormalizer(rulepack.Normalizer{Op: "unknown"}, "x", regexCache{}); ok {
		t.Fatal("unknown normalizer should return false")
	}
}
