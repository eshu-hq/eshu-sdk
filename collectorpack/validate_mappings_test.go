// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func setField(p *collectorpack.Pack, mapping int, name string, f collectorpack.FieldSpec) {
	p.Mappings[mapping].Fields[name] = f
}

func TestValidateRejectsMappings(t *testing.T) {
	t.Parallel()
	runMutations(t, []mutation{
		{"none", func(p *collectorpack.Pack) { p.Mappings = nil }, "mappings must not be empty"},
		{"too many", func(p *collectorpack.Pack) { p.Mappings = make([]collectorpack.Mapping, 65) }, "mappings exceeds"},
		{"bad id", func(p *collectorpack.Pack) { p.Mappings[0].ID = "Service" }, "mappings[0].id"},
		{"duplicate id", func(p *collectorpack.Pack) { p.Mappings[1].ID = "service" }, "duplicate mapping id"},
		{"unknown endpoint", func(p *collectorpack.Pack) { p.Mappings[0].Endpoint = "ghost" }, "is not declared"},
		{"unknown kind", func(p *collectorpack.Pack) { p.Mappings[0].Kind = "made_up.kind" }, "no factschema payload schema"},
		{"traversal kind", func(p *collectorpack.Pack) { p.Mappings[0].Kind = "../observability.source_instance" }, "no factschema"},
		{"schema version", func(p *collectorpack.Pack) { p.Mappings[0].SchemaVersion = "1" }, "schema_version"},
		{"confidence", func(p *collectorpack.Pack) { p.Mappings[0].SourceConfidence = "unknown" }, "source_confidence"},
		{"no fields", func(p *collectorpack.Pack) { p.Mappings[0].Fields = nil }, "fields must not be empty"},
		{"field name", func(p *collectorpack.Pack) { setField(p, 0, "Bad", collectorpack.FieldSpec{Path: "id"}) }, "name \"Bad\""},
		{"sensitive field", func(p *collectorpack.Pack) {
			setField(p, 0, "api_token", collectorpack.FieldSpec{Path: "id"})
		}, "sensitive-shaped"},
		{"too many fields", func(p *collectorpack.Pack) {
			for i := range 70 {
				setField(p, 0, "f"+string(rune('a'+i%26))+string(rune('a'+i/26)), collectorpack.FieldSpec{Path: "id"})
			}
		}, "fields exceeds"},
		{"no source", func(p *collectorpack.Pack) { setField(p, 0, "x", collectorpack.FieldSpec{}) }, "exactly one of path"},
		{"two sources", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Path: "id", Config: "region"})
		}, "exactly one of path"},
		{"bad path", func(p *collectorpack.Pack) { setField(p, 0, "x", collectorpack.FieldSpec{Path: "a..b"}) }, "path \"a..b\""},
		{"bad config", func(p *collectorpack.Pack) { setField(p, 0, "x", collectorpack.FieldSpec{Config: "Region"}) }, "config \"Region\""},
		{"object literal", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Literal: map[string]any{"a": 1}})
		}, "literal must be"},
		{"long default", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Path: "id", Default: string(make([]byte, 600))})
		}, "default exceeds"},
		{"stable id ref", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{StableID: &collectorpack.StableIDRef{Namespace: "ns"}})
		}, "stable_id needs"},
		{"stable id ref field", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{StableID: &collectorpack.StableIDRef{
				Namespace: "ns", Fields: map[string]collectorpack.FieldSpec{"a": {}},
			}})
		}, "stable_id.fields.a"},
		{"bad coalesce child", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Coalesce: []collectorpack.FieldSpec{{}}})
		}, "exactly one of path"},
		{"too many concat", func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Concat: make([]collectorpack.FieldSpec, 65)})
		}, "coalesce or concat exceeds"},
		{"deep fields", func(p *collectorpack.Pack) {
			f := collectorpack.FieldSpec{Path: "id"}
			for range 7 {
				f = collectorpack.FieldSpec{Coalesce: []collectorpack.FieldSpec{f}}
			}
			setField(p, 0, "x", f)
		}, "field nesting exceeds"},
		{"source ref", func(p *collectorpack.Pack) { p.Mappings[0].SourceRefURI = &collectorpack.FieldSpec{} }, "source_ref_uri"},
	})
}

func TestValidateRejectsIdentity(t *testing.T) {
	t.Parallel()
	runMutations(t, []mutation{
		{"mode", func(p *collectorpack.Pack) { p.Mappings[0].Identity.Mode = "uuid" }, "identity: mode"},
		{"namespace", func(p *collectorpack.Pack) { p.Mappings[0].Identity.Namespace = "Bad NS" }, "namespace"},
		{"separator", func(p *collectorpack.Pack) { p.Mappings[1].Identity.Separator = "::::::::::" }, "separator"},
		{"stable id no ns", func(p *collectorpack.Pack) { p.Mappings[0].Identity.Namespace = "" }, "mode stable_id needs"},
		{"stable id parts", func(p *collectorpack.Pack) {
			p.Mappings[0].Identity.Parts = []collectorpack.FieldSpec{{Path: "id"}}
		}, "mode stable_id needs"},
		{"stable id field", func(p *collectorpack.Pack) {
			p.Mappings[0].Identity.Fields["id"] = collectorpack.FieldSpec{}
		}, "identity: fields.id"},
		{"sha no parts", func(p *collectorpack.Pack) { p.Mappings[1].Identity.Parts = nil }, "needs parts"},
		{"sha too many parts", func(p *collectorpack.Pack) {
			p.Mappings[1].Identity.Parts = make([]collectorpack.FieldSpec, 65)
		}, "parts exceeds"},
		{"sha bad part", func(p *collectorpack.Pack) { p.Mappings[1].Identity.Parts[0] = collectorpack.FieldSpec{} }, "parts[0]"},
	})
}

func TestValidateRejectsTransforms(t *testing.T) {
	t.Parallel()
	withTransforms := func(ts ...collectorpack.Transform) func(p *collectorpack.Pack) {
		return func(p *collectorpack.Pack) {
			setField(p, 0, "x", collectorpack.FieldSpec{Path: "id", Transforms: ts})
		}
	}
	runMutations(t, []mutation{
		{"unknown op", withTransforms(collectorpack.Transform{Op: "regex_replace"}), "closed transform"},
		{"missing arg", withTransforms(collectorpack.Transform{Op: collectorpack.OpTrimPrefix}), "requires arg"},
		{"stray arg", withTransforms(collectorpack.Transform{Op: collectorpack.OpLower, Arg: "x"}), "takes no arg"},
		{"long arg", withTransforms(collectorpack.Transform{Op: collectorpack.OpSplitFirst, Arg: string(make([]byte, 65))}), "arg exceeds"},
		{"stable id no ns", withTransforms(collectorpack.Transform{Op: collectorpack.OpStableID}), "namespace is required"},
		{"stable id bad ns", withTransforms(collectorpack.Transform{Op: collectorpack.OpStableID, Namespace: "A"}), "namespace \"A\""},
		{"drop no keys", withTransforms(collectorpack.Transform{Op: collectorpack.OpDropKeys}), "keys is required"},
		{"drop empty key", withTransforms(collectorpack.Transform{Op: collectorpack.OpDropKeys, Keys: []string{""}}), "keys entries"},
		{"drop too many", withTransforms(collectorpack.Transform{Op: collectorpack.OpDropKeys, Keys: make([]string, 65)}), "keys exceeds"},
		{"lookup no cache", withTransforms(collectorpack.Transform{Op: collectorpack.OpLookup}), "cache is required"},
		{"lookup missing cache", withTransforms(collectorpack.Transform{Op: collectorpack.OpLookup, Cache: "ghost"}), "not a declared lookup_cache"},
		{"chain too long", withTransforms(make([]collectorpack.Transform, 17)...), "transforms exceeds"},
	})
}

func TestValidateRejectsPredicates(t *testing.T) {
	t.Parallel()
	left := &collectorpack.FieldSpec{Path: "id"}
	when := func(pred collectorpack.Predicate) func(p *collectorpack.Pack) {
		return func(p *collectorpack.Pack) { p.Mappings[0].When = &pred }
	}
	deep := collectorpack.Predicate{Op: collectorpack.PredExists, Left: left}
	for range 6 {
		deep = collectorpack.Predicate{Op: collectorpack.PredNot, Of: []collectorpack.Predicate{deep}}
	}
	runMutations(t, []mutation{
		{"unknown op", when(collectorpack.Predicate{Op: "matches", Left: left}), "closed predicate"},
		{"equals no right", when(collectorpack.Predicate{Op: collectorpack.PredEquals, Left: left}), "wrong operands"},
		{"in no values", when(collectorpack.Predicate{Op: collectorpack.PredIn, Left: left}), "wrong operands"},
		{"exists extra", when(collectorpack.Predicate{Op: collectorpack.PredExists, Left: left, Values: []string{"a"}}), "wrong operands"},
		{"all of empty", when(collectorpack.Predicate{Op: collectorpack.PredAllOf}), "wrong operands"},
		{"not two", when(collectorpack.Predicate{Op: collectorpack.PredNot, Of: []collectorpack.Predicate{deep, deep}}), "exactly one predicate"},
		{"too many values", when(collectorpack.Predicate{Op: collectorpack.PredIn, Left: left, Values: make([]string, 65)}), "operands exceed"},
		{"bad side", when(collectorpack.Predicate{Op: collectorpack.PredExists, Left: &collectorpack.FieldSpec{}}), "exactly one of path"},
		{"too deep", when(deep), "nesting exceeds"},
	})
}
