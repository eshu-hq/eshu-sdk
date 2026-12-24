// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/command"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
	"github.com/eshu-hq/eshu-sdk/collector/marker"
)

// Example_endToEndCollectorLifecycle demonstrates a complete out-of-tree
// collector lifecycle using the collector module's public packages:
//   - derives a host contract from a conformance manifest,
//   - executes a bounded stdio collector handler via command.Run,
//   - replaces sensitive fields with keyed HMAC markers from collector/marker,
//   - validates the emitted result against the host contract and conformance harness.
func Example_endToEndCollectorLifecycle() {
	observedAt := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)

	manifest := conformance.Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata: conformance.Metadata{
			ID:        "dev.example.collector.servicecheck",
			Name:      "Service Check Collector",
			Publisher: "example",
			Version:   "0.1.0",
		},
		Spec: conformance.Spec{
			CompatibleCore: ">=0.0.5 <0.2.0",
			ComponentType:  conformance.ComponentTypeCollector,
			CollectorKinds: []string{"servicecheck"},
			Runtime: conformance.RuntimeContract{
				SDKProtocol: collector.ProtocolVersionV1Alpha1,
				Adapter:     "oci",
			},
			Artifacts: []conformance.Artifact{{
				Platform: "linux/amd64",
				Image:    "ghcr.io/example/servicecheck@sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			}},
			EmittedFacts: []conformance.FactFamily{{
				Kind:             "dev.example.servicecheck.status",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []string{string(collector.SourceConfidenceObserved)},
			}},
			ConsumerContracts: conformance.ConsumerContracts{
				Reducer: conformance.ReducerContract{
					Phases: []string{conformance.SourceEvidenceOnlyReducerPhase},
				},
			},
			Telemetry: conformance.Telemetry{MetricsPrefix: "eshu_dp_example_servicecheck_"},
		},
	}

	req := collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		Claim: collector.Claim{
			ComponentID:   manifest.Metadata.ID,
			InstanceID:    "servicecheck-primary",
			CollectorKind: "servicecheck",
			SourceSystem:  manifest.Metadata.ID,
			Scope:         collector.Scope{ID: "env:prod", Kind: "environment"},
			SourceRunID:   "run-42",
			GenerationID:  "gen-42",
			WorkItemID:    "work-42",
			FencingToken:  "fence-42",
			Attempt:       1,
			Deadline:      time.Now().UTC().Add(time.Hour),
			ConfigHandle:  "config:servicecheck",
		},
		Contract: manifest.Contract(),
	}

	key, err := marker.NewKey([]byte("example-32-byte-hmac-key-0123456"))
	if err != nil {
		panic(err)
	}

	handler := func(_ context.Context, r collector.Request) (collector.Result, error) {
		redactedOwner := marker.String("oncall@example.invalid", "contact_pii", "service.owner_contact", key)
		return collector.Result{
			ProtocolVersion: r.ProtocolVersion,
			State:           collector.ResultComplete,
			Claim:           r.Claim,
			Generation:      collector.Generation{ID: r.Claim.GenerationID, ObservedAt: observedAt},
			Facts: []collector.Fact{{
				Kind:             "dev.example.servicecheck.status",
				SchemaVersion:    "1.0.0",
				StableKey:        "servicecheck:checkout:prod",
				SourceConfidence: collector.SourceConfidenceObserved,
				ObservedAt:       observedAt,
				SourceRef: collector.SourceRef{
					SourceSystem: r.Claim.SourceSystem,
					ScopeID:      r.Claim.Scope.ID,
					GenerationID: r.Claim.GenerationID,
					FactKey:      "servicecheck:checkout:prod",
					URI:          "servicecheck://prod/checkout",
					RecordID:     "checkout",
				},
				Payload: map[string]any{
					"service":      "checkout",
					"healthy":      true,
					"owner_marker": redactedOwner.Marker,
				},
				Redactions: []collector.Redaction{{
					Field:  redactedOwner.Source,
					Reason: redactedOwner.Reason,
				}},
			}},
		}, nil
	}

	reqBytes, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}
	var stdout bytes.Buffer
	opts := command.Options{
		SupportedProtocols: []string{collector.ProtocolVersionV1Alpha1},
		MaxRequestBytes:    64 * 1024,
		MaxResultBytes:     64 * 1024,
	}
	if err := command.Run(context.Background(), bytes.NewReader(reqBytes), &stdout, handler, opts); err != nil {
		panic(err)
	}

	var result collector.Result
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		panic(err)
	}
	report := conformance.Run(conformance.Request{
		Manifest: manifest,
		Fixtures: []collector.Result{result},
		Mode:     conformance.ModeFixture,
	})
	markerVal, _ := result.Facts[0].Payload["owner_marker"].(string)

	fmt.Printf("conformance=%s facts=%d redacted_prefix=%t\n",
		report.Status, report.Summary.FactCount, strings.HasPrefix(markerVal, marker.Prefix))
	// Output:
	// conformance=passed facts=1 redacted_prefix=true
}
