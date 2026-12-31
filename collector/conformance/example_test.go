// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance_test

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
)

func Example() {
	observedAt := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	manifest := conformance.Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata: conformance.Metadata{
			ID:        "dev.example.collector.scorecard",
			Name:      "Scorecard Collector",
			Publisher: "example",
			Version:   "0.1.0",
		},
		Spec: conformance.Spec{
			CompatibleCore: ">=0.0.5 <0.2.0",
			ComponentType:  conformance.ComponentTypeCollector,
			CollectorKinds: []string{"scorecard"},
			Runtime: conformance.RuntimeContract{
				SDKProtocol: collector.ProtocolVersionV1Alpha1,
				Adapter:     "oci",
			},
			Artifacts: []conformance.Artifact{{
				Platform: "linux/amd64",
				Image:    "ghcr.io/example/scorecard@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			}},
			EmittedFacts: []conformance.FactFamily{{
				Kind:             "dev.example.scorecard.snapshot",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []string{string(collector.SourceConfidenceReported)},
			}},
			ConsumerContracts: conformance.ConsumerContracts{
				Reducer: conformance.ReducerContract{
					Phases: []string{conformance.SourceEvidenceOnlyReducerPhase},
				},
			},
			Telemetry: conformance.Telemetry{MetricsPrefix: "eshu_dp_example_scorecard_"},
		},
	}

	claim := collector.Claim{
		ComponentID:   manifest.Metadata.ID,
		InstanceID:    "scorecard-primary",
		CollectorKind: "scorecard",
		SourceSystem:  manifest.Metadata.ID,
		Scope:         collector.Scope{ID: "component:scorecard-primary", Kind: "component"},
		SourceRunID:   "run-1",
		GenerationID:  "gen-1",
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      observedAt.Add(time.Hour),
		ConfigHandle:  "config:scorecard",
	}
	fixture := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		State:           collector.ResultComplete,
		Claim:           claim,
		Generation:      collector.Generation{ID: "gen-1", ObservedAt: observedAt},
		Facts: []collector.Fact{{
			Kind:             "dev.example.scorecard.snapshot",
			SchemaVersion:    "1.0.0",
			StableKey:        "scorecard:snapshot:1",
			SourceConfidence: collector.SourceConfidenceReported,
			ObservedAt:       observedAt,
			SourceRef: collector.SourceRef{
				SourceSystem: manifest.Metadata.ID,
				ScopeID:      claim.Scope.ID,
				GenerationID: "gen-1",
				FactKey:      "scorecard:snapshot:1",
				URI:          "component://scorecard/snapshot/1",
				RecordID:     "snapshot-1",
			},
			Payload: map[string]any{"score": float64(98)},
		}},
	}

	report := conformance.Run(conformance.Request{
		Manifest: manifest,
		Fixtures: []collector.Result{fixture},
		Mode:     conformance.ModeFixture,
	})
	fmt.Printf("status=%s fixtures=%d facts=%d\n",
		report.Status, report.Summary.FixtureCount, report.Summary.FactCount)
	// Output:
	// status=passed fixtures=1 facts=1
}

func ExampleVerifyProducerFixture() {
	schema := json.RawMessage(`{
		"type": "object",
		"required": ["score"],
		"properties": {"score": {"type": "number"}},
		"additionalProperties": true
	}`)
	collect := func() (collector.Result, error) {
		now := time.Now().UTC()
		return collector.Result{
			ProtocolVersion: collector.ProtocolVersionV1Alpha1,
			State:           collector.ResultComplete,
			Claim: collector.Claim{
				ComponentID:   "dev.example.collector.scorecard",
				InstanceID:    "scorecard-primary",
				CollectorKind: "scorecard",
				SourceSystem:  "dev.example.collector.scorecard",
				Scope:         collector.Scope{ID: "component:scorecard-primary", Kind: "component"},
				SourceRunID:   "run-1",
				GenerationID:  "ephemeral-gen",
				WorkItemID:    "work-1",
				FencingToken:  "fence-1",
				Attempt:       1,
				Deadline:      time.Date(2026, time.June, 9, 16, 0, 0, 0, time.UTC),
				ConfigHandle:  "config:scorecard",
			},
			Generation: collector.Generation{ID: "ephemeral-gen", ObservedAt: now},
			Facts: []collector.Fact{{
				Kind:             "dev.example.scorecard.snapshot",
				SchemaVersion:    "1.0.0",
				StableKey:        "scorecard:snapshot:1",
				SourceConfidence: collector.SourceConfidenceReported,
				ObservedAt:       now,
				SourceRef: collector.SourceRef{
					SourceSystem: "dev.example.collector.scorecard",
					ScopeID:      "component:scorecard-primary",
					GenerationID: "ephemeral-gen",
					FactKey:      "scorecard:snapshot:1",
					URI:          "https://api.example.test/scorecard/1",
					RecordID:     "snapshot-1",
				},
				Payload: map[string]any{"score": 98},
			}},
		}, nil
	}

	artifact, err := conformance.VerifyProducerFixture(conformance.VerifyProducerFixtureOptions{
		ProducerFixtureOptions: conformance.ProducerFixtureOptions{
			PayloadSchemas:          map[string]json.RawMessage{"dev.example.scorecard.snapshot": schema},
			EnforcePlaceholderHosts: true,
		},
		Collect: collect,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("facts=%d kinds=%v sha256_len=%d\n", artifact.FactCount, artifact.FactKinds, len(artifact.SHA256))
	// Output:
	// facts=1 kinds=[dev.example.scorecard.snapshot] sha256_len=64
}
