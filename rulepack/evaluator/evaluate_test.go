// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func TestEvaluateAdmitsAndStampsIntents(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	digest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{instance("acct", "inst-1", nil), profile("acct", "prof-1")})

	if got := states(res)["inst-1->prof-1"]; got != model.CandidateStateAdmitted {
		t.Fatalf("state = %q, want admitted (decisions: %+v)", got, res.Decisions)
	}
	edges := intentsOfKind(res, evaluator.IntentEdge)
	if len(edges) != 1 {
		t.Fatalf("edge intents = %d, want 1", len(edges))
	}
	edge := edges[0]
	if edge.Label != "USES_PROFILE" || edge.From != instanceARN || edge.To != profileARN {
		t.Errorf("edge = %+v, want USES_PROFILE %s -> %s", edge, instanceARN, profileARN)
	}
	if edge.PackName != "ec2_uses_profile" || edge.PackVersion != "1.0.0" || edge.PackDigest != digest {
		t.Errorf("edge pack stamp = %s %s %s, want ec2_uses_profile 1.0.0 %s", edge.PackName, edge.PackVersion, edge.PackDigest, digest)
	}
	wantRules := []string{
		"extract-instance-profile-arn", "extract-profile-arn", "match-instance-to-profile",
		"admit-ec2-uses-profile", "derive-ec2-uses-profile", "explain-ec2-uses-profile",
	}
	if !slices.Equal(edge.MatchedRules, wantRules) {
		t.Errorf("matched rules = %v, want %v", edge.MatchedRules, wantRules)
	}
	if edge.TruthLevel != rulepack.TruthLevelDerived || edge.RetractionKey == "" {
		t.Errorf("truth level %q retraction key %q, want derived and non-empty", edge.TruthLevel, edge.RetractionKey)
	}
	if edge.Properties["source_fact"] != "inst-1" {
		t.Errorf("edge properties = %v, want source_fact inst-1", edge.Properties)
	}
	decisions := intentsOfKind(res, evaluator.IntentAdmissionDecision)
	if len(decisions) != 1 || decisions[0].State != model.CandidateStateAdmitted || decisions[0].RetractionKey != edge.RetractionKey {
		t.Fatalf("admission_decision intents = %+v, want one admitted sharing the edge retraction key", decisions)
	}
	if res.PackDigest != digest || res.Stats.ByState[model.CandidateStateAdmitted] != 1 || res.Stats.Intents != len(res.Intents) {
		t.Errorf("result digest/stats = %s %+v", res.PackDigest, res.Stats)
	}
	if d := res.Decisions[0]; d.Explanation["message"] == "" || d.Explanation["profile_arn"] != profileARN {
		t.Errorf("explanation = %v, want message and resolved profile_arn", d.Explanation)
	}
}

func TestEvaluateSuppressesWithoutEvidence(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	tests := []struct {
		name       string
		facts      []evaluator.Fact
		wantState  model.CandidateState
		wantReason string
	}{
		{"profile fact absent", []evaluator.Fact{instance("acct", "inst-1", nil)}, model.CandidateStateMissingEvidence, evaluator.ReasonNoMatch},
		{"profile in another scope under same_scope", []evaluator.Fact{instance("acct-a", "inst-1", nil), profile("acct-b", "prof-1")}, model.CandidateStateMissingEvidence, evaluator.ReasonNoMatch},
		{
			"instance has no profile attribute",
			[]evaluator.Fact{
				fact("aws_ec2_instance", "acct", "inst-1", map[string]any{"arn": instanceARN}), profile("acct", "prof-1"),
			},
			model.CandidateStateMissingEvidence, evaluator.ReasonKeyUnresolved,
		},
		{
			"profile arn differs in case only",
			[]evaluator.Fact{
				instance("acct", "inst-1", nil),
				fact("aws_iam_instance_profile", "acct", "prof-1", map[string]any{"arn": "ARN:AWS:IAM::111122223333:INSTANCE-PROFILE/WEB"}),
			},
			model.CandidateStateMissingEvidence, evaluator.ReasonNoMatch,
		},
		{
			"stale profile",
			[]evaluator.Fact{
				instance("acct", "inst-1", nil),
				{ID: "prof-1", Kind: "aws_iam_instance_profile", ScopeID: "acct", Stale: true, Attributes: map[string]any{"arn": profileARN}},
			},
			model.CandidateStateStale, evaluator.ReasonStaleEvidence,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := mustEvaluate(t, p, tc.facts)
			d := decisionByLeft(t, res, "inst-1")
			if d.State != tc.wantState || d.Reason != tc.wantReason {
				t.Fatalf("decision = %s/%s, want %s/%s", d.State, d.Reason, tc.wantState, tc.wantReason)
			}
			if n := len(intentsOfKind(res, evaluator.IntentEdge)); n != 0 {
				t.Fatalf("edge intents = %d, want 0 for a non-admitted decision", n)
			}
			if n := len(intentsOfKind(res, evaluator.IntentAdmissionDecision)); n != 1 {
				t.Fatalf("admission_decision intents = %d, want 1 so the negative outcome stays visible", n)
			}
		})
	}
}

func TestEvaluateCrossScopeIndexJoinsAcrossScopes(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "iam_instance_profile_role")
	role := fact("aws_iam_role", "global", "role-1", map[string]any{"arn": "arn:aws:iam::111122223333:role/web"})
	prof := fact("aws_iam_instance_profile", "us-east-1", "prof-1", map[string]any{
		"arn": profileARN, "roles": []any{map[string]any{"arn": "arn:aws:iam::111122223333:role/web"}},
	})
	res := mustEvaluate(t, p, []evaluator.Fact{prof, role})
	if got := states(res)["prof-1->role-1"]; got != model.CandidateStateAdmitted {
		t.Fatalf("cross_scope join state = %q, want admitted", got)
	}
	same := p
	same.Inputs = slices.Clone(p.Inputs)
	for i := range same.Inputs {
		same.Inputs[i].Scope = rulepack.ScopeSame
	}
	res = mustEvaluate(t, same, []evaluator.Fact{prof, role})
	if got := decisionByLeft(t, res, "prof-1").State; got != model.CandidateStateMissingEvidence {
		t.Fatalf("same_scope join state = %q, want missing_evidence", got)
	}
}

func TestEvaluateIndexConflictPolicies(t *testing.T) {
	t.Parallel()

	dup := func(id string) evaluator.Fact { return profile("acct", id) }
	t.Run("mark_ambiguous abstains and names the claimants", func(t *testing.T) {
		t.Parallel()
		res := mustEvaluate(t, loadFixture(t, "ec2_uses_profile"), []evaluator.Fact{instance("acct", "inst-1", nil), dup("prof-b"), dup("prof-a")})
		d := decisionByLeft(t, res, "inst-1")
		if d.State != model.CandidateStateAmbiguous || d.Reason != evaluator.ReasonIndexAmbiguous {
			t.Fatalf("decision = %s/%s, want ambiguous/index_ambiguous", d.State, d.Reason)
		}
		if !slices.Equal(d.CompetingWith, []string{"prof-a", "prof-b"}) {
			t.Errorf("CompetingWith = %v, want both claimants in sorted order", d.CompetingWith)
		}
		if n := len(intentsOfKind(res, evaluator.IntentEdge)); n != 0 {
			t.Errorf("edge intents = %d, want 0 for an ambiguous join", n)
		}
	})
	t.Run("more claimants than max_matches is a conflict", func(t *testing.T) {
		t.Parallel()
		p := loadFixture(t, "ec2_uses_profile")
		for i := range p.Rules {
			if p.Rules[i].Kind == rulepack.RuleKindMatch {
				p.Rules[i].MaxMatches = ptr(2)
			}
		}
		res := mustEvaluate(t, p, []evaluator.Fact{instance("acct", "inst-1", nil), dup("p1"), dup("p2"), dup("p3")})
		d := decisionByLeft(t, res, "inst-1")
		if d.State != model.CandidateStateConflict || d.Reason != evaluator.ReasonMaxMatches || len(d.CompetingWith) != 2 {
			t.Fatalf("decision = %s/%s competing=%v, want conflict/max_matches_exceeded listing 2", d.State, d.Reason, d.CompetingWith)
		}
	})
	t.Run("first_writer_wins keeps the first in sorted order, not input order", func(t *testing.T) {
		t.Parallel()
		p := loadFixture(t, "s3_logs_to")
		src := fact("aws_s3_bucket", "acct", "src", map[string]any{"arn": "arn:aws:s3:::src", "name": "src", "logging_target_bucket": " Logs "})
		mk := func(id string) evaluator.Fact {
			return fact("aws_s3_bucket", "acct", id, map[string]any{"arn": "arn:aws:s3:::" + id, "name": "logs"})
		}
		for _, order := range [][]evaluator.Fact{{src, mk("z-logs"), mk("a-logs")}, {mk("a-logs"), mk("z-logs"), src}} {
			res := mustEvaluate(t, p, order)
			d := decisionByLeft(t, res, "src")
			if d.State != model.CandidateStateAdmitted || d.RightFactID != "a-logs" {
				t.Fatalf("decision = %s right=%q, want admitted to a-logs", d.State, d.RightFactID)
			}
			if res.Stats.Shadowed != 1 {
				t.Errorf("Shadowed = %d, want 1", res.Stats.Shadowed)
			}
		}
	})
}

func TestEvaluateConfidenceStates(t *testing.T) {
	t.Parallel()

	facts := []evaluator.Fact{instance("acct", "inst-1", nil), profile("acct", "prof-1")}
	prov := 0.8
	tests := []struct {
		name      string
		conf, min float64
		prov      *float64
		want      model.CandidateState
		reason    string
	}{
		{"at threshold admits", 0.9, 0.9, nil, model.CandidateStateAdmitted, evaluator.ReasonAdmitted},
		{"just below threshold rejects", 0.89, 0.9, nil, model.CandidateStateRejected, evaluator.ReasonLowConfidence},
		{"provisional band", 0.85, 0.9, &prov, model.CandidateStateProvisional, evaluator.ReasonBelowThreshold},
		{"below provisional band rejects", 0.7, 0.9, &prov, model.CandidateStateRejected, evaluator.ReasonLowConfidence},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := loadFixture(t, "ec2_uses_profile")
			for i := range p.Rules {
				if p.Rules[i].Kind == rulepack.RuleKindAdmit {
					p.Rules[i].Confidence, p.Rules[i].MinConfidence, p.Rules[i].ProvisionalMinConfidence = ptr(tc.conf), ptr(tc.min), tc.prov
				}
			}
			res := mustEvaluate(t, p, facts)
			d := decisionByLeft(t, res, "inst-1")
			if d.State != tc.want || d.Reason != tc.reason {
				t.Fatalf("decision = %s/%s, want %s/%s", d.State, d.Reason, tc.want, tc.reason)
			}
			if tc.want != model.CandidateStateAdmitted && len(intentsOfKind(res, evaluator.IntentEdge)) != 0 {
				t.Fatal("a non-admitted decision emitted a graph intent")
			}
		})
	}
}

func TestEvaluateTruthCeilingClamps(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	tests := []struct {
		name        string
		instTier    rulepack.TruthLevel
		wantLevel   rulepack.TruthLevel
		wantClamped bool
	}{
		{"unset evidence tier counts as the core ceiling", "", rulepack.TruthLevelDerived, false},
		{"derived evidence keeps derived", rulepack.TruthLevelDerived, rulepack.TruthLevelDerived, false},
		{"exact evidence is still capped at derived", rulepack.TruthLevelExact, rulepack.TruthLevelDerived, false},
		{"partial evidence clamps the output down", rulepack.TruthLevelPartial, rulepack.TruthLevelPartial, true},
		{"fallback evidence clamps further", rulepack.TruthLevelFallback, rulepack.TruthLevelFallback, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			inst := instance("acct", "inst-1", nil)
			inst.TruthLevel = tc.instTier
			res := mustEvaluate(t, p, []evaluator.Fact{inst, profile("acct", "prof-1")})
			edges := intentsOfKind(res, evaluator.IntentEdge)
			if len(edges) != 1 || edges[0].TruthLevel != tc.wantLevel {
				t.Fatalf("edges = %+v, want one at %q", edges, tc.wantLevel)
			}
			d := decisionByLeft(t, res, "inst-1")
			if d.TruthClamped != tc.wantClamped || d.TruthLevel != tc.wantLevel {
				t.Errorf("decision truth = %q clamped=%v, want %q clamped=%v", d.TruthLevel, d.TruthClamped, tc.wantLevel, tc.wantClamped)
			}
			if got := res.Stats.Clamped; (got == 1) != tc.wantClamped {
				t.Errorf("Stats.Clamped = %d, want clamped=%v", got, tc.wantClamped)
			}
		})
	}
	t.Run("a pack cannot declare a level above the ceiling", func(t *testing.T) {
		t.Parallel()
		bad := loadFixture(t, "ec2_uses_profile")
		bad.TruthCeiling = rulepack.TruthLevelExact
		if _, err := evaluator.Evaluate(bad, nil); !errors.Is(err, rulepack.ErrInvalid) {
			t.Fatalf("Evaluate(truth_ceiling exact) error = %v, want ErrInvalid", err)
		}
		bad = loadFixture(t, "ec2_uses_profile")
		bad.TruthCeiling = rulepack.TruthLevelPartial
		if _, err := evaluator.Evaluate(bad, nil); !errors.Is(err, rulepack.ErrInvalid) {
			t.Fatalf("Evaluate(output above ceiling) error = %v, want ErrInvalid", err)
		}
	})
}

func TestEvaluateFailsClosedOnBoundsAndBadInput(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	t.Run("invalid pack", func(t *testing.T) {
		t.Parallel()
		bad := p
		bad.Rules = slices.Clone(p.Rules)
		bad.Rules[3].Confidence = ptr(math.NaN())
		if _, err := evaluator.Evaluate(bad, nil); !errors.Is(err, rulepack.ErrInvalid) {
			t.Fatalf("error = %v, want ErrInvalid", err)
		}
	})
	t.Run("too many input facts", func(t *testing.T) {
		t.Parallel()
		small := p
		small.Limits.MaxInputFacts = 2
		facts := []evaluator.Fact{instance("a", "i1", nil), instance("a", "i2", nil), profile("a", "p1")}
		if _, err := evaluator.Evaluate(small, facts); !errors.Is(err, evaluator.ErrInputLimit) {
			t.Fatalf("error = %v, want ErrInputLimit", err)
		}
	})
	t.Run("intent limit returns an error and no partial result", func(t *testing.T) {
		t.Parallel()
		small := p
		small.Limits.MaxIntents = 1
		res, err := evaluator.Evaluate(small, []evaluator.Fact{instance("a", "i1", nil), profile("a", "p1")})
		if !errors.Is(err, evaluator.ErrIntentLimit) {
			t.Fatalf("error = %v, want ErrIntentLimit", err)
		}
		if len(res.Intents) != 0 || len(res.Decisions) != 0 {
			t.Fatalf("result = %+v, want empty on error", res)
		}
	})
	t.Run("malformed and duplicate facts", func(t *testing.T) {
		t.Parallel()
		for name, facts := range map[string][]evaluator.Fact{
			"blank id":      {fact("aws_ec2_instance", "a", "", nil)},
			"blank scope":   {fact("aws_ec2_instance", "", "i1", nil)},
			"duplicate":     {instance("a", "i1", nil), instance("a", "i1", nil)},
			"unknown level": {{ID: "i1", Kind: "k", ScopeID: "a", TruthLevel: "certain"}},
		} {
			if _, err := evaluator.Evaluate(p, facts); !errors.Is(err, evaluator.ErrInvalidFact) {
				t.Errorf("%s: error = %v, want ErrInvalidFact", name, err)
			}
		}
		if _, err := evaluator.Evaluate(p, []evaluator.Fact{instance("a", "i1", nil), instance("b", "i1", nil)}); err != nil {
			t.Errorf("same id in two scopes: error = %v, want nil", err)
		}
	})
	t.Run("same intent identity with different content collides", func(t *testing.T) {
		t.Parallel()
		_, err := evaluator.Evaluate(p, []evaluator.Fact{instance("a", "i1", nil), instance("a", "i2", nil), profile("a", "p1")})
		if !errors.Is(err, evaluator.ErrIntentCollision) {
			t.Fatalf("error = %v, want ErrIntentCollision", err)
		}
	})
	t.Run("an output that cannot resolve downgrades the decision and emits nothing", func(t *testing.T) {
		t.Parallel()
		noARN := fact("aws_ec2_instance", "a", "i1", map[string]any{"iam_instance_profile_arn": profileARN})
		res := mustEvaluate(t, p, []evaluator.Fact{noARN, profile("a", "p1")})
		d := decisionByLeft(t, res, "i1")
		if d.State != model.CandidateStateMissingEvidence || d.Reason != evaluator.ReasonOutputUnresolved {
			t.Fatalf("decision = %s/%s, want missing_evidence/output_unresolved", d.State, d.Reason)
		}
		if n := len(intentsOfKind(res, evaluator.IntentEdge)); n != 0 {
			t.Fatalf("edges = %d, want 0: never publish a partial write set", n)
		}
	})
}

func TestEvaluateIsOrderIndependent(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	facts := []evaluator.Fact{
		instance("acct", "i-ok", nil),
		fact("aws_ec2_instance", "acct", "i-ambiguous", map[string]any{"arn": "arn:aws:ec2:::instance/a", "iam_instance_profile_arn": "arn:aws:iam::1:instance-profile/dup"}),
		fact("aws_ec2_instance", "acct", "i-missing", map[string]any{"arn": "arn:aws:ec2:::instance/m", "iam_instance_profile_arn": "arn:aws:iam::1:instance-profile/none"}),
		profile("acct", "p-1"),
		fact("aws_iam_instance_profile", "acct", "p-dup-1", map[string]any{"arn": "arn:aws:iam::1:instance-profile/dup"}),
		fact("aws_iam_instance_profile", "acct", "p-dup-2", map[string]any{"arn": "arn:aws:iam::1:instance-profile/dup"}),
	}
	want := mustEvaluate(t, p, facts)
	if want.Stats.ByState[model.CandidateStateAdmitted] != 1 || want.Stats.ByState[model.CandidateStateAmbiguous] != 1 || want.Stats.ByState[model.CandidateStateMissingEvidence] != 1 {
		t.Fatalf("scenario states = %+v, want one each of admitted, ambiguous, missing_evidence", want.Stats.ByState)
	}
	rng := rand.New(rand.NewSource(13743))
	for i := range 50 {
		shuffled := slices.Clone(facts)
		rng.Shuffle(len(shuffled), func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		if got := mustEvaluate(t, p, shuffled); !reflect.DeepEqual(got, want) {
			t.Fatalf("permutation %d changed the result:\n got %+v\nwant %+v", i, got, want)
		}
	}
	original := slices.Clone(facts)
	mustEvaluate(t, p, facts)
	if !reflect.DeepEqual(facts, original) {
		t.Fatal("Evaluate mutated the caller's fact slice")
	}
}
