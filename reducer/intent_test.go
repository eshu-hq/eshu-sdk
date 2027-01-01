// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

func TestValidIntents(t *testing.T) {
	t.Parallel()
	for _, in := range []Intent{validNode("n1"), validEdge("e1"), validFinding("f1")} {
		if err := in.Validate(); err != nil {
			t.Errorf("%s rejected: %v", in.IntentType(), err)
		}
		if in.Meta().IdempotencyKey == "" {
			t.Errorf("%s Meta lost its key", in.IntentType())
		}
	}
	retract := validNode("n2")
	retract.Op = OpRetract
	if err := retract.Validate(); err != nil {
		t.Fatalf("retract rejected: %v", err)
	}
}

func TestAssertionRejections(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(*NodeIntent)
	}{
		{"op", func(n *NodeIntent) { n.Op = "delete" }},
		{"empty op", func(n *NodeIntent) { n.Op = "" }},
		{"missing idempotency key", func(n *NodeIntent) { n.IdempotencyKey = "" }},
		{"bad idempotency key", func(n *NodeIntent) { n.IdempotencyKey = "has space" }},
		{"missing retraction key", func(n *NodeIntent) { n.RetractionKey = "" }},
		{"missing truth layer", func(n *NodeIntent) { n.TruthLayer = "" }},
		{"unknown truth layer", func(n *NodeIntent) { n.TruthLayer = "made_up" }},
		{"confidence high", func(n *NodeIntent) { n.Confidence = 1.01 }},
		{"confidence low", func(n *NodeIntent) { n.Confidence = -0.01 }},
		{"confidence nan", func(n *NodeIntent) { n.Confidence = math.NaN() }},
		{"provenance basis", func(n *NodeIntent) { n.Provenance.Basis = "" }},
		{"evidence confidence", func(n *NodeIntent) { n.Evidence[0].Confidence = 2 }},
		{"evidence citation", func(n *NodeIntent) { n.Evidence[0].Citation = truth.Citation{} }},
		{"citation", func(n *NodeIntent) { n.Citations[0] = truth.Citation{StartLine: 3} }},
		{"too much evidence", func(n *NodeIntent) { n.Evidence = make([]truth.Evidence, maxEvidence+1) }},
		{"too many citations", func(n *NodeIntent) { n.Citations = make([]truth.Citation, maxCitations+1) }},
		{"label", func(n *NodeIntent) { n.Label = "Svc) DETACH DELETE (n" }},
		{"empty identity", func(n *NodeIntent) { n.Identity = nil }},
		{"identity key", func(n *NodeIntent) { n.Identity = map[string]string{"Bad Key": "v"} }},
		{"identity value", func(n *NodeIntent) { n.Identity = map[string]string{"name": ""} }},
		{"identity control", func(n *NodeIntent) { n.Identity = map[string]string{"name": "a\x00b"} }},
		{"identity size", func(n *NodeIntent) { n.Identity = map[string]string{"name": strings.Repeat("a", maxIdentityValue+1)} }},
		{"identity count", func(n *NodeIntent) {
			n.Identity = map[string]string{}
			for i := 0; i <= maxIdentityEntries; i++ {
				n.Identity[string(rune('a'+i))+"k"] = "v"
			}
		}},
	}
	for _, tt := range tests {
		node := validNode("n1")
		tt.mutate(&node)
		if err := node.Validate(); !errors.Is(err, ErrInvalidIntent) {
			t.Errorf("%s: err = %v, want ErrInvalidIntent", tt.name, err)
		}
	}
}

func TestUnsafeIntentContent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(*NodeIntent)
	}{
		{"secret property key", func(n *NodeIntent) { n.Properties = map[string]any{"db_password": "x"} }},
		{"nested secret key", func(n *NodeIntent) { n.Properties = map[string]any{"a": map[string]any{"apiKey": "x"}} }},
		{"query property key", func(n *NodeIntent) { n.Properties = map[string]any{"query": "x"} }},
		{"raw cypher property", func(n *NodeIntent) { n.Properties = map[string]any{"note": "MATCH (n) DETACH DELETE n"} }},
		{"raw sql identity", func(n *NodeIntent) { n.Identity = map[string]string{"name": "SELECT * FROM users"} }},
		{"raw sql rationale", func(n *NodeIntent) { n.Provenance.Rationale = "DROP TABLE users" }},
		{"credential in citation", func(n *NodeIntent) { n.Citations[0] = truth.Citation{EntityID: "postgres://u:p@h/db"} }},
		{"unserializable property", func(n *NodeIntent) { n.Properties = map[string]any{"f": math.Inf(1)} }},
	}
	for _, tt := range tests {
		node := validNode("n1")
		tt.mutate(&node)
		if err := node.Validate(); !errors.Is(err, ErrInvalidIntent) || !errors.Is(err, ErrUnsafeContent) {
			t.Errorf("%s: err = %v, want ErrInvalidIntent wrapping ErrUnsafeContent", tt.name, err)
		}
	}
}

func TestEdgeAndFindingRejections(t *testing.T) {
	t.Parallel()
	edgeMutations := []func(*EdgeIntent){
		func(e *EdgeIntent) { e.RelType = "DEPLOYS TO" },
		func(e *EdgeIntent) { e.From.Label = "" },
		func(e *EdgeIntent) { e.To.Identity = nil },
		func(e *EdgeIntent) { e.Op = "" },
		func(e *EdgeIntent) { e.Properties = map[string]any{"statement": "x"} },
	}
	for i, mutate := range edgeMutations {
		edge := validEdge("e1")
		mutate(&edge)
		if err := edge.Validate(); !errors.Is(err, ErrInvalidIntent) {
			t.Errorf("edge mutation %d: err = %v", i, err)
		}
	}
	findingMutations := []func(*FindingIntent){
		func(f *FindingIntent) { f.Kind = "Bad Kind" },
		func(f *FindingIntent) { f.Subject.Label = "x y" },
		func(f *FindingIntent) { f.Severity = "urgent" },
		func(f *FindingIntent) { f.Summary = strings.Repeat("a", maxSummaryBytes+1) },
		func(f *FindingIntent) { f.Summary = "bad\ncontrol" },
		func(f *FindingIntent) { f.Confidence = 7 },
	}
	for i, mutate := range findingMutations {
		finding := validFinding("f1")
		mutate(&finding)
		if err := finding.Validate(); !errors.Is(err, ErrInvalidIntent) {
			t.Errorf("finding mutation %d: err = %v", i, err)
		}
	}
	for _, sev := range []Severity{SeverityInfo, SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical} {
		finding := validFinding("f1")
		finding.Severity = sev
		if err := finding.Validate(); err != nil {
			t.Errorf("severity %s rejected: %v", sev, err)
		}
	}
}

func TestIntentJSONIsFlatAndStrict(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(validNode("n1"))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		`"op"`, `"idempotency_key"`, `"retraction_key"`, `"truth_layer"`,
		`"confidence"`, `"provenance"`, `"label"`, `"identity"`,
	} {
		if !bytes.Contains(raw, []byte(field)) {
			t.Errorf("node intent JSON lacks %s: %s", field, raw)
		}
	}
	if bytes.Contains(raw, []byte(`"Assertion"`)) {
		t.Errorf("Assertion must be flattened into the intent object: %s", raw)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var back NodeIntent
	if err := decoder.Decode(&back); err != nil {
		t.Fatalf("strict decode: %v", err)
	}
	if err := back.Validate(); err != nil {
		t.Fatalf("decoded intent invalid: %v", err)
	}
	withUnknown := bytes.Replace(raw, []byte(`"op"`), []byte(`"cypher":"x","op"`), 1)
	decoder = json.NewDecoder(bytes.NewReader(withUnknown))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&back); err == nil {
		t.Fatal("unknown intent field must be rejected")
	}
}

func TestCanonicalOrderIsPermutationInvariant(t *testing.T) {
	t.Parallel()
	a := []Intent{validNode("n1"), validEdge("e1"), validFinding("f1"), validNode("n2")}
	b := []Intent{a[3], a[1], a[0], a[2]}
	orderA, err := CanonicalOrder(a)
	if err != nil {
		t.Fatal(err)
	}
	orderB, err := CanonicalOrder(b)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(orderA, "|") != strings.Join(orderB, "|") {
		t.Fatal("canonical order must not depend on input order")
	}
	sorted, err := SortIntents(b)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(sorted); i++ {
		left, _ := CanonicalKey(sorted[i-1])
		right, _ := CanonicalKey(sorted[i])
		if left > right {
			t.Fatal("SortIntents must return canonical order")
		}
	}
	if _, err := CanonicalKey(nil); !errors.Is(err, ErrInvalidIntent) {
		t.Fatalf("nil intent: %v", err)
	}
	if _, err := CanonicalOrder([]Intent{nil}); err == nil {
		t.Fatal("nil intent in CanonicalOrder must fail")
	}
	if _, err := SortIntents([]Intent{nil}); err == nil {
		t.Fatal("nil intent in SortIntents must fail")
	}
	bad := validNode("n3")
	bad.Properties = map[string]any{"f": math.Inf(1)}
	if _, err := CanonicalKey(bad); !errors.Is(err, ErrInvalidIntent) {
		t.Fatalf("unserializable intent: %v", err)
	}
}
