// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// nestedPack populates every map, slice, pointer, and any-typed field that
// Normalized must deep-copy.
func nestedPack() collectorpack.Pack {
	leaf := func(p string) collectorpack.FieldSpec {
		return collectorpack.FieldSpec{
			Path: p, Literal: map[string]any{"l": []any{"x", map[string]any{"y": "z"}}},
			Default:    []any{"d", map[string]any{"e": "f"}},
			Transforms: []collectorpack.Transform{{Op: collectorpack.OpDropKeys, Keys: []string{"k"}}},
		}
	}
	rich := leaf("a")
	rich.Coalesce = []collectorpack.FieldSpec{leaf("b")}
	rich.Concat = []collectorpack.FieldSpec{leaf("c")}
	rich.StableID = &collectorpack.StableIDRef{Namespace: "n", Fields: map[string]collectorpack.FieldSpec{"s": leaf("s")}}
	ratio := 0.5
	return collectorpack.Pack{
		Connection: collectorpack.Connection{AllowedHosts: []string{"a.example.com"}, DefaultHeaders: map[string]string{"Accept": "x"}},
		Auth: collectorpack.Auth{
			Headers:      map[string]string{"X-Id": "ENV_ID"},
			TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "ORG"},
		},
		Endpoints: []collectorpack.Endpoint{{
			ID: "e", Envelope: &collectorpack.EnvelopeSpec{StatusField: "s"},
			Query:       []collectorpack.QueryParam{{Name: "q", Values: []string{"1", "2"}}},
			Body:        map[string]any{"b": []any{"c", map[string]any{"d": "e"}}},
			Pagination:  &collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "p"},
			Unwind:      []collectorpack.UnwindStep{{Path: "u", CarryKeys: map[string]string{"k": "v"}}},
			ScopeCursor: &collectorpack.ScopeCursorSpec{Field: "f"},
			LookupCache: &collectorpack.LookupCacheSpec{Name: "c"},
			Fanout:      &collectorpack.FanoutSpec{Param: "id", DeadlineRatio: &ratio},
			Degrade:     []collectorpack.DegradeRule{{Status: 404}},
		}},
		Mappings: []collectorpack.Mapping{{
			ID: "m",
			When: &collectorpack.Predicate{
				Op: collectorpack.PredAllOf, Left: &rich, Right: &rich, Values: []string{"v"},
				Of: []collectorpack.Predicate{{Op: collectorpack.PredIn, Left: &rich, Values: []string{"w"}}},
			},
			Identity: collectorpack.IdentitySpec{
				Fields: map[string]collectorpack.FieldSpec{"i": rich}, Parts: []collectorpack.FieldSpec{rich},
			},
			SourceRefURI: &rich,
			Fields:       map[string]collectorpack.FieldSpec{"f": rich},
		}},
	}
}

// scribble overwrites every reachable scalar and adds a key to every map, so
// any container shared with another value shows the write there.
func scribble(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return
		}
		elem := v.Elem()
		if v.Kind() == reflect.Interface && elem.Kind() != reflect.Map && elem.Kind() != reflect.Slice {
			return
		}
		scribble(elem)
	case reflect.Struct:
		for i := range v.NumField() {
			scribble(v.Field(i))
		}
	case reflect.Slice:
		for i := range v.Len() {
			scribble(v.Index(i))
		}
	case reflect.Map:
		if v.IsNil() {
			return
		}
		for _, k := range v.MapKeys() {
			nv := reflect.New(v.Type().Elem()).Elem()
			nv.Set(v.MapIndex(k))
			if nv.Kind() == reflect.Interface && !nv.IsNil() && nv.Elem().Kind() == reflect.String {
				nv.Set(reflect.ValueOf("scribbled"))
			}
			scribble(nv)
			v.SetMapIndex(k, nv)
		}
		v.SetMapIndex(reflect.ValueOf("scribbled").Convert(v.Type().Key()), reflect.Zero(v.Type().Elem()))
	case reflect.String:
		if v.CanSet() {
			v.SetString("scribbled")
		}
	case reflect.Float64:
		if v.CanSet() {
			v.SetFloat(9)
		}
	case reflect.Int, reflect.Int64:
		if v.CanSet() {
			v.SetInt(9)
		}
	}
}

// assertNormalizedDeepCopy proves that writing through every container of
// raw.Normalized() leaves raw unchanged, and that the same writes through a
// shallow copy do reach raw, so the check can detect sharing.
func assertNormalizedDeepCopy(t *testing.T, raw collectorpack.Pack) {
	t.Helper()
	before, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	n := raw.Normalized()
	scribble(reflect.ValueOf(&n).Elem())
	if after, _ := json.Marshal(raw); string(after) != string(before) {
		t.Fatalf("writes to the normalized copy reached the receiver:\n%s\nwas\n%s", after, before)
	}
	shared := raw
	scribble(reflect.ValueOf(&shared).Elem())
	if mutated, _ := json.Marshal(raw); string(mutated) == string(before) {
		t.Fatal("writes through a shallow copy must reach the original, or this check cannot detect sharing")
	}
}
