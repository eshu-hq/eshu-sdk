// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

func testContract() reducer.Contract {
	return reducer.Contract{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1,
		Facts:           []reducer.FactDeclaration{{Kind: "example.service", SchemaVersions: []string{"1.0.0"}}},
		Labels:          []string{"Service", "Workload"},
		EdgeTypes:       []string{"DEPLOYS_TO"},
		FindingKinds:    []string{"orphaned_workload"},
	}
}

func testQuotas() reducer.Quotas {
	return reducer.Quotas{MaxFactsPerGeneration: 100, MaxIntentsPerClaim: 100, MaxBytesPerIntent: 8192}
}

func testClaim() reducer.Claim {
	return reducer.Claim{
		ComponentID: "example.reducer", InstanceID: "i-1", Domain: "workload_materialization",
		Scope:        reducer.Scope{ID: "scope-1", Kind: "repository"},
		GenerationID: "gen-1", WorkItemID: "w-1", FencingToken: "f-1", Attempt: 1,
		Deadline: time.Now().Add(time.Hour).UTC().Truncate(time.Second),
	}
}

func testRequest() reducer.Request {
	return reducer.Request{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1,
		GrantID:         "grant-1",
		Claim:           testClaim(),
		Facts: []reducer.Fact{{
			Kind: "example.service", SchemaVersion: "1.0.0", StableKey: "svc-a",
			ObservedAt: time.Date(2029, 12, 31, 0, 0, 0, 0, time.UTC), Payload: map[string]any{"name": "svc-a"},
		}},
		Quotas:   testQuotas(),
		Contract: testContract(),
	}
}

func testAssertion(key string) reducer.Assertion {
	return reducer.Assertion{
		Op: reducer.OpUpsert, IdempotencyKey: key, RetractionKey: "r/" + key,
		TruthLayer: truth.LayerCanonicalAsset, Confidence: 0.75,
		Provenance: truth.Provenance{Basis: truth.ProvenanceBasisDerived},
	}
}

func testNode(key string) reducer.NodeIntent {
	return reducer.NodeIntent{Assertion: testAssertion(key), Label: "Service", Identity: map[string]string{"name": key}}
}

func testEdge(key string) reducer.EdgeIntent {
	return reducer.EdgeIntent{
		Assertion: testAssertion(key), RelType: "DEPLOYS_TO",
		From: reducer.NodeRef{Label: "Service", Identity: map[string]string{"name": key}},
		To:   reducer.NodeRef{Label: "Workload", Identity: map[string]string{"name": key}},
	}
}

func testFinding(key string) reducer.FindingIntent {
	return reducer.FindingIntent{
		Assertion: testAssertion(key), Kind: "orphaned_workload",
		Subject:  reducer.NodeRef{Label: "Workload", Identity: map[string]string{"name": key}},
		Severity: reducer.SeverityLow,
	}
}

func testTerminal(state reducer.State) Terminal {
	claim := testClaim()
	return Terminal{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: state,
		Claim: claim, Generation: reducer.Generation{ID: claim.GenerationID},
	}
}

func newTestEmitter(t *testing.T, buf *bytes.Buffer) *Emitter {
	t.Helper()
	contract := testContract()
	e, err := NewEmitter(buf, EmitterOptions{MaxFrameBytes: DefaultMaxFrameBytes, Quotas: testQuotas(), Contract: &contract})
	if err != nil {
		t.Fatalf("NewEmitter: %v", err)
	}
	return e
}

// encodeFrames renders frames as an NDJSON stream for Read tests.
func encodeFrames(t *testing.T, frames ...Frame) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	for _, f := range frames {
		if err := json.NewEncoder(&buf).Encode(f); err != nil {
			t.Fatal(err)
		}
	}
	return &buf
}

func nodeFrame(seq int, n reducer.NodeIntent) Frame {
	return Frame{Type: FrameNodeIntent, Sequence: seq, NodeIntent: &n}
}

func statusFrame(seq int, s reducer.Status) Frame {
	return Frame{Type: FrameStatus, Sequence: seq, Status: &s}
}

func terminalFrame(seq int, term Terminal) Frame {
	return Frame{Type: FrameTerminal, Sequence: seq, Terminal: &term}
}
