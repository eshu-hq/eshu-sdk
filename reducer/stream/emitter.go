// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sync"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

type flusher interface {
	Flush() error
}

// EmitterOptions bounds one Emitter.
type EmitterOptions struct {
	// MaxFrameBytes bounds each encoded NDJSON line (including its trailing
	// newline). Must be positive and less than math.MaxInt64.
	MaxFrameBytes int64
	// Quotas are the request quotas. Every field must be positive: an emitter
	// without a count and size bound would let a plugin exceed its grant.
	Quotas reducer.Quotas
	// Contract, when non-nil, is the declared graph surface every intent must
	// stay inside. Run always sets it from the request.
	Contract *reducer.Contract
}

// Emitter writes strictly sequenced, size-bounded NDJSON frames to a writer.
// Every intent passes reducer.Guard first, so an invalid, over-quota,
// undeclared, or duplicate-key intent never reaches stdout. All methods are
// safe for concurrent use by multiple worker goroutines.
type Emitter struct {
	mu            sync.Mutex
	writer        io.Writer
	maxFrameBytes int64
	guard         *reducer.Guard
	seq           int
	statusCount   int
	statuses      statusTracker
	closed        bool
}

// NewEmitter constructs a thread-safe NDJSON frame emitter.
func NewEmitter(writer io.Writer, opts EmitterOptions) (*Emitter, error) {
	if writer == nil || opts.MaxFrameBytes <= 0 || opts.MaxFrameBytes == math.MaxInt64 ||
		opts.Quotas.Validate() != nil {
		return nil, ErrInvalidOptions
	}
	return &Emitter{
		writer:        writer,
		maxFrameBytes: opts.MaxFrameBytes,
		guard:         reducer.NewGuard(opts.Quotas, opts.Contract),
	}, nil
}

// EmitNode encodes and writes one node intent frame.
func (e *Emitter) EmitNode(intent reducer.NodeIntent) error { return e.Emit(intent) }

// EmitEdge encodes and writes one edge intent frame.
func (e *Emitter) EmitEdge(intent reducer.EdgeIntent) error { return e.Emit(intent) }

// EmitFinding encodes and writes one finding intent frame.
func (e *Emitter) EmitFinding(intent reducer.FindingIntent) error { return e.Emit(intent) }

// Emit admits one intent through the quota, surface, and idempotency rules and
// writes it as a single NDJSON line. It refuses calls after Close or
// EmitTerminal. A rejected intent writes nothing and leaves the emitter open.
func (e *Emitter) Emit(intent reducer.Intent) error {
	if e == nil {
		return ErrInvalidOptions
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrEmitterClosed
	}
	if e.seq == math.MaxInt {
		return ErrInvalidFrame
	}
	frame := Frame{Sequence: e.seq + 1}
	switch typed := intent.(type) {
	case reducer.NodeIntent:
		frame.Type, frame.NodeIntent = FrameNodeIntent, &typed
	case reducer.EdgeIntent:
		frame.Type, frame.EdgeIntent = FrameEdgeIntent, &typed
	case reducer.FindingIntent:
		frame.Type, frame.FindingIntent = FrameFindingIntent, &typed
	default:
		return fmt.Errorf("%w: unsupported intent type", ErrInvalidFrame)
	}
	staged, err := e.encodeFrame(frame)
	if err != nil {
		if verr := intent.Validate(); verr != nil {
			return verr
		}
		return err
	}
	if err := e.guard.Admit(intent); err != nil {
		return err
	}
	if err := e.writeStagedLocked(staged); err != nil {
		return err
	}
	e.seq = frame.Sequence
	return nil
}

// EmitStatus validates, encodes, and writes one status frame. It refuses calls
// after Close or EmitTerminal.
func (e *Emitter) EmitStatus(status reducer.Status) error {
	if e == nil {
		return ErrInvalidOptions
	}
	if err := status.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFrame, err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrEmitterClosed
	}
	if e.seq == math.MaxInt {
		return ErrInvalidFrame
	}
	frame := Frame{Type: FrameStatus, Sequence: e.seq + 1, Status: &status}
	if err := e.writeFrameLocked(frame); err != nil {
		return err
	}
	e.seq = frame.Sequence
	e.statusCount++
	e.statuses.observe(status)
	return nil
}

// EmitTerminal validates and writes the single closing terminal frame with the
// exact emitted intent and status counts, then permanently closes the emitter.
// A zero IntentCount or StatusCount is stamped with the emitted count; a
// non-zero value that disagrees with the emitted count fails closed with
// ErrCountMismatch.
func (e *Emitter) EmitTerminal(terminal Terminal) error {
	if e == nil {
		return ErrInvalidOptions
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrEmitterClosed
	}
	if terminal.IntentCount < 0 || terminal.StatusCount < 0 {
		return fmt.Errorf("%w: terminal counts must be >= 0", ErrInvalidTerminal)
	}
	if terminal.IntentCount != 0 && terminal.IntentCount != e.guard.Count() {
		return fmt.Errorf("%w: terminal intent_count %d does not match emitted %d",
			ErrCountMismatch, terminal.IntentCount, e.guard.Count())
	}
	if terminal.StatusCount != 0 && terminal.StatusCount != e.statusCount {
		return fmt.Errorf("%w: terminal status_count %d does not match emitted %d",
			ErrCountMismatch, terminal.StatusCount, e.statusCount)
	}
	terminal.IntentCount = e.guard.Count()
	terminal.StatusCount = e.statusCount
	if err := terminal.Validate(); err != nil {
		return err
	}
	if err := e.statuses.validateForState(terminal.State); err != nil {
		return err
	}
	if e.seq == math.MaxInt {
		return ErrInvalidFrame
	}
	frame := Frame{Type: FrameTerminal, Sequence: e.seq + 1, Terminal: &terminal}
	if err := e.writeFrameLocked(frame); err != nil {
		return err
	}
	e.seq = frame.Sequence
	e.closed = true
	return nil
}

// Close prevents any further frame writes through this Emitter. It does not
// close the underlying io.Writer.
func (e *Emitter) Close() error {
	if e == nil {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	return nil
}

// IntentCount returns the number of intent frames successfully admitted.
func (e *Emitter) IntentCount() int {
	if e == nil {
		return 0
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.guard.Count()
}

// StatusCount returns the number of status frames successfully emitted.
func (e *Emitter) StatusCount() int {
	if e == nil {
		return 0
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusCount
}

// encodeFrame stages one frame and checks its byte budget before anything is
// admitted or written, so an oversized frame never consumes an intent slot.
func (e *Emitter) encodeFrame(frame Frame) ([]byte, error) {
	var staged bytes.Buffer
	if err := json.NewEncoder(&staged).Encode(frame); err != nil {
		return nil, ErrInvalidFrame
	}
	if int64(staged.Len()) > e.maxFrameBytes {
		return nil, ErrFrameTooLarge
	}
	return staged.Bytes(), nil
}

func (e *Emitter) writeFrameLocked(frame Frame) error {
	staged, err := e.encodeFrame(frame)
	if err != nil {
		return err
	}
	return e.writeStagedLocked(staged)
}

func (e *Emitter) writeStagedLocked(staged []byte) error {
	n, err := e.writer.Write(staged)
	if err != nil || n != len(staged) {
		e.closed = true
		return ErrWriteFailed
	}
	if f, ok := e.writer.(flusher); ok {
		if err := f.Flush(); err != nil {
			e.closed = true
			return ErrWriteFailed
		}
	}
	return nil
}
