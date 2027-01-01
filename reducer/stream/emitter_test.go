// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

type failingWriter struct{ short bool }

func (w failingWriter) Write(p []byte) (int, error) {
	if w.short {
		return len(p) - 1, nil
	}
	return 0, errors.New("disk full")
}

type flushFailWriter struct{ bytes.Buffer }

func (*flushFailWriter) Flush() error { return errors.New("flush failed") }

func TestNewEmitterOptions(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	for name, opts := range map[string]EmitterOptions{
		"no frame budget": {Quotas: testQuotas()},
		"max int64":       {MaxFrameBytes: math.MaxInt64, Quotas: testQuotas()},
		"zero quotas":     {MaxFrameBytes: 1024},
	} {
		if _, err := NewEmitter(&buf, opts); !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("%s: err = %v, want ErrInvalidOptions", name, err)
		}
	}
	if _, err := NewEmitter(nil, EmitterOptions{MaxFrameBytes: 1024, Quotas: testQuotas()}); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("nil writer: %v", err)
	}
}

func TestEmitterWritesSequencedFrames(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e := newTestEmitter(t, &buf)
	if err := e.EmitNode(testNode("n1")); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitEdge(testEdge("e1")); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitFinding(testFinding("f1")); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitStatus(reducer.Status{Class: reducer.StatusProgress}); err != nil {
		t.Fatal(err)
	}
	if e.IntentCount() != 3 || e.StatusCount() != 1 {
		t.Fatalf("counts = %d/%d, want 3/1", e.IntentCount(), e.StatusCount())
	}
	if err := e.EmitTerminal(testTerminal(reducer.StateComplete)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("lines = %d, want 5", len(lines))
	}
	for i, want := range []string{
		`"type":"node_intent","seq":1`, `"type":"edge_intent","seq":2`,
		`"type":"finding_intent","seq":3`, `"type":"status","seq":4`, `"type":"terminal","seq":5`,
	} {
		if !strings.Contains(lines[i], want) {
			t.Errorf("line %d = %s, want %s", i, lines[i], want)
		}
	}
	if !strings.Contains(lines[4], `"intent_count":3`) || !strings.Contains(lines[4], `"status_count":1`) {
		t.Errorf("terminal counts not stamped: %s", lines[4])
	}
}

func TestEmitterRejectsBadIntentsWithoutWriting(t *testing.T) {
	t.Parallel()
	bad := testNode("bad")
	bad.Confidence = 2
	undeclared := testNode("u")
	undeclared.Label = "Database"
	unserializable := testNode("nan")
	unserializable.Properties = map[string]any{"f": math.NaN()}
	unsafe := testNode("unsafe")
	unsafe.Properties = map[string]any{"cypher": "x"}
	tests := []struct {
		name string
		in   reducer.Intent
		want error
	}{
		{"invalid", bad, reducer.ErrInvalidIntent},
		{"undeclared", undeclared, reducer.ErrUndeclaredSurface},
		{"unserializable", unserializable, reducer.ErrInvalidIntent},
		{"query key", unsafe, reducer.ErrUnsafeContent},
		{"nil", nil, ErrInvalidFrame},
	}
	for _, tt := range tests {
		var buf bytes.Buffer
		e := newTestEmitter(t, &buf)
		if err := e.Emit(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
		if buf.Len() != 0 || e.IntentCount() != 0 {
			t.Errorf("%s: a rejected intent must write nothing", tt.name)
		}
		if err := e.EmitNode(testNode("after")); err != nil {
			t.Errorf("%s: emitter must stay open after a rejected intent: %v", tt.name, err)
		}
	}
}

func TestEmitterDuplicateKeyAndQuota(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	contract := testContract()
	e, err := NewEmitter(&buf, EmitterOptions{
		MaxFrameBytes: DefaultMaxFrameBytes,
		Quotas:        reducer.Quotas{MaxFactsPerGeneration: 1, MaxIntentsPerClaim: 2, MaxBytesPerIntent: 4096},
		Contract:      &contract,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.EmitNode(testNode("k")); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitNode(testNode("k")); !errors.Is(err, reducer.ErrDuplicateIdempotencyKey) {
		t.Fatalf("duplicate key: %v", err)
	}
	if err := e.EmitNode(testNode("k2")); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitNode(testNode("k3")); !errors.Is(err, reducer.ErrQuotaExceeded) {
		t.Fatalf("over max_intents_per_claim: %v", err)
	}
}

func TestEmitterFrameTooLargeDoesNotConsumeSlot(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e, err := NewEmitter(&buf, EmitterOptions{MaxFrameBytes: 400, Quotas: testQuotas()})
	if err != nil {
		t.Fatal(err)
	}
	big := testNode("big")
	big.Properties = map[string]any{"note": strings.Repeat("a", 600)}
	if err := e.EmitNode(big); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("oversize frame: %v", err)
	}
	if e.IntentCount() != 0 {
		t.Fatal("an oversize frame must not consume an intent slot or key")
	}
	if err := e.EmitNode(testNode("big")); err != nil {
		t.Fatalf("the same key must still be usable: %v", err)
	}
}

func TestEmitterTerminalRules(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e := newTestEmitter(t, &buf)
	if err := e.EmitNode(testNode("n1")); err != nil {
		t.Fatal(err)
	}
	mismatch := testTerminal(reducer.StateComplete)
	mismatch.IntentCount = 5
	if err := e.EmitTerminal(mismatch); !errors.Is(err, ErrCountMismatch) {
		t.Fatalf("intent mismatch: %v", err)
	}
	mismatch.IntentCount = 1
	mismatch.StatusCount = 4
	if err := e.EmitTerminal(mismatch); !errors.Is(err, ErrCountMismatch) {
		t.Fatalf("status mismatch: %v", err)
	}
	negative := testTerminal(reducer.StateComplete)
	negative.IntentCount = -1
	if err := e.EmitTerminal(negative); !errors.Is(err, ErrInvalidTerminal) {
		t.Fatalf("negative: %v", err)
	}
	retry := testTerminal(reducer.StateRetryable)
	if err := e.EmitTerminal(retry); !errors.Is(err, ErrInvalidTerminal) {
		t.Fatalf("retryable with intents must fail: %v", err)
	}
	if err := e.EmitTerminal(testTerminal(reducer.StateComplete)); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"node after terminal":     e.EmitNode(testNode("late")),
		"status after terminal":   e.EmitStatus(reducer.Status{Class: reducer.StatusProgress}),
		"terminal after terminal": e.EmitTerminal(testTerminal(reducer.StateComplete)),
	} {
		if !errors.Is(err, ErrEmitterClosed) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestEmitterRetryableNeedsFailureStatus(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e := newTestEmitter(t, &buf)
	if err := e.EmitTerminal(testTerminal(reducer.StateRetryable)); !errors.Is(err, reducer.ErrInvalidStatus) {
		t.Fatalf("retryable without failure: %v", err)
	}
	if err := e.EmitStatus(reducer.Status{Class: reducer.StatusFailure, FailureClass: "source_down", RetryAfterSeconds: 30}); err != nil {
		t.Fatal(err)
	}
	if err := e.EmitTerminal(testTerminal(reducer.StateRetryable)); err != nil {
		t.Fatalf("retryable with failure status: %v", err)
	}
}

func TestEmitterStatusValidation(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e := newTestEmitter(t, &buf)
	if err := e.EmitStatus(reducer.Status{Class: "bogus"}); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("bad status: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatal("a rejected status must write nothing")
	}
}

func TestEmitterWriteFailuresCloseTheEmitter(t *testing.T) {
	t.Parallel()
	contract := testContract()
	opts := EmitterOptions{MaxFrameBytes: DefaultMaxFrameBytes, Quotas: testQuotas(), Contract: &contract}
	for name, w := range map[string]interface {
		Write([]byte) (int, error)
	}{
		"error":       failingWriter{},
		"short":       failingWriter{short: true},
		"flush error": &flushFailWriter{},
	} {
		e, err := NewEmitter(w, opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.EmitNode(testNode("n")); !errors.Is(err, ErrWriteFailed) {
			t.Errorf("%s: %v", name, err)
		}
		if err := e.EmitNode(testNode("m")); !errors.Is(err, ErrEmitterClosed) {
			t.Errorf("%s: emitter must be closed after a write failure: %v", name, err)
		}
	}
}

func TestEmitterNilReceiver(t *testing.T) {
	t.Parallel()
	var e *Emitter
	if !errors.Is(e.Emit(testNode("n")), ErrInvalidOptions) ||
		!errors.Is(e.EmitStatus(reducer.Status{Class: reducer.StatusProgress}), ErrInvalidOptions) ||
		!errors.Is(e.EmitTerminal(Terminal{}), ErrInvalidOptions) {
		t.Fatal("nil emitter must return ErrInvalidOptions")
	}
	if e.Close() != nil || e.IntentCount() != 0 || e.StatusCount() != 0 {
		t.Fatal("nil emitter accessors must be zero-valued")
	}
}

func TestEmitterConcurrentEmitIsSequenced(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	e := newTestEmitter(t, &buf)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := e.EmitNode(testNode("k" + string(rune('a'+i)))); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if err := e.EmitTerminal(testTerminal(reducer.StateComplete)); err != nil {
		t.Fatal(err)
	}
	term, err := Read(t.Context(), &buf, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
	if err != nil || term.IntentCount != 20 {
		t.Fatalf("concurrent stream must re-read cleanly: %v %+v", err, term)
	}
}
