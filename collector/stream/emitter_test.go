// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector"
)

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }

type failFlushWriter struct {
	buf      bytes.Buffer
	flushErr error
	flushes  int
}

func (w *failFlushWriter) Write(p []byte) (int, error) { return w.buf.Write(p) }
func (w *failFlushWriter) Flush() error {
	w.flushes++
	return w.flushErr
}

func TestEmitterLifecycleBudgetFlushingAndErrors(t *testing.T) {
	t.Parallel()

	claim := testClaim()

	if _, err := NewEmitter(nil, 4096); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("NewEmitter(nil) = %v", err)
	}
	if _, err := NewEmitter(io.Discard, 0); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("NewEmitter(0) = %v", err)
	}
	if _, err := NewEmitter(io.Discard, math.MaxInt64); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("NewEmitter(MaxInt64) = %v", err)
	}

	// Nil and zero-value emitters fail safely without panicking.
	var nilEm *Emitter
	if !errors.Is(nilEm.EmitFact(collector.Fact{}), ErrInvalidOptions) ||
		!errors.Is(nilEm.EmitStatus(collector.Status{}), ErrInvalidOptions) ||
		!errors.Is(nilEm.EmitTerminal(Terminal{}), ErrInvalidOptions) ||
		nilEm.Close() != nil || nilEm.FactCount() != 0 || nilEm.StatusCount() != 0 {
		t.Fatal("nil emitter did not behave safely")
	}
	var zeroEm Emitter
	if !errors.Is(zeroEm.EmitFact(collector.Fact{}), ErrInvalidOptions) ||
		!errors.Is(zeroEm.EmitStatus(collector.Status{Class: collector.StatusProgress}), ErrInvalidOptions) ||
		!errors.Is(zeroEm.EmitTerminal(testTerminal(claim, collector.ResultUnchanged)), ErrInvalidOptions) {
		t.Fatal("zero emitter did not reject invalid options")
	}

	// Buffered writer is flushed immediately on every emit.
	var rawBuf bytes.Buffer
	bw := bufio.NewWriter(&rawBuf)
	em, err := NewEmitter(bw, DefaultMaxFrameBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := em.EmitFact(testFact(claim, "k1", nil)); err != nil {
		t.Fatal(err)
	}
	if rawBuf.Len() == 0 {
		t.Fatal("EmitFact did not flush bufio.Writer immediately")
	}
	// Exact count mismatch fails closed on EmitTerminal; explicit matching count succeeds.
	badTerm := testTerminal(claim, collector.ResultComplete)
	badTerm.FactCount = 99
	if err := em.EmitTerminal(badTerm); !errors.Is(err, ErrCountMismatch) {
		t.Fatalf("mismatched fact_count error = %v, want ErrCountMismatch", err)
	}
	badTerm.FactCount = 1
	badTerm.StatusCount = 5
	if err := em.EmitTerminal(badTerm); !errors.Is(err, ErrCountMismatch) {
		t.Fatalf("mismatched status_count error = %v, want ErrCountMismatch", err)
	}
	badTerm.FactCount = -1
	badTerm.StatusCount = 0
	if err := em.EmitTerminal(badTerm); !errors.Is(err, ErrInvalidTerminal) {
		t.Fatalf("negative fact_count error = %v, want ErrInvalidTerminal", err)
	}
	invalidProtoTerm := testTerminal(claim, collector.ResultComplete)
	invalidProtoTerm.ProtocolVersion = collector.ProtocolVersionV1Alpha3
	if err := em.EmitTerminal(invalidProtoTerm); !errors.Is(err, ErrInvalidTerminal) {
		t.Fatalf("invalid terminal protocol error = %v, want ErrInvalidTerminal", err)
	}
	goodTerm := testTerminal(claim, collector.ResultComplete)
	goodTerm.FactCount = 1
	if err := em.EmitTerminal(goodTerm); err != nil {
		t.Fatalf("EmitTerminal() = %v", err)
	}
	// Refuses calls after Terminal / Close.
	if err := em.EmitFact(testFact(claim, "k2", nil)); !errors.Is(err, ErrEmitterClosed) {
		t.Fatalf("EmitFact after terminal = %v, want ErrEmitterClosed", err)
	}
	if err := em.EmitStatus(collector.Status{Class: collector.StatusProgress}); !errors.Is(err, ErrEmitterClosed) {
		t.Fatalf("EmitStatus after terminal = %v, want ErrEmitterClosed", err)
	}
	if err := em.EmitTerminal(goodTerm); !errors.Is(err, ErrEmitterClosed) {
		t.Fatalf("EmitTerminal twice = %v, want ErrEmitterClosed", err)
	}
	if err := em.Close(); err != nil {
		t.Fatalf("Close() idempotent = %v", err)
	}

	// Exact frame byte boundary (including trailing newline) and unserializable payload.
	f := testFact(claim, "k-exact", nil)
	exactWire, err := json.Marshal(Frame{Type: FrameFact, Sequence: 1, Fact: &f})
	if err != nil {
		t.Fatal(err)
	}
	exactLen := int64(len(exactWire) + 1) // + '\n'
	emExact, err := NewEmitter(io.Discard, exactLen)
	if err != nil {
		t.Fatal(err)
	}
	if err := emExact.EmitFact(f); err != nil {
		t.Fatalf("exact frame budget failed: %v", err)
	}
	emSmall, err := NewEmitter(io.Discard, exactLen-1)
	if err != nil {
		t.Fatal(err)
	}
	if err := emSmall.EmitFact(f); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("frame 1 byte over limit = %v, want ErrFrameTooLarge", err)
	}
	if err := emExact.EmitFact(testFact(claim, "bad", map[string]any{"ch": make(chan int)})); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("unserializable fact = %v, want ErrInvalidFrame", err)
	}
	if err := emExact.EmitStatus(collector.Status{Class: collector.StatusClass("bogus")}); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("invalid status = %v, want ErrInvalidFrame", err)
	}

	// Short write and flush failure close emitter and return ErrWriteFailed.
	emShort, _ := NewEmitter(shortWriter{}, DefaultMaxFrameBytes)
	if err := emShort.EmitFact(f); !errors.Is(err, ErrWriteFailed) {
		t.Fatalf("short write = %v, want ErrWriteFailed", err)
	}
	if err := emShort.EmitFact(f); !errors.Is(err, ErrEmitterClosed) {
		t.Fatalf("emit after write failure = %v, want ErrEmitterClosed", err)
	}
	ffw := &failFlushWriter{flushErr: errors.New("flush boom")}
	emFlush, _ := NewEmitter(ffw, DefaultMaxFrameBytes)
	if err := emFlush.EmitStatus(collector.Status{Class: collector.StatusProgress}); !errors.Is(err, ErrWriteFailed) {
		t.Fatalf("flush error = %v, want ErrWriteFailed", err)
	}
	if ffw.flushes != 1 {
		t.Fatalf("flushes = %d, want 1", ffw.flushes)
	}
}
