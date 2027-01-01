// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

const testDigest = "registry.example.com/acme/reducer@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func testManifest() Manifest {
	return Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata:   Metadata{ID: "example.reducer", Name: "Example reducer", Publisher: "example", Version: "0.1.0"},
		Spec: Spec{
			CompatibleCore: ">=0.1.0 <1.0.0",
			ComponentType:  "reducer",
			Runtime:        RuntimeContract{SDKProtocol: "reducer-sdk/v1alpha1", Adapter: "oci"},
			Artifacts:      []Artifact{{Platform: "linux/amd64", Image: testDigest}},
			InputFacts:     []InputFact{{Kind: "example.service", SchemaVersions: []string{"1.0.0"}}},
			Graph: GraphSurface{
				Labels:       []string{"Service", "Workload"},
				EdgeTypes:    []string{"DEPLOYS_TO"},
				FindingKinds: []string{"orphaned_workload"},
			},
			Quotas:    ManifestQuotas{MaxFactsPerGeneration: 1000, MaxIntentsPerClaim: 1000, MaxBytesPerIntent: 8192},
			Telemetry: Telemetry{MetricsPrefix: "example_reducer"},
		},
	}
}

func testFact(key string) reducer.Fact {
	return reducer.Fact{
		Kind: "example.service", SchemaVersion: "1.0.0", StableKey: key,
		ObservedAt: time.Date(2029, 12, 31, 0, 0, 0, 0, time.UTC), Payload: map[string]any{"name": key, "replicas": 2},
	}
}

func testRequest(keys ...string) reducer.Request {
	facts := make([]reducer.Fact, 0, len(keys))
	for _, key := range keys {
		facts = append(facts, testFact(key))
	}
	m := testManifest()
	return reducer.Request{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1,
		GrantID:         "grant-1",
		Claim: reducer.Claim{
			ComponentID: "example.reducer", InstanceID: "i-1", Domain: "workload_materialization",
			Scope:        reducer.Scope{ID: "scope-1", Kind: "repository"},
			GenerationID: "gen-1", WorkItemID: "w-1", FencingToken: "f-1", Attempt: 1,
			Deadline: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		Facts:    facts,
		Quotas:   reducer.Quotas{MaxFactsPerGeneration: 100, MaxIntentsPerClaim: 100, MaxBytesPerIntent: 4096},
		Contract: m.Contract(),
	}
}

func testFixtures() []Fixture {
	return []Fixture{{Name: "three services", Request: testRequest("svc-a", "svc-b", "svc-c")}}
}

func assertion(key string) reducer.Assertion {
	return reducer.Assertion{
		Op: reducer.OpUpsert, IdempotencyKey: key, RetractionKey: "r/" + key,
		TruthLayer: truth.LayerCanonicalAsset, Confidence: 0.9,
		Provenance: truth.Provenance{Basis: truth.ProvenanceBasisDerived},
	}
}

func nodeFor(key string) reducer.NodeIntent {
	return reducer.NodeIntent{Assertion: assertion("node/" + key), Label: "Service", Identity: map[string]string{"name": key}}
}

// goodReduce emits one node intent per input fact, independent of fact order.
func goodReduce(_ context.Context, req reducer.Request) ([]reducer.Intent, error) {
	out := make([]reducer.Intent, 0, len(req.Facts))
	for _, fact := range req.Facts {
		out = append(out, nodeFor(fact.StableKey))
	}
	return out, nil
}

func hasCode(report Report, code FindingCode) bool {
	for _, finding := range report.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
