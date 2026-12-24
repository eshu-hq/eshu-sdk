// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package command_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/command"
)

func Example() {
	observedAt := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	req := collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha1,
		Claim: collector.Claim{
			ComponentID:   "dev.example.collector.demo",
			InstanceID:    "demo-1",
			CollectorKind: "demo",
			SourceSystem:  "dev.example.collector.demo",
			Scope:         collector.Scope{ID: "scope:1", Kind: "tenant"},
			SourceRunID:   "run-1",
			GenerationID:  "gen-1",
			WorkItemID:    "work-1",
			FencingToken:  "fence-1",
			Attempt:       1,
			Deadline:      time.Now().UTC().Add(time.Hour),
			ConfigHandle:  "config:demo",
		},
		Contract: collector.Contract{
			ProtocolVersion: collector.ProtocolVersionV1Alpha1,
			Facts: []collector.FactDeclaration{{
				Kind:             "dev.example.demo.ping",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []collector.SourceConfidence{collector.SourceConfidenceObserved},
			}},
		},
	}

	rawReq, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}
	var out bytes.Buffer
	handler := func(_ context.Context, r collector.Request) (collector.Result, error) {
		return collector.Result{
			ProtocolVersion: r.ProtocolVersion,
			State:           collector.ResultComplete,
			Claim:           r.Claim,
			Generation:      collector.Generation{ID: r.Claim.GenerationID, ObservedAt: observedAt},
		}, nil
	}
	opts := command.Options{
		SupportedProtocols: []string{collector.ProtocolVersionV1Alpha1},
		MaxRequestBytes:    64 * 1024,
		MaxResultBytes:     64 * 1024,
	}
	if err := command.Run(context.Background(), bytes.NewReader(rawReq), &out, handler, opts); err != nil {
		panic(err)
	}

	var res collector.Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		panic(err)
	}
	fmt.Printf("protocol=%s state=%s\n", res.ProtocolVersion, res.State)
	// Output:
	// protocol=collector-sdk/v1alpha1 state=complete
}
