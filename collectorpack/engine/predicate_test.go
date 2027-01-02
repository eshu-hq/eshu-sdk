// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func lit(v any) *collectorpack.FieldSpec   { return &collectorpack.FieldSpec{Literal: v} }
func at(p string) *collectorpack.FieldSpec { return &collectorpack.FieldSpec{Path: p} }
func leaf(o collectorpack.PredicateOp, l *collectorpack.FieldSpec) collectorpack.Predicate {
	return collectorpack.Predicate{Op: o, Left: l}
}

func TestPredicatesUseThreeValuedLogic(t *testing.T) {
	t.Parallel()
	// Items: a = fully known match; b = known mismatch; c = unknown (fields absent).
	body := `{"items":[
		{"id":"a","status":"active","on":true,"n":1,"tags":["x"]},
		{"id":"b","status":"disabled","on":false,"n":2,"tags":["y"]},
		{"id":"c"}]}`
	eq := func(l, r *collectorpack.FieldSpec) collectorpack.Predicate {
		return collectorpack.Predicate{Op: collectorpack.PredEquals, Left: l, Right: r}
	}
	in := collectorpack.Predicate{Op: collectorpack.PredIn, Left: at("status"), Values: []string{"active"}}
	not := func(p collectorpack.Predicate) collectorpack.Predicate {
		return collectorpack.Predicate{Op: collectorpack.PredNot, Of: []collectorpack.Predicate{p}}
	}
	all := func(ps ...collectorpack.Predicate) collectorpack.Predicate {
		return collectorpack.Predicate{Op: collectorpack.PredAllOf, Of: ps}
	}
	anyOf := func(ps ...collectorpack.Predicate) collectorpack.Predicate {
		return collectorpack.Predicate{Op: collectorpack.PredAnyOf, Of: ps}
	}
	cases := map[string]struct {
		when collectorpack.Predicate
		want []string
	}{
		"equals":              {eq(at("status"), lit("active")), []string{"a"}},
		"equals numeric":      {eq(at("n"), lit(1.0)), []string{"a"}},
		"not equals":          {collectorpack.Predicate{Op: collectorpack.PredNotEquals, Left: at("status"), Right: lit("active")}, []string{"b"}},
		"in":                  {in, []string{"a"}},
		"in object unknown":   {collectorpack.Predicate{Op: collectorpack.PredIn, Left: at("tags"), Values: []string{"x"}}, nil},
		"exists":              {leaf(collectorpack.PredExists, at("status")), []string{"a", "b"}},
		"not exists":          {leaf(collectorpack.PredNotExists, at("status")), []string{"c"}},
		"is true":             {leaf(collectorpack.PredIsTrue, at("on")), []string{"a"}},
		"is false":            {leaf(collectorpack.PredIsFalse, at("on")), []string{"b"}},
		"is true non-bool":    {leaf(collectorpack.PredIsTrue, at("status")), nil},
		"not unknown stays":   {not(in), []string{"b"}},
		"all of":              {all(in, leaf(collectorpack.PredIsTrue, at("on"))), []string{"a"}},
		"all of unknown":      {all(leaf(collectorpack.PredExists, at("id")), in), []string{"a"}},
		"any of":              {anyOf(in, leaf(collectorpack.PredIsFalse, at("on"))), []string{"a", "b"}},
		"any of known yes":    {anyOf(in, leaf(collectorpack.PredNotExists, at("status"))), []string{"a", "c"}},
		"not of not":          {not(not(leaf(collectorpack.PredIsTrue, at("on")))), []string{"a"}},
		"unknown op":          {collectorpack.Predicate{Op: "bogus"}, nil},
		"equals both unknown": {eq(at("missing"), at("missing")), nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			when := tc.when
			p.Mappings[0].When = &when
			r := &runner{pack: p, config: map[string]any{}}
			items, err := decodeBody(collectorpack.FormatJSON, []byte(body))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, item := range items.(map[string]any)["items"].([]any) {
				if r.eval(when, item) == yes {
					got = append(got, item.(map[string]any)["id"].(string))
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("matched %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWhenSuppressesUnknownThroughRun(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Mappings[0].When = &collectorpack.Predicate{Op: collectorpack.PredIsTrue, Left: at("on")}
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","on":true},{"id":"b","on":false},{"id":"c"}]}`)}})
	result := mustRun(t, baseOpts(p, doer))
	if got := payloadIDs(result); !reflect.DeepEqual(got, []string{"a"}) || result.Stats.FactsSuppressed != 2 {
		t.Fatalf("ids = %v stats = %+v", got, result.Stats)
	}
}

func TestItemModesAndUnwind(t *testing.T) {
	t.Parallel()
	p := basePack()
	ep := &p.Endpoints[0]
	ep.Format = collectorpack.FormatYAML
	ep.ItemsPath = "data"
	ep.ItemsMode = collectorpack.ItemsMapEntries
	ep.Unwind = []collectorpack.UnwindStep{
		{Path: "value", CarryKeys: map[string]string{"group": "key"}},
		{Path: "rules", CarryKeys: map[string]string{"group": "group", "interval": "interval"}},
	}
	p.Mappings[0].Identity.Parts = []collectorpack.FieldSpec{{Path: "group"}, {Literal: "/"}, {Coalesce: []collectorpack.FieldSpec{{Path: "id"}, {Path: "value"}}}}
	p.Mappings[0].Fields["source_instance_id"] = collectorpack.FieldSpec{Path: "group"}
	p.Mappings[0].Fields["interval"] = collectorpack.FieldSpec{Path: "interval", Transforms: []collectorpack.Transform{op(collectorpack.OpToString)}}
	body := "data:\n" +
		"  zeta:\n    - interval: 1m\n      rules: [{id: r1}, plain]\n    - {rules: not-a-list}\n" +
		"  alpha:\n    - interval: 30\n      rules: [{id: r2}]\n"
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(body)}})
	result := mustRun(t, baseOpts(p, doer))
	var keys []string
	for _, f := range result.Facts {
		keys = append(keys, f.StableFactKey+"@"+f.Payload["interval"].(string))
	}
	if want := []string{"alpha/r2@30", "zeta/plain@1m", "zeta/r1@1m"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
}

func TestItemShapeErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		mode collectorpack.ItemsMode
		body string
		want int
		err  error
	}{
		"single":         {collectorpack.ItemsSingle, `{"items":{"id":"a"}}`, 1, nil},
		"single null":    {collectorpack.ItemsSingle, `{"items":null}`, 0, nil},
		"missing path":   {collectorpack.ItemsArray, `{"other":[]}`, 0, nil},
		"empty body":     {collectorpack.ItemsArray, ``, 0, nil},
		"array mismatch": {collectorpack.ItemsArray, `{"items":{"id":"a"}}`, 0, ErrInvalidResponse},
		"map mismatch":   {collectorpack.ItemsMapEntries, `{"items":[1]}`, 0, ErrInvalidResponse},
		"huge number":    {collectorpack.ItemsArray, `{"items":[{"id":1e999}]}`, 0, ErrInvalidResponse},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Endpoints[0].ItemsMode = tc.mode
			doer := newDoer(map[string][]reply{"GET /base/items": {ok(tc.body)}})
			if tc.err != nil {
				runErr(t, baseOpts(p, doer), tc.err)
				return
			}
			if got := mustRun(t, baseOpts(p, doer)); len(got.Facts) != tc.want {
				t.Fatalf("facts = %d, want %d", len(got.Facts), tc.want)
			}
		})
	}
	p := basePack()
	p.Endpoints[0].Format = collectorpack.FormatYAML
	runErr(t, baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok("items: [\n")}})), ErrInvalidResponse)
}

func TestConfigNormalization(t *testing.T) {
	t.Parallel()
	when := time.Date(2026, 1, 2, 3, 4, 5, 6, time.FixedZone("x", 3600))
	got, err := normalize(map[string]any{
		"i": 1, "i32": int32(2), "u": uint64(3), "big": uint64(math.MaxUint64), "f": float32(0.5),
		"t": when, "list": []string{"a"}, "nested": map[any]any{1: true}, "nil": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"i": int64(1), "i32": int64(2), "u": int64(3), "big": float64(math.MaxUint64), "f": 0.5,
		"t": "2026-01-02T02:04:05.000000006Z", "list": []any{"a"}, "nested": map[string]any{"1": true}, "nil": nil,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalize = %#v", got)
	}
	for _, bad := range []any{[]any{struct{}{}}, map[any]any{"k": struct{}{}}} {
		if _, err := normalize(bad); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("normalize(%T) error = %v", bad, err)
		}
	}
}

func TestSleepContext(t *testing.T) {
	t.Parallel()
	if err := sleepContext(t.Context(), time.Millisecond); err != nil {
		t.Fatalf("sleepContext = %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("sleepContext(canceled) = %v", err)
	}
}

func TestSourceRefIsSanitized(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Mappings[0].SourceRefURI = &collectorpack.FieldSpec{Path: "url"}
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","url":"https://u:p@api.example.com/x?token=t#f"}]}`)}})
	result := mustRun(t, baseOpts(p, doer))
	if ref := result.Facts[0].SourceRef; ref != "https://api.example.com/x" {
		t.Fatalf("source ref = %q", ref)
	}
}
