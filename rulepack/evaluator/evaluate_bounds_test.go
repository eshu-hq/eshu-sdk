// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func TestEvaluateBuildIndexIsLinearUnderSharedKey(t *testing.T) {
	t.Parallel()

	t.Run("duplicate for_each elements on one right fact collapse to one claimant", func(t *testing.T) {
		t.Parallel()

		p := rulepack.Pack{
			APIVersion:   "correlation-pack/v1",
			Metadata:     rulepack.Metadata{Name: "for-each-right-dedupe", Version: "1.0.0", Domain: "test"},
			TiePolicy:    rulepack.TieAbstainAmbiguous,
			TruthCeiling: rulepack.TruthLevelDerived,
			Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: 100, MaxForEach: 8, MaxMatches: 4, MaxIntents: 100},
			Inputs: []rulepack.Input{
				{Name: "left", FactKind: "left_fact", Scope: rulepack.ScopeCross},
				{Name: "right", FactKind: "right_fact", Scope: rulepack.ScopeCross},
			},
			Indexes: []rulepack.Index{
				{Name: "by_tag", Rule: "right_key", ConflictPolicy: rulepack.ConflictMarkAmbiguous},
			},
			Rules: []rulepack.Rule{
				{Name: "left_key", Kind: rulepack.RuleKindExtractKey, Input: "left", Key: &rulepack.Expr{Ref: "fact.attributes.tag"}},
				{
					Name:    "right_key",
					Kind:    rulepack.RuleKindExtractKey,
					Input:   "right",
					ForEach: &rulepack.ForEach{Path: "fact.attributes.tags", As: "tag", Max: 4},
					Key:     &rulepack.Expr{Ref: "tag"},
				},
				{Name: "join", Kind: rulepack.RuleKindMatch, Left: "left_key", Index: "by_tag", MaxMatches: ptr(2)},
				{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
			},
			Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
		}
		res := mustEvaluate(t, p, []evaluator.Fact{
			fact("left_fact", "s1", "l1", map[string]any{"tag": "shared"}),
			fact("right_fact", "s1", "r1", map[string]any{"tags": []any{"shared", "shared", "shared"}}),
		})
		d := decisionByLeft(t, res, "l1")
		if d.State != model.CandidateStateAdmitted || d.RightFactID != "r1" {
			t.Fatalf("decision = %+v, want admitted against r1", d)
		}
	})

	t.Run("40k facts under one shared key scale linearly rather than O(k^2)", func(t *testing.T) {
		t.Parallel()

		const (
			smallCount = 5_000
			largeCount = 40_000
		)
		makePack := func(n int) (rulepack.Pack, []evaluator.Fact) {
			p := rulepack.Pack{
				APIVersion:   "correlation-pack/v1",
				Metadata:     rulepack.Metadata{Name: "shared-key-linear", Version: "1.0.0", Domain: "test"},
				TiePolicy:    rulepack.TieAbstainAmbiguous,
				TruthCeiling: rulepack.TruthLevelDerived,
				Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: n + 10, MaxForEach: 4, MaxMatches: 4, MaxIntents: 100},
				Inputs: []rulepack.Input{
					{Name: "left", FactKind: "left_fact", Scope: rulepack.ScopeCross},
					{Name: "right", FactKind: "right_fact", Scope: rulepack.ScopeCross},
				},
				Indexes: []rulepack.Index{
					{Name: "by_shared", Rule: "right_key", ConflictPolicy: rulepack.ConflictMarkAmbiguous},
				},
				Rules: []rulepack.Rule{
					{Name: "left_key", Kind: rulepack.RuleKindExtractKey, Input: "left", Key: &rulepack.Expr{Literal: ptr("shared")}},
					{Name: "right_key", Kind: rulepack.RuleKindExtractKey, Input: "right", Key: &rulepack.Expr{Literal: ptr("shared")}},
					{Name: "join", Kind: rulepack.RuleKindMatch, Left: "left_key", Index: "by_shared", MaxMatches: ptr(3)},
					{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
				},
				Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
			}
			facts := make([]evaluator.Fact, 0, n+1)
			facts = append(facts, fact("left_fact", "s1", "l1", nil))
			for i := range n {
				facts = append(facts, fact("right_fact", "s1", fmt.Sprintf("r-%05d", i), nil))
			}
			return p, facts
		}

		smallPack, smallFacts := makePack(smallCount)
		largePack, largeFacts := makePack(largeCount)

		_ = mustEvaluate(t, smallPack, smallFacts)
		measureMedian := func(p rulepack.Pack, facts []evaluator.Fact) (time.Duration, evaluator.Result) {
			var durs [3]time.Duration
			var last evaluator.Result
			for i := range durs {
				start := time.Now()
				last = mustEvaluate(t, p, facts)
				durs[i] = time.Since(start)
			}
			slices.Sort(durs[:])
			return durs[1], last
		}

		smallDur, _ := measureMedian(smallPack, smallFacts)
		largeDur, res := measureMedian(largePack, largeFacts)

		d := decisionByLeft(t, res, "l1")
		if d.State != model.CandidateStateConflict || d.Reason != evaluator.ReasonMaxMatches {
			t.Fatalf("decision = %s/%s, want conflict/max_matches", d.State, d.Reason)
		}
		if len(d.CompetingWith) != 3 {
			t.Fatalf("CompetingWith = %v (len %d), want bounded len 3", d.CompetingWith, len(d.CompetingWith))
		}
		ratio := float64(largeDur) / float64(max(smallDur, time.Nanosecond))
		if ratio > 20.0 {
			t.Fatalf("8x bucket size scaling ratio = %.1fx (N=%d: %s, N=%d: %s), want <= 20x",
				ratio, smallCount, smallDur, largeCount, largeDur)
		}
	})
}

func TestEvaluateResolveTiesBoundsCompetingWith(t *testing.T) {
	t.Parallel()

	const (
		groupSize  = 2_000
		maxMatches = 4
	)
	for _, tc := range []struct {
		name      string
		tiePolicy rulepack.TiePolicy
		addLower  bool
		wantState model.CandidateState
	}{
		{"abstain_ambiguous_equal_confidence", rulepack.TieAbstainAmbiguous, true, model.CandidateStateAmbiguous},
		{"abstain_on_conflict", rulepack.TieAbstainOnConflict, false, model.CandidateStateConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rules := []rulepack.Rule{
				{Name: "left_key", Kind: rulepack.RuleKindExtractKey, Input: "left", Key: &rulepack.Expr{Literal: ptr("shared")}},
				{Name: "right_key", Kind: rulepack.RuleKindExtractKey, Input: "right", Key: &rulepack.Expr{Literal: ptr("shared")}},
				{Name: "join", Kind: rulepack.RuleKindMatch, Left: "left_key", Index: "by_shared", MaxMatches: ptr(maxMatches)},
				{
					Name: "admit_top", Kind: rulepack.RuleKindAdmit, Match: "join",
					When:          &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}},
					Confidence:    ptr(0.9),
					MinConfidence: ptr(0.8),
					GroupBy:       &rulepack.Expr{Literal: ptr("one-group")},
				},
			}
			if tc.addLower {
				rules = append(rules, rulepack.Rule{
					Name: "admit_lower", Kind: rulepack.RuleKindAdmit, Match: "join",
					When:          &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}},
					Confidence:    ptr(0.85),
					MinConfidence: ptr(0.8),
					GroupBy:       &rulepack.Expr{Literal: ptr("one-group")},
				})
			}
			p := rulepack.Pack{
				APIVersion:   "correlation-pack/v1",
				Metadata:     rulepack.Metadata{Name: "bounded-tie-group", Version: "1.0.0", Domain: "test"},
				TiePolicy:    tc.tiePolicy,
				TruthCeiling: rulepack.TruthLevelDerived,
				Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: groupSize + 10, MaxForEach: 4, MaxMatches: maxMatches, MaxIntents: groupSize*2 + 10},
				Inputs: []rulepack.Input{
					{Name: "left", FactKind: "left_fact", Scope: rulepack.ScopeCross},
					{Name: "right", FactKind: "right_fact", Scope: rulepack.ScopeCross},
				},
				Indexes: []rulepack.Index{
					{Name: "by_shared", Rule: "right_key", ConflictPolicy: rulepack.ConflictFirstWriterWins},
				},
				Rules:      rules,
				Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
			}
			facts := make([]evaluator.Fact, 0, groupSize+1)
			facts = append(facts, fact("right_fact", "s1", "r1", nil))
			for i := range groupSize {
				facts = append(facts, fact("left_fact", "s1", fmt.Sprintf("l-%04d", i), nil))
			}

			res := mustEvaluate(t, p, facts)
			for _, d := range res.Decisions {
				if len(d.CompetingWith) != maxMatches {
					t.Fatalf("decision %s (%s) CompetingWith len = %d, want bounded %d", d.ID, d.State, len(d.CompetingWith), maxMatches)
				}
				if slices.Contains(d.CompetingWith, d.ID) {
					t.Fatalf("decision %s lists itself in CompetingWith", d.ID)
				}
				if !slices.IsSorted(d.CompetingWith) {
					t.Fatalf("decision %s CompetingWith is not sorted: %v", d.ID, d.CompetingWith)
				}
				if d.Rule == "admit_top" && d.State != tc.wantState {
					t.Fatalf("decision %s state = %q, want %q", d.ID, d.State, tc.wantState)
				}
				if d.Rule == "admit_lower" && d.State != model.CandidateStateSuperseded {
					t.Fatalf("lower-confidence decision %s state = %q, want superseded", d.ID, d.State)
				}
			}
			for _, in := range intentsOfKind(res, evaluator.IntentAdmissionDecision) {
				parts := strings.Split(in.Properties["competing_with"], ",")
				if len(parts) != maxMatches {
					t.Fatalf("intent %s competing_with has %d entries, want bounded %d", in.ID, len(parts), maxMatches)
				}
			}
		})
	}
}

func TestEvaluateFailsFastOnIntentLimitBeforeMaterializingRecords(t *testing.T) {
	const (
		factCount   = 2_000
		tagsPerFact = 200
		maxIntents  = 10
	)
	p := rulepack.Pack{
		APIVersion:   "correlation-pack/v1",
		Metadata:     rulepack.Metadata{Name: "early-intent-bound", Version: "1.0.0", Domain: "test"},
		TiePolicy:    rulepack.TieAbstainAmbiguous,
		TruthCeiling: rulepack.TruthLevelDerived,
		Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: factCount + 10, MaxForEach: 256, MaxMatches: 16, MaxIntents: maxIntents},
		Inputs:       []rulepack.Input{{Name: "left", FactKind: "left_fact", Scope: rulepack.ScopeCross}},
		Rules: []rulepack.Rule{
			{
				Name: "left_key", Kind: rulepack.RuleKindExtractKey, Input: "left",
				ForEach: &rulepack.ForEach{Path: "fact.attributes.tags", As: "tag", Max: 256},
				Key:     &rulepack.Expr{Ref: "tag"},
			},
			{Name: "join", Kind: rulepack.RuleKindMatch, Left: "left_key", MaxMatches: ptr(16)},
			{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
		},
		Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
	}

	tags := make([]any, tagsPerFact)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag-%03d", i)
	}
	facts := make([]evaluator.Fact, factCount)
	for i := range facts {
		facts[i] = fact("left_fact", "s1", fmt.Sprintf("f-%04d", i), map[string]any{"tags": tags})
	}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := evaluator.Evaluate(p, facts)
	runtime.ReadMemStats(&after)

	if !errors.Is(err, evaluator.ErrIntentLimit) {
		t.Fatalf("Evaluate() error = %v, want %v", err, evaluator.ErrIntentLimit)
	}
	allocatedMB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
	if allocatedMB > 50 {
		t.Fatalf("Evaluate() allocated %.1f MB before returning ErrIntentLimit (want <= 50 MB)", allocatedMB)
	}
}

func TestEvaluateBoundsIntentlessExtractRecords(t *testing.T) {
	t.Parallel()

	t.Run("single rule exceeding HardMaxRecords", func(t *testing.T) {
		t.Parallel()

		const (
			factCount   = 1_000
			tagsPerFact = 200
		)
		p := rulepack.Pack{
			APIVersion:   "correlation-pack/v1",
			Metadata:     rulepack.Metadata{Name: "bounded-intentless-extract", Version: "1.0.0", Domain: "test"},
			TiePolicy:    rulepack.TieAbstainAmbiguous,
			TruthCeiling: rulepack.TruthLevelDerived,
			Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: factCount + 10, MaxForEach: 256, MaxMatches: 16, MaxIntents: 100},
			Inputs: []rulepack.Input{
				{Name: "small", FactKind: "small_fact", Scope: rulepack.ScopeCross},
				{Name: "big", FactKind: "big_fact", Scope: rulepack.ScopeCross},
			},
			Indexes: []rulepack.Index{{Name: "by_tag", Rule: "big_key", ConflictPolicy: rulepack.ConflictMarkAmbiguous}},
			Rules: []rulepack.Rule{
				{Name: "small_key", Kind: rulepack.RuleKindExtractKey, Input: "small", Key: &rulepack.Expr{Ref: "fact.id"}},
				{
					Name: "big_key", Kind: rulepack.RuleKindExtractKey, Input: "big",
					ForEach: &rulepack.ForEach{Path: "fact.attributes.tags", As: "tag", Max: 256},
					Key:     &rulepack.Expr{Ref: "tag"},
				},
				{Name: "join", Kind: rulepack.RuleKindMatch, Left: "small_key", Index: "by_tag", MaxMatches: ptr(4)},
				{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
			},
			Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
		}

		tags := make([]any, tagsPerFact)
		for i := range tags {
			tags[i] = fmt.Sprintf("tag-%03d", i)
		}
		facts := make([]evaluator.Fact, 0, factCount+1)
		facts = append(facts, fact("small_fact", "s1", "s-1", nil))
		for i := range factCount {
			facts = append(facts, fact("big_fact", "s1", fmt.Sprintf("b-%04d", i), map[string]any{"tags": tags}))
		}

		_, err := evaluator.Evaluate(p, facts)
		if !errors.Is(err, evaluator.ErrInputLimit) {
			t.Fatalf("Evaluate() error = %v, want %v", err, evaluator.ErrInputLimit)
		}
	})

	t.Run("cross-rule accumulation exceeding HardMaxRecords", func(t *testing.T) {
		t.Parallel()

		const (
			factCount   = 300
			tagsPerFact = 200
		)
		p := rulepack.Pack{
			APIVersion:   "correlation-pack/v1",
			Metadata:     rulepack.Metadata{Name: "bounded-cross-rule-extract", Version: "1.0.0", Domain: "test"},
			TiePolicy:    rulepack.TieAbstainAmbiguous,
			TruthCeiling: rulepack.TruthLevelDerived,
			Limits:       rulepack.Limits{MaxRules: 8, MaxExpressionDepth: 4, MaxInputFacts: factCount*2 + 10, MaxForEach: 256, MaxMatches: 16, MaxIntents: 100},
			Inputs: []rulepack.Input{
				{Name: "small", FactKind: "small_fact", Scope: rulepack.ScopeCross},
				{Name: "big_a", FactKind: "big_fact_a", Scope: rulepack.ScopeCross},
				{Name: "big_b", FactKind: "big_fact_b", Scope: rulepack.ScopeCross},
			},
			Indexes: []rulepack.Index{
				{Name: "by_tag_a", Rule: "big_key_a", ConflictPolicy: rulepack.ConflictMarkAmbiguous},
				{Name: "by_tag_b", Rule: "big_key_b", ConflictPolicy: rulepack.ConflictMarkAmbiguous},
			},
			Rules: []rulepack.Rule{
				{Name: "small_key", Kind: rulepack.RuleKindExtractKey, Input: "small", Key: &rulepack.Expr{Ref: "fact.id"}},
				{
					Name: "big_key_a", Kind: rulepack.RuleKindExtractKey, Input: "big_a",
					ForEach: &rulepack.ForEach{Path: "fact.attributes.tags", As: "tag", Max: 256},
					Key:     &rulepack.Expr{Ref: "tag"},
				},
				{
					Name: "big_key_b", Kind: rulepack.RuleKindExtractKey, Input: "big_b",
					ForEach: &rulepack.ForEach{Path: "fact.attributes.tags", As: "tag", Max: 256},
					Key:     &rulepack.Expr{Ref: "tag"},
				},
				{Name: "join", Kind: rulepack.RuleKindMatch, Left: "small_key", Index: "by_tag_a", MaxMatches: ptr(4)},
				{Name: "admit", Kind: rulepack.RuleKindAdmit, Match: "join", When: &rulepack.Predicate{Op: rulepack.PredExists, Left: &rulepack.Expr{Ref: "left.id"}}, Confidence: ptr(0.9), MinConfidence: ptr(0.8)},
			},
			Retraction: rulepack.Retraction{Key: &rulepack.Expr{Ref: "left.id"}},
		}

		tags := make([]any, tagsPerFact)
		for i := range tags {
			tags[i] = fmt.Sprintf("tag-%03d", i)
		}
		facts := make([]evaluator.Fact, 0, factCount*2+1)
		facts = append(facts, fact("small_fact", "s1", "s-1", nil))
		for i := range factCount {
			facts = append(facts,
				fact("big_fact_a", "s1", fmt.Sprintf("a-%04d", i), map[string]any{"tags": tags}),
				fact("big_fact_b", "s1", fmt.Sprintf("b-%04d", i), map[string]any{"tags": tags}),
			)
		}

		_, err := evaluator.Evaluate(p, facts)
		if !errors.Is(err, evaluator.ErrInputLimit) {
			t.Fatalf("Evaluate() error = %v, want %v", err, evaluator.ErrInputLimit)
		}
	})
}
