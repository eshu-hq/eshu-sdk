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
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

// Handler processes one structurally valid reducer-sdk/v1alpha1 request,
// streaming intents and statuses through the provided Emitter and returning the
// final Terminal envelope to close the stream.
type Handler func(context.Context, reducer.Request, *Emitter) (Terminal, error)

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

// Run reads one JSON reducer.Request from reader, enforces protocol
// reducer-sdk/v1alpha1 and the claim deadline, invokes handler with a
// thread-safe Emitter over writer (bound to the request's quotas and declared
// contract), and writes the single closing terminal frame with exact emitted
// counts.
//
// Returned errors carry typed sentinels and never echo raw input, facts, or
// handler error text. A canceled context cannot forcibly interrupt an arbitrary
// blocking reader or handler.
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
	request, err := decodeRequest(raw)
	if err != nil {
		return err
	}
	if !request.Claim.Deadline.After(time.Now()) {
		return ErrDeadlineExpired
	}
	callCtx, cancel := context.WithDeadline(ctx, request.Claim.Deadline)
	defer cancel()
	if callCtx.Err() != nil {
		return ErrCanceled
	}
	emitter, err := NewEmitter(writer, EmitterOptions{
		MaxFrameBytes: opts.MaxFrameBytes,
		Quotas:        request.Quotas,
		Contract:      &request.Contract,
	})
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

// DecodeRequest strictly decodes and validates one reducer.Request from raw
// JSON: unknown fields, trailing data, and structurally invalid requests fail
// with ErrInvalidRequest. Numbers decode as json.Number.
func DecodeRequest(raw []byte) (reducer.Request, error) {
	request, err := decodeRequest(raw)
	if err != nil {
		return reducer.Request{}, err
	}
	return *request, nil
}

func decodeRequest(raw []byte) (*reducer.Request, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var request *reducer.Request
	if decoder.Decode(&request) != nil || request == nil {
		return nil, ErrInvalidRequest
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return nil, ErrInvalidRequest
	}
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	return request, nil
}
