// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

func TestValidatePredicateAndRuleEdgeCases(t *testing.T) {
	t.Parallel()

	admitWith := func(p *rulepack.Pack, pr rulepack.Predicate) {
		p.Rules[ruleIdx(t, *p, "admit-ec2-uses-profile")].When = &pr
	}
	ref := func(s string) *rulepack.Expr { return &rulepack.Expr{Ref: s} }

	tests := []struct {
		name   string
		mutate func(t *testing.T, p *rulepack.Pack)
		want   string
	}{
		{"equals stray values", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredEquals, Left: ref("key"), Right: ref("key"), Values: []string{"a"}})
		}, "takes only left and right"},
		{"equals missing left", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredEquals, Right: ref("key")})
		}, "requires left"},
		{"equals missing right", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredEquals, Left: ref("key")})
		}, "requires right"},
		{"in stray right", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredIn, Left: ref("key"), Right: ref("key"), Values: []string{"a"}})
		}, "takes only left and values"},
		{"in empty values", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredIn, Left: ref("key")})
		}, "predicate in needs"},
		{"in blank value", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredIn, Left: ref("key"), Values: []string{"  "}})
		}, "in value must not be blank"},
		{"in valid passes? no bad left", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredIn, Left: ref("unknown.x"), Values: []string{"a"}})
		}, "not in scope"},
		{"exists stray right", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredExists, Left: ref("key"), Right: ref("key")})
		}, "takes only left"},
		{"is_true missing left", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredIsTrue})
		}, "requires left"},
		{"all_of stray left", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAllOf, Left: ref("key"), Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("key")}}})
		}, "takes only of"},
		{"all_of empty children", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAllOf})
		}, "invalid number of children"},
		{"not two children", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredNot, Of: []rulepack.Predicate{
				{Op: rulepack.PredExists, Left: ref("key")},
				{Op: rulepack.PredExists, Left: ref("key")},
			}})
		}, "invalid number of children"},
		{"aggregate stray left", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Left: ref("key")})
		}, "predicate aggregate takes"},
		{"aggregate bad over", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "nope.x", As: "x", Mode: rulepack.AggregateAll, Max: 1, Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("x")}}})
		}, "not in scope"},
		{"aggregate invalid as", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "left.attributes.x", As: "BAD", Mode: rulepack.AggregateAll, Max: 1, Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("key")}}})
		}, "is not a valid name"},
		{"aggregate shadows root", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "left.attributes.x", As: "left", Mode: rulepack.AggregateAll, Max: 1, Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("key")}}})
		}, "shadows a name already in scope"},
		{"aggregate unknown mode", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "left.attributes.x", As: "item", Mode: "some", Max: 1, Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("key")}}})
		}, "unknown aggregate mode"},
		{"aggregate bad max", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "left.attributes.x", As: "item", Mode: rulepack.AggregateAll, Max: 0, Of: []rulepack.Predicate{{Op: rulepack.PredExists, Left: ref("key")}}})
		}, "aggregate max must be within"},
		{"aggregate wrong of count", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: rulepack.PredAggregate, Over: "left.attributes.x", As: "item", Mode: rulepack.AggregateAll, Max: 1})
		}, "exactly one element predicate"},
		{"unknown predicate op", func(t *testing.T, p *rulepack.Pack) {
			admitWith(p, rulepack.Predicate{Op: "contains"})
		}, "unknown predicate op"},
		{"metadata bad name", func(t *testing.T, p *rulepack.Pack) { p.Metadata.Name = "BAD" }, "metadata.name"},
		{"metadata bad domain", func(t *testing.T, p *rulepack.Pack) { p.Metadata.Domain = "BAD" }, "metadata.domain"},
		{"metadata description too long", func(t *testing.T, p *rulepack.Pack) {
			p.Metadata.Description = strings.Repeat("a", rulepack.HardMaxTextLength+1)
		}, "metadata.description"},
		{"zero inputs", func(t *testing.T, p *rulepack.Pack) { p.Inputs = nil }, "inputs"},
		{"blank input fact_kind", func(t *testing.T, p *rulepack.Pack) { p.Inputs[0].FactKind = "  " }, "input fact_kind"},
		{"for_each shadows reserved", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].ForEach = &rulepack.ForEach{Path: "fact.attributes.items", As: "fact", Max: 2}
		}, "shadows a reserved name"},
		{"for_each max out of bounds", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].ForEach = &rulepack.ForEach{Path: "fact.attributes.items", As: "item", Max: 999}
		}, "for_each max"},
		{"extract_key missing key", func(t *testing.T, p *rulepack.Pack) { p.Rules[0].Key = nil }, "extract_key requires key"},
		{"extract_key unknown input", func(t *testing.T, p *rulepack.Pack) { p.Rules[0].Input = "missing" }, "unknown input"},
		{"derive unknown from", func(t *testing.T, p *rulepack.Pack) { p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].From = "nope" }, "from must name an admit rule"},
		{"derive empty emit", func(t *testing.T, p *rulepack.Pack) { p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].Emit = nil }, "emit needs"},
		{"derive unknown output", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].Emit = []string{"nope"}
		}, "unknown output"},
		{"derive duplicate output", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].Emit = []string{"uses-profile-edge", "uses-profile-edge"}
		}, "emitted twice"},
		{"explain unknown for", func(t *testing.T, p *rulepack.Pack) { p.Rules[ruleIdx(t, *p, "explain-ec2-uses-profile")].For = "nope" }, "for must name an admit rule"},
		{"explain blank message", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[ruleIdx(t, *p, "explain-ec2-uses-profile")].Message = " "
		}, "message must not be blank"},
		{"output unknown kind", func(t *testing.T, p *rulepack.Pack) { p.Outputs[0].Kind = "mystery" }, "unknown output kind"},
		{"edge missing label", func(t *testing.T, p *rulepack.Pack) { p.Outputs[0].Label = "" }, "requires label"},
		{"edge forbids id", func(t *testing.T, p *rulepack.Pack) { p.Outputs[0].ID = ref("key") }, "forbids id"},
		{"node_properties requires properties", func(t *testing.T, p *rulepack.Pack) {
			p.Outputs = append(p.Outputs, rulepack.Output{Name: "np", Kind: rulepack.OutputNodeProperties, ID: ref("key")})
			p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].Emit = append(p.Rules[ruleIdx(t, *p, "derive-ec2-uses-profile")].Emit, "np")
		}, "requires properties"},
		{"ref too many segments", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].Key = ref("fact.a.b.c.d.e.f.g.h")
		}, "more than"},
		{"ref invalid segment", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].Key = ref("fact.bad$seg")
		}, "invalid segment"},
		{"strip_prefix stray pattern", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].Key.Normalize = []rulepack.Normalizer{{Op: rulepack.NormStripPrefix, Arg: "a", Pattern: "^a$"}}
		}, "takes only arg"},
		{"regex_extract stray arg", func(t *testing.T, p *rulepack.Pack) {
			p.Rules[0].Key.Normalize = []rulepack.Normalizer{{Op: rulepack.NormRegexExtract, Arg: "a", Pattern: "^a$"}}
		}, "not arg"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, err := rulepack.Decode(readFixture(t, "ec2_uses_profile"))
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(t, &p)
			err = p.Validate()
			if !errors.Is(err, rulepack.ErrInvalid) {
				t.Fatalf("Validate() = %v, want ErrInvalid", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() = %v, want %q", err, tc.want)
			}
		})
	}
}
