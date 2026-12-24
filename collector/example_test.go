// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector_test

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

func Example() {
	observedAt := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	contract := collector.Contract{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		Facts: []collector.FactDeclaration{{
			Kind:             "dev.example.inventory.item",
			SchemaVersions:   []string{"1.0.0"},
			SourceConfidence: []collector.SourceConfidence{collector.SourceConfidenceObserved},
		}},
	}
	claim := collector.Claim{
		ComponentID:   "dev.example.collector.inventory",
		InstanceID:    "inventory-primary",
		CollectorKind: "inventory",
		SourceSystem:  "dev.example.collector.inventory",
		Scope:         collector.Scope{ID: "account:123456789012", Kind: "account"},
		SourceRunID:   "run-1",
		GenerationID:  "gen-1",
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      observedAt.Add(time.Hour),
		ConfigHandle:  "config:inventory",
	}
	result := collector.Result{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		State:           collector.ResultComplete,
		Claim:           claim,
		Generation:      collector.Generation{ID: "gen-1", ObservedAt: observedAt},
		Facts: []collector.Fact{{
			Kind:             "dev.example.inventory.item",
			SchemaVersion:    "1.0.0",
			StableKey:        "inventory:item:1",
			SourceConfidence: collector.SourceConfidenceObserved,
			ObservedAt:       observedAt,
			SourceRef: collector.SourceRef{
				SourceSystem: "dev.example.collector.inventory",
				ScopeID:      "account:123456789012",
				GenerationID: "gen-1",
				FactKey:      "inventory:item:1",
				URI:          "inventory://item/1",
				RecordID:     "item-1",
			},
			Payload: map[string]any{"name": "web-gateway"},
		}},
	}

	report, err := collector.NewValidator(contract).ValidateResult(result)
	if err != nil {
		panic(err)
	}
	fmt.Printf("facts=%d state=%s\n", report.FactCount, result.State)
	// Output:
	// facts=1 state=complete
}
