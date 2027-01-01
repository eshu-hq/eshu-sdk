// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func tiePack(t *testing.T, policy rulepack.TiePolicy, secondRuleConfidence float64) rulepack.Pack {
	t.Helper()
	p := loadFixture(t, "iam_instance_profile_role")
	p.TiePolicy = policy
	group := &rulepack.Expr{Ref: "left.id"}
	for i := range p.Rules {
		if p.Rules[i].Kind == rulepack.RuleKindAdmit {
			p.Rules[i].GroupBy = group
			second := p.Rules[i]
			second.Name = "admit-profile-role-fallback"
			second.Confidence = ptr(secondRuleConfidence)
			second.MinConfidence = ptr(0.5)
			p.Rules = append(p.Rules, second)
			break
		}
	}
	return p
}

func twoRoleFacts() []evaluator.Fact {
	roles := []any{map[string]any{"arn": "arn:aws:iam::1:role/a"}, map[string]any{"arn": "arn:aws:iam::1:role/b"}}
	return []evaluator.Fact{
		fact("aws_iam_instance_profile", "g", "prof-1", map[string]any{"arn": profileARN, "roles": roles}),
		fact("aws_iam_role", "g", "role-a", map[string]any{"arn": "arn:aws:iam::1:role/a"}),
		fact("aws_iam_role", "g", "role-b", map[string]any{"arn": "arn:aws:iam::1:role/b"}),
	}
}

func TestEvaluateTiePolicies(t *testing.T) {
	t.Parallel()

	count := func(res evaluator.Result, s model.CandidateState) int { return res.Stats.ByState[s] }
	t.Run("one-to-many without group_by is not a competition", func(t *testing.T) {
		t.Parallel()
		res := mustEvaluate(t, loadFixture(t, "iam_instance_profile_role"), twoRoleFacts())
		if count(res, model.CandidateStateAdmitted) != 2 || len(intentsOfKind(res, evaluator.IntentEdge)) != 2 {
			t.Fatalf("stats = %+v, want both role edges admitted", res.Stats.ByState)
		}
	})
	t.Run("equal confidence abstains instead of picking by id", func(t *testing.T) {
		t.Parallel()
		res := mustEvaluate(t, tiePack(t, rulepack.TieAbstainAmbiguous, 0.9), twoRoleFacts())
		if count(res, model.CandidateStateAmbiguous) != 2 || count(res, model.CandidateStateSuperseded) != 2 || count(res, model.CandidateStateAdmitted) != 0 {
			t.Fatalf("ByState = %+v, want 2 ambiguous + 2 superseded + 0 admitted", res.Stats.ByState)
		}
		if n := len(intentsOfKind(res, evaluator.IntentEdge)); n != 0 {
			t.Fatalf("edges = %d, want none: an ambiguous group publishes nothing", n)
		}
		for _, d := range res.Decisions {
			if d.State == model.CandidateStateAmbiguous && (d.Reason != evaluator.ReasonTiedConfidence || len(d.CompetingWith) != 1) {
				t.Errorf("ambiguous decision = %+v, want tied_confidence naming the other tied candidate", d)
			}
		}
	})
	t.Run("a strictly higher confidence wins and the rest are superseded", func(t *testing.T) {
		t.Parallel()
		facts := twoRoleFacts()
		facts[0].Attributes["roles"] = []any{map[string]any{"arn": "arn:aws:iam::1:role/a"}}
		res := mustEvaluate(t, tiePack(t, rulepack.TieAbstainAmbiguous, 0.9), facts)
		if count(res, model.CandidateStateAdmitted) != 1 || count(res, model.CandidateStateSuperseded) != 1 {
			t.Fatalf("ByState = %+v, want 1 admitted + 1 superseded", res.Stats.ByState)
		}
		for _, d := range res.Decisions {
			if d.State == model.CandidateStateAdmitted && d.Rule != "admit-profile-role" {
				t.Errorf("winner rule = %q, want the 0.95 rule", d.Rule)
			}
		}
	})
	t.Run("abstain_on_conflict marks every competitor conflict", func(t *testing.T) {
		t.Parallel()
		facts := twoRoleFacts()
		facts[0].Attributes["roles"] = []any{map[string]any{"arn": "arn:aws:iam::1:role/a"}}
		res := mustEvaluate(t, tiePack(t, rulepack.TieAbstainOnConflict, 0.9), facts)
		if count(res, model.CandidateStateConflict) != 2 || count(res, model.CandidateStateAdmitted) != 0 {
			t.Fatalf("ByState = %+v, want 2 conflict + 0 admitted", res.Stats.ByState)
		}
	})
}

func TestEvaluateForEachBounds(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "iam_instance_profile_role")
	roles := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = map[string]any{"arn": fmt.Sprintf("arn:aws:iam::1:role/r%d", i)}
		}
		return out
	}
	build := func(n int) []evaluator.Fact {
		facts := []evaluator.Fact{fact("aws_iam_instance_profile", "g", "prof-1", map[string]any{"arn": profileARN, "roles": roles(n)})}
		for i := range n {
			facts = append(facts, fact("aws_iam_role", "g", fmt.Sprintf("role-%d", i), map[string]any{"arn": fmt.Sprintf("arn:aws:iam::1:role/r%d", i)}))
		}
		return facts
	}
	if res := mustEvaluate(t, p, build(4)); res.Stats.ByState[model.CandidateStateAdmitted] != 4 {
		t.Fatalf("at the bound: ByState = %+v, want 4 admitted", res.Stats.ByState)
	}
	over := mustEvaluate(t, p, build(5))
	if over.Stats.ByState[model.CandidateStateAdmitted] != 0 || over.Stats.ByReason[evaluator.ReasonForEachOverflow] != 1 {
		t.Fatalf("over the bound: ByState=%+v ByReason=%+v, want no admission and one for_each_overflow", over.Stats.ByState, over.Stats.ByReason)
	}
	if n := len(intentsOfKind(over, evaluator.IntentEdge)); n != 0 {
		t.Fatalf("over the bound emitted %d edges; overflow must abstain, never truncate", n)
	}
	if d := decisionByLeft(t, over, "prof-1"); d.State != model.CandidateStateConflict || d.Reason != evaluator.ReasonForEachOverflow {
		t.Fatalf("over the bound decision = %s/%s, want conflict/for_each_overflow", d.State, d.Reason)
	}
	notList := []evaluator.Fact{fact("aws_iam_instance_profile", "g", "prof-1", map[string]any{"arn": profileARN, "roles": "oops"})}
	if d := decisionByLeft(t, mustEvaluate(t, p, notList), "prof-1"); d.State != model.CandidateStateMissingEvidence {
		t.Fatalf("non-list for_each target state = %q, want missing_evidence", d.State)
	}
}

func TestEvaluateDuplicateElementKeysKeepDistinctDecisions(t *testing.T) {
	t.Parallel()

	roles := []any{map[string]any{"arn": "arn:aws:iam::1:role/a"}, map[string]any{"arn": "arn:aws:iam::1:role/a"}}
	res := mustEvaluate(t, loadFixture(t, "iam_instance_profile_role"), []evaluator.Fact{
		fact("aws_iam_instance_profile", "g", "prof-1", map[string]any{"arn": profileARN, "roles": roles}),
		fact("aws_iam_role", "g", "role-a", map[string]any{"arn": "arn:aws:iam::1:role/a"}),
	})
	if len(res.Decisions) != 2 || res.Decisions[0].ID == res.Decisions[1].ID {
		t.Fatalf("decisions = %+v, want two distinct decision IDs", res.Decisions)
	}
	if n := len(intentsOfKind(res, evaluator.IntentEdge)); n != 1 {
		t.Fatalf("edges = %d, want 1 deduplicated edge", n)
	}
}

func TestEvaluateRendersNodeAndNodePropertiesIntents(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	p.Outputs = append(p.Outputs,
		rulepack.Output{
			Name: "profile-node", Kind: rulepack.OutputNode, Label: "CloudResource",
			ID:         &rulepack.Expr{Ref: "right.attributes.arn"},
			Properties: map[string]rulepack.Expr{"name": {Ref: "right.attributes.arn", Normalize: []rulepack.Normalizer{{Op: rulepack.NormARNTail}}}},
			TruthLevel: rulepack.TruthLevelDerived,
		},
		rulepack.Output{
			Name: "instance-properties", Kind: rulepack.OutputNodeProperties,
			ID:         &rulepack.Expr{Ref: "left.attributes.arn"},
			Properties: map[string]rulepack.Expr{"instance_profile": {Ref: "key"}},
		},
	)
	for i := range p.Rules {
		if p.Rules[i].Kind == rulepack.RuleKindDerive {
			p.Rules[i].Emit = append(p.Rules[i].Emit, "profile-node", "instance-properties")
		}
	}
	digest, err := p.Digest()
	if err != nil {
		t.Fatal(err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{instance("acct", "inst-1", nil), profile("acct", "prof-1")})

	nodes := intentsOfKind(res, evaluator.IntentNode)
	if len(nodes) != 1 || nodes[0].ID != profileARN || nodes[0].Label != "CloudResource" || nodes[0].Properties["name"] != "web" {
		t.Fatalf("node intents = %+v, want CloudResource %s with name web", nodes, profileARN)
	}
	props := intentsOfKind(res, evaluator.IntentNodeProperties)
	if len(props) != 1 || props[0].ID != instanceARN || props[0].Properties["instance_profile"] != profileARN {
		t.Fatalf("node_properties intents = %+v, want %s carrying instance_profile", props, instanceARN)
	}
	for _, in := range append(nodes, props...) {
		if in.PackName != "ec2_uses_profile" || in.PackVersion != "1.0.0" || in.PackDigest != digest ||
			in.TruthLevel != rulepack.TruthLevelDerived || in.RetractionKey == "" || in.State != model.CandidateStateAdmitted ||
			len(in.MatchedRules) != 6 || in.DecisionID == "" {
			t.Errorf("%s intent is missing part of the pack stamp: %+v", in.Kind, in)
		}
	}
}

func TestRetractionKeySurvivesALostJoin(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "s3_external_principal_grant")
	policy := fact("aws_s3_bucket_policy", "acct", "pol-1", map[string]any{
		"bucket_arn": "arn:aws:s3:::data", "account_id": "1",
		"statements": []any{map[string]any{"effect": "Allow", "principal_account_id": "2"}},
	})
	bucket := fact("aws_s3_bucket", "acct", "b-1", map[string]any{"arn": "arn:aws:s3:::data"})
	admitted := mustEvaluate(t, p, []evaluator.Fact{policy, bucket})
	lost := mustEvaluate(t, p, []evaluator.Fact{policy})

	findings := intentsOfKind(admitted, evaluator.IntentFinding)
	if len(findings) != 1 || findings[0].RetractionKey == "" {
		t.Fatalf("admitted findings = %+v, want one with a retraction key", findings)
	}
	d := decisionByLeft(t, lost, "pol-1")
	if d.State != model.CandidateStateMissingEvidence {
		t.Fatalf("lost-join state = %q, want missing_evidence", d.State)
	}
	if d.RetractionKey != findings[0].RetractionKey {
		t.Fatalf("lost-join retraction key = %q, want the admitted run's %q", d.RetractionKey, findings[0].RetractionKey)
	}
}

func TestEvaluateAdmitOnlyPackWithUnresolvedRetractionKeyDowngrades(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	p.Rules = slices.DeleteFunc(p.Rules, func(r rulepack.Rule) bool {
		return r.Kind == rulepack.RuleKindDerive || r.Kind == rulepack.RuleKindExplain
	})
	p.Outputs = nil
	p.Retraction.Key = &rulepack.Expr{Ref: "left.attributes.retraction_seed"}
	facts := []evaluator.Fact{instance("acct", "inst-1", nil), profile("acct", "prof-1")}

	res := mustEvaluate(t, p, facts)
	d := decisionByLeft(t, res, "inst-1")
	if d.State != model.CandidateStateMissingEvidence || d.Reason != evaluator.ReasonOutputUnresolved {
		t.Fatalf("decision = %s/%s, want missing_evidence/output_unresolved", d.State, d.Reason)
	}
	for _, in := range res.Intents {
		if in.State == model.CandidateStateAdmitted {
			t.Fatalf("intent %+v is admitted although its retraction key is unresolved", in)
		}
	}

	p.Retraction.Key = &rulepack.Expr{Ref: "left.id"}
	res = mustEvaluate(t, p, facts)
	if d := decisionByLeft(t, res, "inst-1"); d.State != model.CandidateStateAdmitted || d.RetractionKey != "inst-1" {
		t.Fatalf("resolvable key: decision = %s key=%q, want admitted with key inst-1", d.State, d.RetractionKey)
	}
}

func TestEvaluateUngroupedCandidateNeverJoinsAGroupByTie(t *testing.T) {
	t.Parallel()

	p := loadFixture(t, "ec2_uses_profile")
	var ungrouped rulepack.Rule
	for i := range p.Rules {
		if p.Rules[i].Kind == rulepack.RuleKindAdmit {
			ungrouped = p.Rules[i]
			grouped := ungrouped
			grouped.Name = "admit-ec2-uses-profile-grouped"
			grouped.GroupBy = &rulepack.Expr{Ref: "left.attributes.group"}
			p.Rules = append(p.Rules, grouped)
			break
		}
	}
	profileFact := profile("acct", "prof-1")

	baseline := mustEvaluate(t, p, []evaluator.Fact{instance("acct", "inst-1", nil), profileFact})
	var victimID string
	for _, d := range baseline.Decisions {
		if d.Rule == ungrouped.Name {
			victimID = d.ID
		}
	}
	if victimID == "" {
		t.Fatalf("no decision for rule %q in %+v", ungrouped.Name, baseline.Decisions)
	}

	attack := mustEvaluate(t, p, []evaluator.Fact{instance("acct", "inst-1", map[string]any{"group": victimID}), profileFact})
	for _, d := range attack.Decisions {
		if d.State != model.CandidateStateAdmitted {
			t.Fatalf("decision %s (%s) = %s/%s, want admitted", d.ID, d.Rule, d.State, d.Reason)
		}
		if d.Rule == ungrouped.Name && d.GroupKey != "" {
			t.Errorf("ungrouped decision GroupKey = %q, want empty", d.GroupKey)
		}
	}

	same := mustEvaluate(t, tiePack(t, rulepack.TieAbstainAmbiguous, 0.95), twoRoleFacts())
	if same.Stats.ByState[model.CandidateStateAdmitted] != 0 {
		t.Fatalf("shared group_by no longer competes: ByState = %+v", same.Stats.ByState)
	}
}
