// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sync"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// Handler processes one structurally valid v1alpha4 request, streaming facts
// and statuses through the provided Emitter and returning the final Terminal
// envelope to close the stream.
type Handler func(context.Context, collector.Request, *Emitter) (Terminal, error)

// RunOptions sets explicit byte budgets for Run.
type RunOptions struct {
	// MaxRequestBytes bounds the incoming JSON request on stdin. Must be
	// positive and less than math.MaxInt64.
	MaxRequestBytes int64
	// MaxFrameBytes bounds each encoded NDJSON line written to stdout
	// (including its trailing newline). Must be positive and less than
	// math.MaxInt64.
	MaxFrameBytes int64
}

type flusher interface {
	Flush() error
}

// Emitter writes strictly sequenced, size-bounded NDJSON frames to a writer.
// All methods are safe for concurrent use by multiple worker goroutines.
type Emitter struct {
	mu            sync.Mutex
	writer        io.Writer
	maxFrameBytes int64
	seq           int
	factCount     int
	statusCount   int
	statuses      statusTracker
	closed        bool
}

// NewEmitter constructs a thread-safe NDJSON frame emitter bounded by maxFrameBytes.
func NewEmitter(writer io.Writer, maxFrameBytes int64) (*Emitter, error) {
	if writer == nil || maxFrameBytes <= 0 || maxFrameBytes == math.MaxInt64 {
		return nil, ErrInvalidOptions
	}
	return &Emitter{
		writer:        writer,
		maxFrameBytes: maxFrameBytes,
	}, nil
}

// EmitFact encodes and writes one fact frame as a single NDJSON line.
// It checks the per-frame byte budget before writing and refuses calls after
// Close or EmitTerminal.
func (e *Emitter) EmitFact(fact collector.Fact) error {
	if e == nil {
		return ErrInvalidOptions
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.writer == nil || e.maxFrameBytes <= 0 {
		return ErrInvalidOptions
	}
	if e.closed {
		return ErrEmitterClosed
	}
	if e.seq == math.MaxInt {
		return ErrInvalidFrame
	}
	nextSeq := e.seq + 1
	frame := Frame{
		Type:     FrameFact,
		Sequence: nextSeq,
		Fact:     &fact,
	}
	if err := e.writeFrameLocked(frame); err != nil {
		return err
	}
	e.seq = nextSeq
	e.factCount++
	return nil
}

// EmitStatus validates, encodes, and writes one status frame as a single NDJSON
// line. It checks the per-frame byte budget before writing and refuses calls
// after Close or EmitTerminal.
func (e *Emitter) EmitStatus(status collector.Status) error {
	if e == nil {
		return ErrInvalidOptions
	}
	if err := validateStatusFrame(status); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFrame, err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.writer == nil || e.maxFrameBytes <= 0 {
		return ErrInvalidOptions
	}
	if e.closed {
		return ErrEmitterClosed
	}
	if e.seq == math.MaxInt {
		return ErrInvalidFrame
	}
	nextSeq := e.seq + 1
	frame := Frame{
		Type:     FrameStatus,
		Sequence: nextSeq,
		Status:   &status,
	}
	if err := e.writeFrameLocked(frame); err != nil {
		return err
	}
	e.seq = nextSeq
	e.statusCount++
	e.statuses.observe(status)
	return nil
}

// EmitTerminal validates and writes the single closing terminal frame with the
// exact emitted fact and status counts, then permanently closes the emitter.
// If terminal.FactCount or terminal.StatusCount is zero it is stamped with the
// emitted count; a non-zero value that disagrees with the emitted count fails
// closed with ErrCountMismatch.
func (e *Emitter) EmitTerminal(terminal Terminal) error {
	if e == nil {
		return ErrInvalidOptions
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.writer == nil || e.maxFrameBytes <= 0 {
		return ErrInvalidOptions
	}
	if e.closed {
		return ErrEmitterClosed
	}
	if terminal.FactCount < 0 || terminal.StatusCount < 0 {
		return fmt.Errorf("%w: terminal counts must be >= 0", ErrInvalidTerminal)
	}
	if terminal.FactCount != 0 && terminal.FactCount != e.factCount {
		return fmt.Errorf("%w: terminal fact_count %d does not match emitted %d", ErrCountMismatch, terminal.FactCount, e.factCount)
	}
	if terminal.StatusCount != 0 && terminal.StatusCount != e.statusCount {
		return fmt.Errorf("%w: terminal status_count %d does not match emitted %d", ErrCountMismatch, terminal.StatusCount, e.statusCount)
	}
	terminal.FactCount = e.factCount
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
	nextSeq := e.seq + 1
	frame := Frame{
		Type:     FrameTerminal,
		Sequence: nextSeq,
		Terminal: &terminal,
	}
	if err := e.writeFrameLocked(frame); err != nil {
		return err
	}
	e.seq = nextSeq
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

// FactCount returns the number of fact frames successfully emitted so far.
func (e *Emitter) FactCount() int {
	if e == nil {
		return 0
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.factCount
}

// StatusCount returns the number of status frames successfully emitted so far.
func (e *Emitter) StatusCount() int {
	if e == nil {
		return 0
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusCount
}

func (e *Emitter) writeFrameLocked(frame Frame) error {
	var staged bytes.Buffer
	if err := json.NewEncoder(&staged).Encode(frame); err != nil {
		return ErrInvalidFrame
	}
	if int64(staged.Len()) > e.maxFrameBytes {
		return ErrFrameTooLarge
	}
	n, err := e.writer.Write(staged.Bytes())
	if err != nil || n != staged.Len() {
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

// Run reads one JSON collector.Request from reader, enforces protocol
// collector-sdk/v1alpha4 and the effective claim deadline, invokes handler with
// a thread-safe Emitter over writer, and writes the single closing terminal
// frame with exact emitted counts.
//
// Returned errors carry typed sentinels and never echo raw input, config, or
// provider error text. A canceled context cannot forcibly interrupt an
// arbitrary blocking reader or handler.
func Run(ctx context.Context, reader io.Reader, writer io.Writer, handler Handler, opts RunOptions) error {
	if ctx == nil || reader == nil || writer == nil || handler == nil ||
		opts.MaxRequestBytes <= 0 || opts.MaxRequestBytes == math.MaxInt64 ||
		opts.MaxFrameBytes <= 0 || opts.MaxFrameBytes == math.MaxInt64 {
		return ErrInvalidOptions
	}
	if ctx.Err() != nil {
		return ErrCanceled
	}
	raw, err := io.ReadAll(io.LimitReader(reader, opts.MaxRequestBytes+1))
	if err != nil {
		return ErrReadFailed
	}
	if int64(len(raw)) > opts.MaxRequestBytes {
		return ErrRequestTooLarge
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var request *collector.Request
	if decoder.Decode(&request) != nil || request == nil {
		return ErrInvalidRequest
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return ErrInvalidRequest
	}
	if request.Validate() != nil {
		return ErrInvalidRequest
	}
	if request.ProtocolVersion != collector.ProtocolVersionV1Alpha4 {
		return fmt.Errorf("%w: %w", ErrInvalidRequest, collector.ErrUnsupportedProtocol)
	}
	if !request.Claim.Deadline.After(time.Now()) {
		return ErrDeadlineExpired
	}
	callCtx, cancel := context.WithDeadline(ctx, request.Claim.Deadline)
	defer cancel()
	if callCtx.Err() != nil {
		return ErrCanceled
	}
	emitter, err := NewEmitter(writer, opts.MaxFrameBytes)
	if err != nil {
		return err
	}
	defer func() { _ = emitter.Close() }()

	terminal, err := handler(callCtx, *request, emitter)
	if err != nil {
		_ = emitter.Close()
		return ErrHandlerFailed
	}
	if callCtx.Err() != nil {
		_ = emitter.Close()
		return ErrCanceled
	}
	if !claimsEqual(terminal.Claim, request.Claim) {
		_ = emitter.Close()
		return ErrClaimMismatch
	}
	return emitter.EmitTerminal(terminal)
}
