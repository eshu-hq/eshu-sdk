// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCorpusRejectsUnknownFieldsAndTrailingDocument(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	unknownPath := filepath.Join(dir, "unknown.yaml")
	if err := os.WriteFile(unknownPath, []byte("schema_version: 1\npositive:\n  - id: p1\n    pack: p.yaml\n    expect_truth_levle: derived\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCorpus(unknownPath); err == nil {
		t.Fatal("ReadCorpus accepted unknown field expect_truth_levle")
	}

	multiDocPath := filepath.Join(dir, "multi.yaml")
	if err := os.WriteFile(multiDocPath, []byte("schema_version: 1\n---\nschema_version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCorpus(multiDocPath); err == nil || !strings.Contains(err.Error(), "second document") {
		t.Fatalf("ReadCorpus multi-doc error = %v, want second document error", err)
	}

	validPath := filepath.Join(dir, "valid.yaml")
	if err := os.WriteFile(validPath, []byte("schema_version: 1\npositive:\n  - id: p1\n    pack: p.yaml\n    facts:\n      - id: f1\n        kind: k\n        scope_id: s1\n        source_order_key: '2027-01-01T00:00:00Z#f1'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	corpus, err := ReadCorpus(validPath)
	if err != nil {
		t.Fatalf("ReadCorpus valid error = %v", err)
	}
	facts := factsFromFixture(corpus.Positive[0].Facts)
	if len(facts) != 1 || facts[0].SourceOrderKey != "2027-01-01T00:00:00Z#f1" {
		t.Fatalf("factsFromFixture SourceOrderKey = %+v, want mapped key", facts)
	}
}

func TestNegativeSuppressionEnforcesExpectReason(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	packPath := filepath.Join(dir, "sample.yaml")
	packYAML := `
api_version: correlation-pack/v1
metadata:
  name: neg_reason_test
  version: 0.1.0
  domain: test_domain
inputs:
  - name: item
    fact_kind: test.item
    scope: same_scope
limits:
  max_rules: 8
  max_matches: 4
  max_for_each: 8
  max_intents: 32
  max_expression_depth: 6
  max_input_facts: 32
rules:
  - name: key_item
    kind: extract_key
    input: item
    key: { ref: fact.attributes.uid }
  - name: match_item
    kind: match
    left: key_item
    max_matches: 1
  - name: admit_item
    kind: admit
    match: match_item
    when: { op: is_true, left: { ref: left.attributes.ok } }
    confidence: 0.9
    min_confidence: 0.5
  - name: emit_item
    kind: derive
    from: admit_item
    emit: [item_node]
outputs:
  - name: item_node
    kind: node
    label: TestNode
    id: { ref: left.attributes.uid }
    properties:
      uid: { ref: left.attributes.uid }
retraction:
  key: { ref: left.attributes.uid }
`
	if err := os.WriteFile(packPath, []byte(packYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	writeCorpus := func(name, reason string) string {
		p := filepath.Join(dir, name)
		body := "schema_version: 1\nnegative:\n  - id: neg1\n    pack: sample.yaml\n    expect_state: rejected\n    expect_reason: " + reason + "\n    facts:\n      - id: f1\n        kind: test.item\n        scope_id: s1\n        attributes:\n          uid: n1\n          ok: false\n"
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	wrongCorpus := writeCorpus("wrong.yaml", "totally_wrong_reason")
	rep, err := Run(context.Background(), Options{PackPath: packPath, FixturesPath: wrongCorpus, Shard: Shard{Index: 3, Total: 6}})
	if err == nil {
		t.Fatalf("Run() with wrong expect_reason passed: %+v", rep)
	}
	if len(rep.Checks) != 1 || rep.Checks[0].Name != CellNegativeSuppression || rep.Checks[0].Status != StatusFailed {
		t.Fatalf("expected %s failure, got %+v", CellNegativeSuppression, rep.Checks)
	}

	rightCorpus := writeCorpus("right.yaml", "predicate_false")
	rep, err = Run(context.Background(), Options{PackPath: packPath, FixturesPath: rightCorpus, Shard: Shard{Index: 3, Total: 6}})
	if err != nil {
		t.Fatalf("Run() with matching expect_reason failed: %v (%+v)", err, rep)
	}
}
