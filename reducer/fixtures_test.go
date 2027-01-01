// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

var fixtureDeadline = time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

func validContract() Contract {
	return Contract{
		ProtocolVersion: ProtocolVersionV1Alpha1,
		Facts: []FactDeclaration{
			{Kind: "example.service", SchemaVersions: []string{"1.0.0"}},
			{Kind: "example.deployment", SchemaVersions: []string{"1.0.0", "1.1.0"}},
		},
		Labels:       []string{"Service", "Workload"},
		EdgeTypes:    []string{"DEPLOYS_TO"},
		FindingKinds: []string{"orphaned_workload"},
	}
}

func validClaim() Claim {
	return Claim{
		ComponentID:  "example.reducer",
		InstanceID:   "instance-1",
		Domain:       "workload_materialization",
		Scope:        Scope{ID: "scope-1", Kind: "repository"},
		GenerationID: "gen-1",
		WorkItemID:   "work-1",
		FencingToken: "fence-1",
		Attempt:      1,
		Deadline:     fixtureDeadline,
	}
}

func validFact(kind, key string) Fact {
	return Fact{
		Kind:          kind,
		SchemaVersion: "1.0.0",
		StableKey:     key,
		ObservedAt:    time.Date(2029, 12, 31, 0, 0, 0, 0, time.UTC),
		Payload:       map[string]any{"name": key},
	}
}

func validRequest() Request {
	return Request{
		ProtocolVersion: ProtocolVersionV1Alpha1,
		GrantID:         "grant-1",
		Claim:           validClaim(),
		Facts: []Fact{
			validFact("example.service", "svc-a"),
			validFact("example.deployment", "dep-a"),
		},
		Quotas:   Quotas{MaxFactsPerGeneration: 100, MaxIntentsPerClaim: 100, MaxBytesPerIntent: 8192},
		Contract: validContract(),
	}
}

func validAssertion(key string) Assertion {
	return Assertion{
		Op:             OpUpsert,
		IdempotencyKey: key,
		RetractionKey:  "retract/" + key,
		TruthLayer:     truth.LayerCanonicalAsset,
		Confidence:     0.9,
		Provenance:     truth.Provenance{Basis: truth.ProvenanceBasisDerived, Rationale: "joined on name"},
		Evidence: []truth.Evidence{{
			Kind:       "name_match",
			Confidence: 0.8,
			Citation:   truth.Citation{RepoID: "repo-1", RelativePath: "deploy/app.yaml", StartLine: 1, EndLine: 4},
			Provenance: truth.Provenance{Basis: truth.ProvenanceBasisSourceContent},
		}},
		Citations: []truth.Citation{{EntityID: "entity-1"}},
	}
}

func validNode(key string) NodeIntent {
	return NodeIntent{
		Assertion:  validAssertion(key),
		Label:      "Service",
		Identity:   map[string]string{"name": key},
		Properties: map[string]any{"tier": "gold", "replicas": 3},
	}
}

func validEdge(key string) EdgeIntent {
	return EdgeIntent{
		Assertion: validAssertion(key),
		RelType:   "DEPLOYS_TO",
		From:      NodeRef{Label: "Service", Identity: map[string]string{"name": key}},
		To:        NodeRef{Label: "Workload", Identity: map[string]string{"name": key}},
	}
}

func validFinding(key string) FindingIntent {
	return FindingIntent{
		Assertion: validAssertion(key),
		Kind:      "orphaned_workload",
		Subject:   NodeRef{Label: "Workload", Identity: map[string]string{"name": key}},
		Severity:  SeverityMedium,
		Summary:   "no owning service",
	}
}
