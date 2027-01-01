// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

func TestFrameValidate(t *testing.T) {
	t.Parallel()
	n, e, f := testNode("n"), testEdge("e"), testFinding("f")
	s := reducer.Status{Class: reducer.StatusProgress}
	term := testTerminal(reducer.StateComplete)
	good := []Frame{
		{Type: FrameNodeIntent, Sequence: 1, NodeIntent: &n},
		{Type: FrameEdgeIntent, Sequence: 2, EdgeIntent: &e},
		{Type: FrameFindingIntent, Sequence: 3, FindingIntent: &f},
		{Type: FrameStatus, Sequence: 4, Status: &s},
		{Type: FrameTerminal, Sequence: 5, Terminal: &term},
	}
	for _, frame := range good {
		if err := frame.Validate(); err != nil {
			t.Errorf("%s: %v", frame.Type, err)
		}
	}
	badStatus := reducer.Status{Class: "bogus"}
	badNode := testNode("bad")
	badNode.Confidence = 5
	bad := []Frame{
		{Type: FrameNodeIntent, Sequence: 0, NodeIntent: &n},
		{Type: "mystery", Sequence: 1},
		{Type: FrameNodeIntent, Sequence: 1},
		{Type: FrameNodeIntent, Sequence: 1, NodeIntent: &n, EdgeIntent: &e},
		{Type: FrameEdgeIntent, Sequence: 1, NodeIntent: &n},
		{Type: FrameStatus, Sequence: 1, Status: &s, Terminal: &term},
		{Type: FrameStatus, Sequence: 1, Status: &badStatus},
		{Type: FrameNodeIntent, Sequence: 1, NodeIntent: &badNode},
		{Type: FrameTerminal, Sequence: 1},
	}
	for i, frame := range bad {
		if err := frame.Validate(); !errors.Is(err, ErrInvalidFrame) {
			t.Errorf("bad frame %d: err = %v, want ErrInvalidFrame", i, err)
		}
	}
	if _, ok := (Frame{Type: FrameStatus, Status: &s}).Intent(); ok {
		t.Error("a status frame carries no intent")
	}
	if in, ok := good[2].Intent(); !ok || in.IntentType() != reducer.IntentFinding {
		t.Error("Intent() must return the finding payload")
	}
}

func TestTerminalValidate(t *testing.T) {
	t.Parallel()
	if err := testTerminal(reducer.StateComplete).Validate(); err != nil {
		t.Fatalf("valid terminal: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Terminal)
		want   error
	}{
		{"protocol", func(x *Terminal) { x.ProtocolVersion = "x" }, reducer.ErrUnsupportedProtocol},
		{"state", func(x *Terminal) { x.State = "partial" }, ErrInvalidTerminal},
		{"claim", func(x *Terminal) { x.Claim.Attempt = 0 }, reducer.ErrInvalidClaim},
		{"generation", func(x *Terminal) { x.Generation.ID = "other" }, reducer.ErrInvalidClaim},
		{"blank generation", func(x *Terminal) { x.Generation.ID = ""; x.Claim.GenerationID = "" }, ErrInvalidTerminal},
		{"negative intents", func(x *Terminal) { x.IntentCount = -1 }, ErrInvalidTerminal},
		{"negative statuses", func(x *Terminal) { x.StatusCount = -1 }, ErrInvalidTerminal},
		{"retryable with intents", func(x *Terminal) { x.State = reducer.StateRetryable; x.IntentCount = 1 }, ErrInvalidTerminal},
		{"terminal with intents", func(x *Terminal) { x.State = reducer.StateTerminal; x.IntentCount = 1 }, ErrInvalidTerminal},
		{"secret metadata", func(x *Terminal) { x.Metadata = map[string]any{"token": "x"} }, reducer.ErrUnsafeContent},
		{"unserializable metadata", func(x *Terminal) { x.Metadata = map[string]any{"f": math.NaN()} }, reducer.ErrUnsafeContent},
		{"oversize metadata", func(x *Terminal) {
			x.Metadata = map[string]any{"blob": strings.Repeat("a", int(MaxTerminalMetadataBytes))}
		}, reducer.ErrUnsafeContent},
		{"telemetry", func(x *Terminal) {
			x.Telemetry = &reducer.Telemetry{Counters: []reducer.CounterDelta{{Name: "Bad Name"}}}
		}, reducer.ErrInvalidTelemetry},
	}
	for _, tt := range tests {
		term := testTerminal(reducer.StateComplete)
		tt.mutate(&term)
		err := term.Validate()
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
	ok := testTerminal(reducer.StateComplete)
	ok.Metadata = map[string]any{"rows": 3}
	ok.Telemetry = &reducer.Telemetry{Counters: []reducer.CounterDelta{{Name: "reducer.intents", Value: 1}}}
	if err := ok.Validate(); err != nil {
		t.Fatalf("metadata+telemetry: %v", err)
	}
}

func TestStatusTrackerStateRules(t *testing.T) {
	t.Parallel()
	var none, retry, zeroRetry, terminal statusTracker
	retry.observe(reducer.Status{Class: reducer.StatusFailure, FailureClass: "x", RetryAfterSeconds: 5})
	zeroRetry.observe(reducer.Status{Class: reducer.StatusFailure, FailureClass: "x"})
	terminal.observe(reducer.Status{Class: reducer.StatusFailure, FailureClass: "x"})
	tests := []struct {
		name    string
		tracker statusTracker
		state   reducer.State
		wantErr bool
	}{
		{"complete no status", none, reducer.StateComplete, false},
		{"retryable ok", retry, reducer.StateRetryable, false},
		{"retryable without failure", none, reducer.StateRetryable, true},
		{"retryable zero retry", zeroRetry, reducer.StateRetryable, true},
		{"terminal ok", terminal, reducer.StateTerminal, false},
		{"terminal without failure", none, reducer.StateTerminal, true},
	}
	for _, tt := range tests {
		err := tt.tracker.validateForState(tt.state)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", tt.name, err, tt.wantErr)
		}
	}
}

func TestClaimsEqual(t *testing.T) {
	t.Parallel()
	a, b := testClaim(), testClaim()
	if !claimsEqual(a, b) {
		t.Fatal("identical claims must be equal")
	}
	mutations := []func(*reducer.Claim){
		func(c *reducer.Claim) { c.ComponentID = "x" }, func(c *reducer.Claim) { c.InstanceID = "x" },
		func(c *reducer.Claim) { c.Domain = "x" }, func(c *reducer.Claim) { c.Scope.ID = "x" },
		func(c *reducer.Claim) { c.GenerationID = "x" }, func(c *reducer.Claim) { c.WorkItemID = "x" },
		func(c *reducer.Claim) { c.FencingToken = "x" }, func(c *reducer.Claim) { c.Attempt = 9 },
		func(c *reducer.Claim) { c.Deadline = c.Deadline.Add(time.Second) },
	}
	for i, mutate := range mutations {
		c := testClaim()
		mutate(&c)
		if claimsEqual(a, c) {
			t.Errorf("mutation %d must break claim equality", i)
		}
	}
}
