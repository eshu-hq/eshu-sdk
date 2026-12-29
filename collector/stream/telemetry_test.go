// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

func TestTerminalTelemetryValidationAndRoundTrip(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	term := Terminal{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		State:           collector.ResultComplete,
		Claim: collector.Claim{
			ComponentID:   "comp-1",
			InstanceID:    "inst-1",
			CollectorKind: "github",
			SourceSystem:  "github",
			Scope:         collector.Scope{ID: "org/repo", Kind: "repository"},
			SourceRunID:   "run-1",
			GenerationID:  "gen-1",
			WorkItemID:    "work-1",
			FencingToken:  "fence-1",
			Attempt:       1,
			Deadline:      now.Add(time.Minute),
			ConfigHandle:  "cfg-1",
		},
		Generation: collector.Generation{
			ID:         "gen-1",
			ObservedAt: now,
		},
		Telemetry: &collector.Telemetry{
			Counters: []collector.CounterDelta{
				{Name: "eshu_collector_items_total", Value: 3},
			},
		},
	}

	if err := term.Validate(); err != nil {
		t.Fatalf("Terminal.Validate() error = %v", err)
	}
	raw, err := json.Marshal(term)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Terminal
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&decoded); err != nil {
		t.Fatalf("strict decode Terminal: %v", err)
	}
	if decoded.Telemetry == nil || len(decoded.Telemetry.Counters) != 1 || decoded.Telemetry.Counters[0].Value != 3 {
		t.Fatalf("decoded Telemetry = %+v", decoded.Telemetry)
	}

	bad := term
	bad.Telemetry = &collector.Telemetry{
		Counters: []collector.CounterDelta{{Name: "eshu_collector_items_total", Value: -5}},
	}
	err = bad.Validate()
	if !errors.Is(err, ErrInvalidTerminal) || !errors.Is(err, collector.ErrInvalidTelemetry) {
		t.Fatalf("Terminal.Validate() invalid telemetry error = %v, want ErrInvalidTerminal + ErrInvalidTelemetry", err)
	}
}
