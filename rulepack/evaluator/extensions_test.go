// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator_test

import (
	"errors"
	"testing"

	"github.com/eshu-hq/eshu-sdk/factschema/identity"
	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func TestEvaluatorConcatStableIDFieldsAndStripSuffix(t *testing.T) {
	t.Parallel()

	raw := `
api_version: correlation-pack/v1
metadata: {name: fields_test, version: 1.0.0, domain: fields_domain}
limits: {max_rules: 16, max_matches: 4, max_for_each: 16, max_intents: 100, max_expression_depth: 6, max_input_facts: 100}
inputs:
  - {name: src, fact_kind: src_fact}
rules:
  - name: extract-src
    kind: extract_key
    input: src
    when:
      op: all_of
      of:
        - {op: equals, left: {ref: fact.attributes.kind}, right: {literal: keep}}
        - {op: list_empty, over: fact.attributes.blocked}
    key:
      concat:
        - {ref: fact.attributes.account}
        - {literal: "|"}
        - {ref: fact.attributes.arn, normalize: [{op: strip_suffix, arg: ":*"}]}
  - name: match-src
    kind: match
    left: extract-src
    max_matches: 1
  - name: admit-src
    kind: admit
    match: match-src
    when:
      op: all_of
      of:
        - {op: exists, left: {concat: [{ref: left.attributes.account}, {literal: ":"}, {ref: left.attributes.name}]}}
        - {op: exists, left: {stable_id: {namespace: CloudResource, fields: {account_id: {ref: left.attributes.account}, resource_id: {ref: left.attributes.name}}}}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-src
    kind: derive
    from: admit-src
    emit: [node-out]
outputs:
  - name: node-out
    kind: node
    label: ExternalPrincipal
    id:
      stable_id:
        namespace: ExternalPrincipal
        fields:
          principal_kind: {ref: left.attributes.principal_kind}
          principal_value: {ref: left.attributes.principal_value}
    properties:
      key_echo: {ref: key}
    optional_properties:
      opt_val: {ref: left.attributes.optional_note}
retraction:
  key: {ref: left.id}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{
		fact("src_fact", "s1", "f1", map[string]any{
			"kind": "keep", "account": "123", "name": "n1",
			"arn":            "arn:aws:logs:us-east-1:123:log-group:/app:*",
			"principal_kind": "public", "principal_value": "*",
			"optional_note": "present",
		}),
		fact("src_fact", "s1", "f2", map[string]any{
			"kind": "keep", "account": "123", "name": "n2",
			"arn":            "arn:aws:logs:us-east-1:123:log-group:/app:*",
			"principal_kind": "aws_account", "principal_value": "222222222222",
			"blocked": []any{},
		}),
		fact("src_fact", "s1", "f-skip-kind", map[string]any{
			"kind": "drop", "account": "123", "name": "n3", "arn": "x",
			"principal_kind": "public", "principal_value": "*",
		}),
		fact("src_fact", "s1", "f-skip-list", map[string]any{
			"kind": "keep", "account": "123", "name": "n4", "arn": "x",
			"principal_kind": "public", "principal_value": "*",
			"blocked": []any{"yes"},
		}),
		fact("src_fact", "s1", "f-skip-nonlist", map[string]any{
			"kind": "keep", "account": "123", "name": "n5", "arn": "x",
			"principal_kind": "public", "principal_value": "*",
			"blocked": "not-a-list",
		}),
	})
	if len(res.Decisions) != 2 {
		t.Fatalf("decisions = %d, want 2 (filtered out 3)", len(res.Decisions))
	}
	wantUID1 := identity.StableID("ExternalPrincipal", map[string]any{
		"principal_kind":  "public",
		"principal_value": "*",
	})
	nodesByID := map[string]evaluator.Intent{}
	for _, n := range intentsOfKind(res, evaluator.IntentNode) {
		nodesByID[n.ID] = n
	}
	n1, ok := nodesByID[wantUID1]
	if !ok {
		t.Fatalf("missing node %q in %v", wantUID1, nodesByID)
	}
	if n1.Properties["key_echo"] != "123|arn:aws:logs:us-east-1:123:log-group:/app" {
		t.Fatalf("key_echo = %q, want suffix stripped", n1.Properties["key_echo"])
	}
	if n1.Properties["opt_val"] != "present" {
		t.Fatalf("opt_val = %q, want present", n1.Properties["opt_val"])
	}
	wantUID2 := identity.StableID("ExternalPrincipal", map[string]any{
		"principal_kind":  "aws_account",
		"principal_value": "222222222222",
	})
	if _, hasOpt := nodesByID[wantUID2].Properties["opt_val"]; hasOpt {
		t.Fatalf("f2 should omit opt_val, got %v", nodesByID[wantUID2].Properties)
	}
}

func TestEvaluatorSharedNodeAndEdgeDedupVsCollision(t *testing.T) {
	t.Parallel()

	raw := `
api_version: correlation-pack/v1
metadata: {name: dedup_test, version: 1.0.0, domain: dedup_domain}
limits: {max_rules: 16, max_matches: 4, max_for_each: 16, max_intents: 100, max_expression_depth: 6, max_input_facts: 100}
inputs:
  - {name: src, fact_kind: src_fact}
rules:
  - name: extract-src
    kind: extract_key
    input: src
    key: {ref: fact.attributes.target}
  - name: match-src
    kind: match
    left: extract-src
    max_matches: 1
  - name: admit-src
    kind: admit
    match: match-src
    when: {op: exists, left: {ref: left.attributes.target}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-src
    kind: derive
    from: admit-src
    emit: [shared-node, shared-edge]
outputs:
  - name: shared-node
    kind: node
    label: ExternalPrincipal
    id:
      stable_id:
        namespace: ExternalPrincipal
        fields:
          principal_kind: {ref: left.attributes.kind}
          principal_value: {ref: left.attributes.target}
    properties:
      principal_kind: {ref: left.attributes.kind}
    optional_properties:
      note: {ref: left.attributes.note}
  - name: shared-edge
    kind: edge
    label: LOGS_TO
    from: {ref: left.attributes.src_uid}
    to: {ref: left.attributes.dst_uid}
    properties:
      mode: {ref: left.attributes.mode}
retraction:
  key: {ref: left.id}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{
		fact("src_fact", "s1", "f1", map[string]any{"kind": "public", "target": "*", "src_uid": "a", "dst_uid": "b", "mode": "name"}),
		fact("src_fact", "s1", "f2", map[string]any{"kind": "public", "target": "*", "src_uid": "a", "dst_uid": "b", "mode": "name"}),
	})
	nodes := intentsOfKind(res, evaluator.IntentNode)
	edges := intentsOfKind(res, evaluator.IntentEdge)
	if len(nodes) != 1 || len(edges) != 1 {
		t.Fatalf("nodes=%d edges=%d, want 1 and 1", len(nodes), len(edges))
	}
	wantUID := identity.StableID("ExternalPrincipal", map[string]any{"principal_kind": "public", "principal_value": "*"})
	if nodes[0].ID != wantUID {
		t.Fatalf("node ID = %q, want %q", nodes[0].ID, wantUID)
	}
	if _, hasNote := nodes[0].Properties["note"]; hasNote {
		t.Fatalf("absent optional property should be omitted, got %v", nodes[0].Properties)
	}
	_, err = evaluator.Evaluate(p, []evaluator.Fact{
		fact("src_fact", "s1", "f1", map[string]any{"kind": "public", "target": "*", "src_uid": "a", "dst_uid": "b", "mode": "name", "note": "x"}),
		fact("src_fact", "s1", "f2", map[string]any{"kind": "public", "target": "*", "src_uid": "a", "dst_uid": "b", "mode": "name"}),
	})
	if !errors.Is(err, evaluator.ErrIntentCollision) {
		t.Fatalf("err = %v, want ErrIntentCollision", err)
	}
}

func TestEvaluatorMultiRuleIndexChainedJoinsAndRollup(t *testing.T) {
	t.Parallel()

	raw := `
api_version: correlation-pack/v1
metadata: {name: rollup_test, version: 1.0.0, domain: rollup_domain}
limits: {max_rules: 32, max_matches: 4, max_for_each: 4, max_intents: 100, max_expression_depth: 6, max_input_facts: 100}
inputs:
  - {name: instances, fact_kind: inst}
  - {name: vols, fact_kind: vol}
indexes:
  - name: vol_idx
    rules: [idx-vol-id, idx-vol-arn]
    conflict_policy: mark_ambiguous
rules:
  - name: extract-inst
    kind: extract_key
    input: instances
    key: {ref: fact.attributes.uid}
  - name: extract-vol-refs
    kind: extract_key
    input: instances
    when: {op: not, of: [{op: list_empty, over: fact.attributes.vols}]}
    for_each: {path: fact.attributes.vols, as: v, max: 4}
    key: {ref: v}
  - name: idx-vol-id
    kind: extract_key
    input: vols
    key: {ref: fact.attributes.id}
  - name: idx-vol-arn
    kind: extract_key
    input: vols
    key: {ref: fact.attributes.arn}
  - name: match-vols
    kind: match
    left: extract-vol-refs
    max_matches: 4
    joins:
      - as: vol
        key: {ref: key}
        index: vol_idx
        max_matches: 4
        optional: true
  - name: rollup-inst
    kind: rollup
    left: extract-inst
    items: match-vols
    dedup_key: {ref: key}
    default_class: unresolved
    default_reason: fallback
    classes:
      - name: unresolved
        reason: ambiguous_vol
        when: {op: equals, left: {ref: join_status.vol}, right: {literal: index_ambiguous}}
      - name: unresolved
        reason: missing_vol
        when: {op: not_equals, left: {ref: join_status.vol}, right: {literal: matched}}
      - name: ok
        when: {op: is_true, left: {ref: vol.attributes.enc}}
    collect:
      all_vols: {expr: {ref: key}}
      enc_vols: {class: ok, expr: {ref: vol.attributes.id}}
  - name: admit-inst
    kind: admit
    match: rollup-inst
    when: {op: exists, left: {ref: rollup.total}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-inst
    kind: derive
    from: admit-inst
    emit: [inst-props]
outputs:
  - name: inst-props
    kind: node_properties
    label: CloudResource
    id: {ref: left.attributes.uid}
    properties:
      total: {ref: rollup.total}
      ok_count: {ref: rollup.count.ok}
      unresolved_count: {ref: rollup.count.unresolved}
      enc_count: {ref: rollup.value_count.enc_vols}
    optional_properties:
      reason: {ref: rollup.first_reason}
      enc_vols: {ref: rollup.values.enc_vols}
retraction:
  key: {ref: left.id}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{
		fact("inst", "s1", "i-ok", map[string]any{"uid": "u-ok", "vols": []any{"vol-1", "vol-1", "arn:vol-2"}}),
		fact("inst", "s1", "i-empty", map[string]any{"uid": "u-empty"}),
		fact("inst", "s1", "i-ambig", map[string]any{"uid": "u-ambig", "vols": []any{"vol-dup", "vol-missing"}}),
		fact("inst", "s1", "i-stale", map[string]any{"uid": "u-stale", "vols": []any{"vol-stale"}}),
		fact("inst", "s1", "i-partial", map[string]any{"uid": "u-partial", "vols": []any{"vol-partial"}}),
		fact("inst", "s1", "i-overflow", map[string]any{"uid": "u-overflow", "vols": []any{"a", "b", "c", "d", "e"}}),
		fact("vol", "s1", "v1", map[string]any{"id": "vol-1", "arn": "arn:vol-1", "enc": true}),
		fact("vol", "s1", "v2", map[string]any{"id": "vol-2", "arn": "arn:vol-2", "enc": true}),
		fact("vol", "s1", "v-dup-1", map[string]any{"id": "vol-dup", "arn": "arn:dup1", "enc": true}),
		fact("vol", "s1", "v-dup-2", map[string]any{"id": "vol-dup", "arn": "arn:dup2", "enc": true}),
		{ID: "v-stale", Kind: "vol", ScopeID: "s1", Stale: true, Attributes: map[string]any{"id": "vol-stale", "arn": "arn:stale", "enc": true}},
		{ID: "v-partial", Kind: "vol", ScopeID: "s1", TruthLevel: rulepack.TruthLevelPartial, Attributes: map[string]any{"id": "vol-partial", "arn": "arn:partial", "enc": true}},
	})

	propsByID := map[string]evaluator.Intent{}
	for _, in := range intentsOfKind(res, evaluator.IntentNodeProperties) {
		propsByID[in.ID] = in
	}
	if got := propsByID["u-ok"].Properties; got["total"] != "2" || got["ok_count"] != "2" || got["enc_vols"] != "vol-1,vol-2" {
		t.Fatalf("u-ok props = %v", got)
	}
	if got := propsByID["u-empty"].Properties; got["total"] != "0" || got["ok_count"] != "0" {
		t.Fatalf("u-empty props = %v", got)
	}
	if got := propsByID["u-ambig"].Properties; got["unresolved_count"] != "2" || got["reason"] != "ambiguous_vol" {
		t.Fatalf("u-ambig props = %v", got)
	}
	if d := decisionByLeft(t, res, "i-stale"); d.State != model.CandidateStateStale {
		t.Fatalf("i-stale decision = %s/%s, want stale", d.State, d.Reason)
	}
	if in := propsByID["u-partial"]; in.TruthLevel != rulepack.TruthLevelPartial {
		t.Fatalf("u-partial truth = %q, want partial", in.TruthLevel)
	}
	if d := decisionByLeft(t, res, "i-overflow"); d.State != model.CandidateStateConflict || d.Reason != evaluator.ReasonForEachOverflow {
		t.Fatalf("i-overflow decision = %s/%s, want conflict/for_each_overflow", d.State, d.Reason)
	}
}

func TestRollupGroupByKeyMaxIntAndParallelEdgeIdentityKeys(t *testing.T) {
	t.Parallel()

	const raw = `
api_version: correlation-pack/v1
metadata:
  name: ext_group_by_key_parallel_edges
  version: 1.0.0
  domain: ext_group_by_key_parallel_edges
limits:
  max_rules: 16
  max_matches: 4
  max_for_each: 16
  max_intents: 100
  max_expression_depth: 6
  max_input_facts: 100
inputs:
  - name: rules_in
    fact_kind: owner_rule
rules:
  - name: extract-owners
    kind: extract_key
    input: rules_in
    for_each: {path: fact.attributes.owners, as: owner, max: 16}
    key:
      stable_id:
        namespace: rule_owner
        parts:
          - {ref: fact.attributes.repo_id}
          - {ref: fact.attributes.source_path}
          - {ref: fact.attributes.pattern}
          - {ref: owner}
  - name: match-owners
    kind: match
    left: extract-owners
    max_matches: 1
  - name: rollup-owners
    kind: rollup
    left: extract-owners
    items: match-owners
    group_by_key: true
    classes:
      - name: active
        when: {op: exists, left: {ref: left.attributes.order_index}}
    collect:
      max_order:
        class: active
        mode: max_int
        expr: {ref: left.attributes.order_index}
  - name: admit-owner
    kind: admit
    match: rollup-owners
    when: {op: exists, left: {ref: rollup.values.max_order}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-owner
    kind: derive
    from: admit-owner
    emit: [declares-edge]
outputs:
  - name: declares-edge
    kind: edge
    label: DECLARES_CODEOWNER
    from: {ref: left.attributes.repo_id}
    to_keys:
      ref: {ref: owner}
    edge_identity_keys: [pattern, source_path]
    properties:
      pattern: {ref: left.attributes.pattern}
      source_path: {ref: left.attributes.source_path}
      order_index: {ref: rollup.values.max_order}
retraction:
  key: {ref: key}
`
	p, err := rulepack.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	res := mustEvaluate(t, p, []evaluator.Fact{
		fact("owner_rule", "s1", "f-1", map[string]any{
			"repo_id": "repo-1", "source_path": "CODEOWNERS", "pattern": "*.go",
			"owners": []any{"@team-a"}, "order_index": 0,
		}),
		fact("owner_rule", "s1", "f-2", map[string]any{
			"repo_id": "repo-1", "source_path": "CODEOWNERS", "pattern": "*.go",
			"owners": []any{"@team-b"}, "order_index": 1,
		}),
		fact("owner_rule", "s1", "f-3", map[string]any{
			"repo_id": "repo-1", "source_path": "CODEOWNERS", "pattern": "*.go",
			"owners": []any{"@team-a"}, "order_index": 2,
		}),
		// Parallel edge to same @team-a for a different pattern must NOT collide.
		fact("owner_rule", "s1", "f-4", map[string]any{
			"repo_id": "repo-1", "source_path": "CODEOWNERS", "pattern": "*.md",
			"owners": []any{"@team-a"}, "order_index": 3,
		}),
	})

	edges := intentsOfKind(res, evaluator.IntentEdge)
	if len(edges) != 3 {
		t.Fatalf("edges = %d, want 3 (parallel *.go/@team-a max=2, *.go/@team-b=1, *.md/@team-a=3): %+v", len(edges), edges)
	}
	got := map[string]string{}
	for _, e := range edges {
		if e.ToKeys["ref"] == "" {
			t.Fatalf("expected ToKeys[ref] set, got %+v", e)
		}
		got[e.Properties["pattern"]+"|"+e.ToKeys["ref"]] = e.Properties["order_index"]
	}
	want := map[string]string{
		"*.go|@team-a": "2",
		"*.go|@team-b": "1",
		"*.md|@team-a": "3",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("edge %s order_index = %q, want %q", k, got[k], w)
		}
	}
}
