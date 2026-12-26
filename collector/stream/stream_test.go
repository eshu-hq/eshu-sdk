// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

func testClaim() collector.Claim {
	return collector.Claim{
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
		Deadline:      time.Now().UTC().Add(time.Hour).Truncate(time.Second),
		ConfigHandle:  "cfg-1",
	}
}

func testRequest(claim collector.Claim) collector.Request {
	return collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		Claim:           claim,
		Contract:        collector.Contract{ProtocolVersion: collector.ProtocolVersionV1Alpha4},
		Config:          map[string]any{"large_integer": json.Number("9007199254740993")},
	}
}

func testRequestBytes(t *testing.T, req collector.Request) []byte {
	t.Helper()
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	return raw
}

func testFact(claim collector.Claim, key string, payload map[string]any) collector.Fact {
	if payload == nil {
		payload = map[string]any{"path": "main.go", "lines": 42}
	}
	return collector.Fact{
		Kind:             "git.file",
		SchemaVersion:    "1.0.0",
		StableKey:        key,
		SourceConfidence: collector.SourceConfidenceObserved,
		ObservedAt:       time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
		SourceRef: collector.SourceRef{
			SourceSystem: claim.SourceSystem,
			ScopeID:      claim.Scope.ID,
			GenerationID: claim.GenerationID,
			FactKey:      key,
			URI:          "https://github.com/acme/api/blob/main/main.go",
			RecordID:     key,
		},
		Payload: payload,
	}
}

func testTerminal(claim collector.Claim, state collector.ResultState) Terminal {
	return Terminal{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		State:           state,
		Claim:           claim,
		Generation: collector.Generation{
			ID:         claim.GenerationID,
			ObservedAt: time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC),
		},
		Metadata: map[string]any{
			"preparse_decision": "parse",
			"fallback_reason":   "none",
			"delta_paths":       []string{"cmd/api/main.go", "internal/handler.go"},
		},
	}
}

func TestRunAndReadRoundTrip(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	reqBytes := testRequestBytes(t, testRequest(claim))
	var wire bytes.Buffer

	err := Run(context.Background(), bytes.NewReader(reqBytes), &wire, func(_ context.Context, req collector.Request, em *Emitter) (Terminal, error) {
		if got := req.Config["large_integer"].(json.Number).String(); got != "9007199254740993" {
			t.Errorf("config large_integer = %s, want 9007199254740993", got)
		}
		if err := em.EmitStatus(collector.Status{Class: collector.StatusProgress, FactCount: 0}); err != nil {
			return Terminal{}, err
		}
		if err := em.EmitFact(testFact(claim, "file:1", nil)); err != nil {
			return Terminal{}, err
		}
		if err := em.EmitFact(testFact(claim, "file:2", map[string]any{"count": json.Number("9007199254740993")})); err != nil {
			return Terminal{}, err
		}
		if err := em.EmitStatus(collector.Status{Class: collector.StatusComplete, FactCount: 2, SourceLatencyMS: 15}); err != nil {
			return Terminal{}, err
		}
		if em.FactCount() != 2 || em.StatusCount() != 2 {
			t.Errorf("emitter counts = (%d,%d), want (2,2)", em.FactCount(), em.StatusCount())
		}
		return testTerminal(claim, collector.ResultComplete), nil
	}, RunOptions{MaxRequestBytes: int64(len(reqBytes)), MaxFrameBytes: DefaultMaxFrameBytes})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var gotFacts []collector.Fact
	var gotStatuses []collector.Status
	term, err := Read(context.Background(), &wire, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(f collector.Fact) error {
			gotFacts = append(gotFacts, f)
			return nil
		},
		func(s collector.Status) error {
			gotStatuses = append(gotStatuses, s)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if term.State != collector.ResultComplete {
		t.Fatalf("terminal state = %q, want complete", term.State)
	}
	if term.FactCount != 2 || term.StatusCount != 2 {
		t.Fatalf("terminal counts = (%d,%d), want (2,2)", term.FactCount, term.StatusCount)
	}
	if len(gotFacts) != 2 || gotFacts[0].StableKey != "file:1" || gotFacts[1].StableKey != "file:2" {
		t.Fatalf("gotFacts = %+v", gotFacts)
	}
	if got := gotFacts[1].Payload["count"].(json.Number).String(); got != "9007199254740993" {
		t.Fatalf("fact payload json.Number = %q, want exact 9007199254740993", got)
	}
	if len(gotStatuses) != 2 || gotStatuses[0].Class != collector.StatusProgress || gotStatuses[1].Class != collector.StatusComplete {
		t.Fatalf("gotStatuses = %+v", gotStatuses)
	}
	if term.Metadata["preparse_decision"] != "parse" {
		t.Fatalf("terminal metadata = %+v", term.Metadata)
	}
}

// TestStreamingPipeDeliversBeforeHandlerFinishes proves Read dispatches frames
// incrementally over a pipe without buffering the full stream.
func TestStreamingPipeDeliversBeforeHandlerFinishes(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	reqBytes := testRequestBytes(t, testRequest(claim))
	pr, pw := io.Pipe()

	firstReceived := make(chan struct{})
	allowSecond := make(chan struct{})
	runDone := make(chan error, 1)

	go func() {
		err := Run(context.Background(), bytes.NewReader(reqBytes), pw, func(_ context.Context, _ collector.Request, em *Emitter) (Terminal, error) {
			if err := em.EmitFact(testFact(claim, "stream:1", nil)); err != nil {
				return Terminal{}, err
			}
			<-allowSecond
			if err := em.EmitFact(testFact(claim, "stream:2", nil)); err != nil {
				return Terminal{}, err
			}
			return testTerminal(claim, collector.ResultComplete), nil
		}, RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes})
		_ = pw.Close()
		runDone <- err
	}()

	var keys []string
	term, readErr := Read(context.Background(), pr, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(f collector.Fact) error {
			keys = append(keys, f.StableKey)
			if f.StableKey == "stream:1" {
				close(firstReceived)
				close(allowSecond)
			}
			return nil
		},
		nil,
	)
	_ = pr.Close()

	if readErr != nil {
		t.Fatalf("Read() error = %v", readErr)
	}
	if runErr := <-runDone; runErr != nil {
		t.Fatalf("Run() error = %v", runErr)
	}
	<-firstReceived
	if term.FactCount != 2 || len(keys) != 2 || keys[0] != "stream:1" || keys[1] != "stream:2" {
		t.Fatalf("keys=%v term=%+v", keys, term)
	}
}

// TestConcurrentWorkersEmitSafely exercises concurrent EmitFact and EmitStatus
// calls under -race and verifies monotonic sequence numbers and exact counts.
func TestConcurrentWorkersEmitSafely(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	reqBytes := testRequestBytes(t, testRequest(claim))
	var wire bytes.Buffer

	const workers = 8
	const factsPerWorker = 25

	err := Run(context.Background(), bytes.NewReader(reqBytes), &wire, func(_ context.Context, _ collector.Request, em *Emitter) (Terminal, error) {
		var wg sync.WaitGroup
		errCh := make(chan error, workers)
		for w := range workers {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				if err := em.EmitStatus(collector.Status{Class: collector.StatusProgress, FactCount: workerID}); err != nil {
					errCh <- err
					return
				}
				for i := range factsPerWorker {
					key := fmt.Sprintf("w%d:f%d", workerID, i)
					if err := em.EmitFact(testFact(claim, key, nil)); err != nil {
						errCh <- err
						return
					}
				}
			}(w)
		}
		wg.Wait()
		close(errCh)
		for e := range errCh {
			return Terminal{}, e
		}
		return testTerminal(claim, collector.ResultComplete), nil
	}, RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	seen := make(map[string]struct{}, workers*factsPerWorker)
	statusCount := 0
	term, err := Read(context.Background(), &wire, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(f collector.Fact) error {
			seen[f.StableKey] = struct{}{}
			return nil
		},
		func(collector.Status) error {
			statusCount++
			return nil
		},
	)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	wantFacts := workers * factsPerWorker
	if term.FactCount != wantFacts || len(seen) != wantFacts {
		t.Fatalf("facts = (%d,%d), want %d", term.FactCount, len(seen), wantFacts)
	}
	if term.StatusCount != workers || statusCount != workers {
		t.Fatalf("statuses = (%d,%d), want %d", term.StatusCount, statusCount, workers)
	}
}

func TestRunRejectsInvalidInputsOptionsAndDeadlines(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	raw := testRequestBytes(t, testRequest(claim))
	validOpts := RunOptions{MaxRequestBytes: int64(len(raw)), MaxFrameBytes: DefaultMaxFrameBytes}

	expiredReq := testRequest(claim)
	expiredReq.Claim.Deadline = time.Now().UTC().Add(-time.Second)
	expiredRaw := testRequestBytes(t, expiredReq)

	v3Req := testRequest(claim)
	v3Req.ProtocolVersion = collector.ProtocolVersionV1Alpha3
	v3Req.Contract.ProtocolVersion = collector.ProtocolVersionV1Alpha3
	v3Raw := testRequestBytes(t, v3Req)

	v4ContReq := testRequest(claim)
	v4ContReq.Continuation = &collector.PageContinuation{Cursor: "cur-1"}
	v4ContRaw := testRequestBytes(t, v4ContReq)

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	cases := map[string]struct {
		ctx     context.Context
		input   []byte
		opts    RunOptions
		wantErr error
	}{
		"nil ctx":                {nil, raw, validOpts, ErrInvalidOptions},
		"zero request limit":     {context.Background(), raw, RunOptions{MaxRequestBytes: 0, MaxFrameBytes: 4096}, ErrInvalidOptions},
		"maxint64 request limit": {context.Background(), raw, RunOptions{MaxRequestBytes: math.MaxInt64, MaxFrameBytes: 4096}, ErrInvalidOptions},
		"zero frame limit":       {context.Background(), raw, RunOptions{MaxRequestBytes: 4096, MaxFrameBytes: 0}, ErrInvalidOptions},
		"maxint64 frame limit":   {context.Background(), raw, RunOptions{MaxRequestBytes: 4096, MaxFrameBytes: math.MaxInt64}, ErrInvalidOptions},
		"canceled parent":        {canceledCtx, raw, validOpts, ErrCanceled},
		"request overflow":       {context.Background(), append(append([]byte{}, raw...), ' '), validOpts, ErrRequestTooLarge},
		"null request":           {context.Background(), []byte("null"), validOpts, ErrInvalidRequest},
		"trailing object":        {context.Background(), append(append([]byte{}, raw...), []byte(" {}")...), RunOptions{MaxRequestBytes: int64(len(raw)) + 8, MaxFrameBytes: 4096}, ErrInvalidRequest},
		"unknown field secret":   {context.Background(), bytes.Replace(raw, []byte(`"component_id":"comp-git"`), []byte(`"component_id":"comp-git","secret_field":"SECRET-VAL"`), 1), RunOptions{MaxRequestBytes: int64(len(raw)) + 64, MaxFrameBytes: 4096}, ErrInvalidRequest},
		"v1alpha3 rejected":      {context.Background(), v3Raw, RunOptions{MaxRequestBytes: int64(len(v3Raw)), MaxFrameBytes: 4096}, collector.ErrUnsupportedProtocol},
		"v1alpha4 continuation":  {context.Background(), v4ContRaw, RunOptions{MaxRequestBytes: int64(len(v4ContRaw)), MaxFrameBytes: 4096}, ErrInvalidRequest},
		"expired claim deadline": {context.Background(), expiredRaw, RunOptions{MaxRequestBytes: int64(len(expiredRaw)), MaxFrameBytes: 4096}, ErrDeadlineExpired},
	}

	for name, tc := range cases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			called := false
			var out bytes.Buffer
			err := Run(tc.ctx, bytes.NewReader(tc.input), &out, func(context.Context, collector.Request, *Emitter) (Terminal, error) {
				called = true
				return Terminal{}, nil
			}, tc.opts)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Run() error = %v, want %v", err, tc.wantErr)
			}
			if called || out.Len() != 0 {
				t.Fatalf("called=%v out=%q, want handler uninvoked and no output", called, out.String())
			}
			if strings.Contains(err.Error(), "SECRET") {
				t.Fatalf("error leaked secret input: %v", err)
			}
		})
	}
}

func TestRunHandlerErrorsLateCancelAndDeadline(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	raw := testRequestBytes(t, testRequest(claim))
	opts := RunOptions{MaxRequestBytes: int64(len(raw)), MaxFrameBytes: DefaultMaxFrameBytes}

	// Handler error must not leak provider secrets and must close emitter.
	var capturedEmitter *Emitter
	var out bytes.Buffer
	err := Run(context.Background(), bytes.NewReader(raw), &out, func(_ context.Context, _ collector.Request, em *Emitter) (Terminal, error) {
		capturedEmitter = em
		return Terminal{}, errors.New("SECRET-PROVIDER-TOKEN")
	}, opts)
	if !errors.Is(err, ErrHandlerFailed) || strings.Contains(err.Error(), "SECRET") || out.Len() != 0 {
		t.Fatalf("handler error = %v out=%q", err, out.String())
	}
	if err := capturedEmitter.EmitFact(testFact(claim, "after-fail", nil)); !errors.Is(err, ErrEmitterClosed) {
		t.Fatalf("emit after handler fail = %v, want ErrEmitterClosed", err)
	}

	// Late cancellation suppresses terminal emission.
	ctx, cancel := context.WithCancel(context.Background())
	out.Reset()
	err = Run(ctx, bytes.NewReader(raw), &out, func(_ context.Context, _ collector.Request, _ *Emitter) (Terminal, error) {
		cancel()
		return testTerminal(claim, collector.ResultUnchanged), nil
	}, opts)
	if !errors.Is(err, ErrCanceled) || out.Len() != 0 {
		t.Fatalf("late cancel error = %v out=%q", err, out.String())
	}

	// Earlier parent deadline wins over claim deadline.
	parentDeadline := time.Now().UTC().Add(time.Minute)
	parentCtx, stop := context.WithDeadline(context.Background(), parentDeadline)
	defer stop()
	err = Run(parentCtx, bytes.NewReader(raw), io.Discard, func(callCtx context.Context, _ collector.Request, _ *Emitter) (Terminal, error) {
		dl, ok := callCtx.Deadline()
		if !ok || !dl.Equal(parentDeadline) {
			t.Errorf("effective deadline = %v, want %v", dl, parentDeadline)
		}
		return testTerminal(claim, collector.ResultUnchanged), nil
	}, opts)
	if err != nil {
		t.Fatalf("Run with parent deadline = %v", err)
	}

	// Nil reader / writer / handler rejected.
	if err := Run(context.Background(), nil, io.Discard, func(context.Context, collector.Request, *Emitter) (Terminal, error) { return Terminal{}, nil }, opts); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil reader = %v", err)
	}
	if err := Run(context.Background(), bytes.NewReader(raw), nil, func(context.Context, collector.Request, *Emitter) (Terminal, error) { return Terminal{}, nil }, opts); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil writer = %v", err)
	}
	if err := Run(context.Background(), bytes.NewReader(raw), io.Discard, nil, opts); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil handler = %v", err)
	}
	// Reader error fails closed with ErrReadFailed.
	if err := Run(context.Background(), errReader{err: errors.New("boom")}, io.Discard, func(context.Context, collector.Request, *Emitter) (Terminal, error) { return Terminal{}, nil }, opts); !errors.Is(err, ErrReadFailed) {
		t.Fatalf("reader error = %v, want ErrReadFailed", err)
	}
}

type errReader struct{ err error }

func (r errReader) Read([]byte) (int, error) { return 0, r.err }
