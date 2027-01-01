// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schema

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
	"github.com/eshu-hq/eshu-sdk/reducer/conformance"
	"github.com/eshu-hq/eshu-sdk/reducer/stream"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

func fixtureManifest() conformance.Manifest {
	return conformance.Manifest{
		APIVersion: "eshu.dev/v1alpha1", Kind: "ComponentPackage",
		Metadata: conformance.Metadata{ID: "example.reducer", Name: "Example", Publisher: "example", Version: "0.1.0"},
		Spec: conformance.Spec{
			CompatibleCore: ">=0.1.0 <1.0.0", ComponentType: "reducer",
			Runtime: conformance.RuntimeContract{SDKProtocol: "reducer-sdk/v1alpha1", Adapter: "oci"},
			Artifacts: []conformance.Artifact{{
				Platform: "linux/amd64",
				Image:    "registry.example.com/acme/reducer@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			}},
			InputFacts: []conformance.InputFact{{Kind: "example.service", SchemaVersions: []string{"1.0.0"}}},
			Graph: conformance.GraphSurface{
				Labels: []string{"Service", "Workload"}, EdgeTypes: []string{"DEPLOYS_TO"},
				FindingKinds: []string{"orphaned_workload"},
			},
			Quotas:    conformance.ManifestQuotas{MaxFactsPerGeneration: 1000, MaxIntentsPerClaim: 1000, MaxBytesPerIntent: 8192},
			Telemetry: conformance.Telemetry{MetricsPrefix: "example_reducer"},
		},
	}
}

func fixtureClaim() reducer.Claim {
	return reducer.Claim{
		ComponentID: "example.reducer", InstanceID: "i-1", Domain: "workload_materialization",
		Scope:        reducer.Scope{ID: "scope-1", Kind: "repository"},
		GenerationID: "gen-1", WorkItemID: "w-1", FencingToken: "f-1", Attempt: 1,
		Deadline: time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func fixtureRequest() reducer.Request {
	return reducer.Request{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1, GrantID: "grant-1", Claim: fixtureClaim(),
		Facts: []reducer.Fact{{
			Kind: "example.service", SchemaVersion: "1.0.0", StableKey: "svc-a",
			ObservedAt: time.Date(2029, 12, 31, 0, 0, 0, 0, time.UTC), Payload: map[string]any{"name": "svc-a"},
		}},
		Quotas:   reducer.Quotas{MaxFactsPerGeneration: 100, MaxIntentsPerClaim: 100, MaxBytesPerIntent: 8192},
		Contract: fixtureManifest().Contract(),
	}
}

func fixtureAssertion(key string) reducer.Assertion {
	return reducer.Assertion{
		Op: reducer.OpUpsert, IdempotencyKey: key, RetractionKey: "r/" + key,
		TruthLayer: truth.LayerObservedResource, Confidence: 0.5,
		Provenance: truth.Provenance{Basis: truth.ProvenanceBasisSourceContent, Rationale: "read from deploy manifest"},
		Evidence: []truth.Evidence{{
			Kind: "name_match", Confidence: 0.5,
			Citation:   truth.Citation{RepoID: "repo", RelativePath: "a.yaml", StartLine: 1, EndLine: 2},
			Provenance: truth.Provenance{Basis: truth.ProvenanceBasisDerived},
		}},
		Citations: []truth.Citation{{EntityID: "e-1"}},
	}
}

func fixtureNode() reducer.NodeIntent {
	return reducer.NodeIntent{
		Assertion: fixtureAssertion("n1"), Label: "Service",
		Identity: map[string]string{"name": "svc-a"}, Properties: map[string]any{"tier": "gold"},
	}
}

func fixtureEdge() reducer.EdgeIntent {
	return reducer.EdgeIntent{
		Assertion: fixtureAssertion("e1"), RelType: "DEPLOYS_TO",
		From: reducer.NodeRef{Label: "Service", Identity: map[string]string{"name": "svc-a"}},
		To:   reducer.NodeRef{Label: "Workload", Identity: map[string]string{"name": "wl-a"}},
	}
}

func fixtureFinding() reducer.FindingIntent {
	return reducer.FindingIntent{
		Assertion: fixtureAssertion("f1"), Kind: "orphaned_workload",
		Subject:  reducer.NodeRef{Label: "Workload", Identity: map[string]string{"name": "wl-a"}},
		Severity: reducer.SeverityHigh, Summary: "no owning service",
	}
}

func fixtureTerminal() stream.Terminal {
	claim := fixtureClaim()
	return stream.Terminal{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateComplete, Claim: claim,
		Generation: reducer.Generation{ID: claim.GenerationID}, IntentCount: 3, StatusCount: 1,
		Metadata: map[string]any{"rows": 3},
		Telemetry: &reducer.Telemetry{
			Counters: []reducer.CounterDelta{{Name: "reducer.intents", Unit: "{intent}", Labels: map[string]string{"domain": "w"}, Value: 3}},
			Histograms: []reducer.HistogramDelta{{
				Name: "reducer.duration", Unit: "s", Bounds: []float64{1},
				BucketCounts: []uint64{2, 1}, Count: 3, Sum: 1.5,
			}},
		},
	}
}

func fixtureFrames() map[string]stream.Frame {
	n, e, f := fixtureNode(), fixtureEdge(), fixtureFinding()
	s := reducer.Status{Class: reducer.StatusWarning, WarningCount: 1, Partial: true, IntentCount: 2, LatencyMS: 5}
	term := fixtureTerminal()
	return map[string]stream.Frame{
		"node":     {Type: stream.FrameNodeIntent, Sequence: 1, NodeIntent: &n},
		"edge":     {Type: stream.FrameEdgeIntent, Sequence: 2, EdgeIntent: &e},
		"finding":  {Type: stream.FrameFindingIntent, Sequence: 3, FindingIntent: &f},
		"status":   {Type: stream.FrameStatus, Sequence: 4, Status: &s},
		"terminal": {Type: stream.FrameTerminal, Sequence: 5, Terminal: &term},
	}
}

// asMap marshals v and decodes it as a generic JSON object a test can edit.
func asMap(t testing.TB, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return mustDecode(t, raw).(map[string]any)
}

func toJSON(t testing.TB, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
