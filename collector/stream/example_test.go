// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/stream"
)

func ExampleRun() {
	claim := collector.Claim{
		ComponentID:   "comp-git",
		InstanceID:    "inst-1",
		CollectorKind: "git",
		SourceSystem:  "git",
		Scope:         collector.Scope{ID: "repo:acme/api", Kind: "repository"},
		SourceRunID:   "run-1",
		GenerationID:  "gen-1",
		WorkItemID:    "work-1",
		FencingToken:  "fence-1",
		Attempt:       1,
		Deadline:      time.Now().UTC().Add(time.Hour),
		ConfigHandle:  "cfg-1",
	}
	reqBytes, err := json.Marshal(collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		Claim:           claim,
		Contract:        collector.Contract{ProtocolVersion: collector.ProtocolVersionV1Alpha4},
	})
	if err != nil {
		panic(err)
	}

	var stdout bytes.Buffer
	err = stream.Run(context.Background(), bytes.NewReader(reqBytes), &stdout,
		func(_ context.Context, req collector.Request, em *stream.Emitter) (stream.Terminal, error) {
			if err := em.EmitFact(collector.Fact{
				Kind:             "git.file",
				SchemaVersion:    "1.0.0",
				StableKey:        "main.go",
				SourceConfidence: collector.SourceConfidenceObserved,
				ObservedAt:       time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
				SourceRef: collector.SourceRef{
					SourceSystem: req.Claim.SourceSystem,
					ScopeID:      req.Claim.Scope.ID,
					GenerationID: req.Claim.GenerationID,
					FactKey:      "main.go",
					URI:          "https://github.com/acme/api/blob/main/main.go",
					RecordID:     "main.go",
				},
				Payload: map[string]any{"path": "main.go"},
			}); err != nil {
				return stream.Terminal{}, err
			}
			return stream.Terminal{
				ProtocolVersion: collector.ProtocolVersionV1Alpha4,
				State:           collector.ResultComplete,
				Claim:           req.Claim,
				Generation: collector.Generation{
					ID:         req.Claim.GenerationID,
					ObservedAt: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
				},
			}, nil
		},
		stream.RunOptions{
			MaxRequestBytes: stream.DefaultMaxRequestBytes,
			MaxFrameBytes:   stream.DefaultMaxFrameBytes,
		},
	)
	if err != nil {
		panic(err)
	}

	var keys []string
	term, err := stream.Read(context.Background(), &stdout, stream.ReadOptions{
		MaxFrameBytes: stream.DefaultMaxFrameBytes,
	}, func(f collector.Fact) error {
		keys = append(keys, f.StableKey)
		return nil
	}, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("state=%s facts=%d keys=%v\n", term.State, term.FactCount, keys)
	// Output: state=complete facts=1 keys=[main.go]
}
