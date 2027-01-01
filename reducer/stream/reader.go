// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

const maxReadBufferBytes = 64 << 10

// ReadOptions sets explicit byte budgets and optional request binding for Read.
type ReadOptions struct {
	// MaxFrameBytes bounds each NDJSON line read from stdout (including its
	// trailing newline). Must be positive and less than math.MaxInt64.
	MaxFrameBytes int64
	// ExpectedClaim optionally binds the closing Terminal.Claim to the
	// host-issued Claim. When non-nil, Read rejects any terminal whose claim
	// disagrees with ErrClaimMismatch.
	ExpectedClaim *reducer.Claim
	// Quotas, when non-nil, enforces the intent-count and per-intent byte
	// quotas on every intent frame as it arrives.
	Quotas *reducer.Quotas
	// Contract, when non-nil, enforces the declared graph surface on every
	// intent frame as it arrives.
	Contract *reducer.Contract
}

// IntentFunc handles one streamed intent immediately as it arrives, after it
// passed structural, quota, surface, and idempotency checks.
type IntentFunc func(reducer.Intent) error

// StatusFunc handles one streamed status frame immediately as it arrives.
type StatusFunc func(reducer.Status) error

// Read consumes reducer-sdk/v1alpha1 NDJSON frames incrementally from reader.
//
// Each line is bounded by opts.MaxFrameBytes without buffering the full stream
// in memory. Read verifies strict 1-based monotonic sequence numbers, runs
// every intent through reducer.Guard (so duplicate idempotency keys and any
// configured quota or surface breach fail closed), invokes onIntent and
// onStatus immediately as frames arrive (nil callbacks are no-ops while counts
// and framing remain enforced), validates the single closing Terminal frame
// (including result-state status requirements and opts.ExpectedClaim), verifies
// exact IntentCount and StatusCount agreement, and fails closed on EOF without
// a terminal frame or any trailing data after it.
//
// A host must treat every intent delivered before Read returns an error as
// uncommitted: commit only after Read returns a complete terminal.
func Read(ctx context.Context, reader io.Reader, opts ReadOptions, onIntent IntentFunc, onStatus StatusFunc) (Terminal, error) {
	if ctx == nil || reader == nil || opts.MaxFrameBytes <= 0 || opts.MaxFrameBytes == math.MaxInt64 {
		return Terminal{}, ErrInvalidOptions
	}
	if ctx.Err() != nil {
		return Terminal{}, ErrCanceled
	}
	var quotas reducer.Quotas
	if opts.Quotas != nil {
		quotas = *opts.Quotas
	}
	guard := reducer.NewGuard(quotas, opts.Contract)
	br := bufio.NewReaderSize(reader, readBufferSize(opts.MaxFrameBytes))
	expectedSeq := 1
	statusCount := 0
	var statuses statusTracker

	for {
		if ctx.Err() != nil {
			return Terminal{}, ErrCanceled
		}
		line, hasNewline, err := readBoundedLine(br, opts.MaxFrameBytes)
		if errors.Is(err, io.EOF) {
			return Terminal{}, ErrMissingTerminal
		}
		if err != nil {
			return Terminal{}, err
		}
		frame, err := decodeFrameLine(line)
		if err != nil {
			return Terminal{}, err
		}
		if frame.Sequence != expectedSeq {
			return Terminal{}, fmt.Errorf("%w: got %d, want %d", ErrSequenceMismatch, frame.Sequence, expectedSeq)
		}
		if err := frame.Validate(); err != nil {
			return Terminal{}, err
		}
		expectedSeq++
		if ctx.Err() != nil {
			return Terminal{}, ErrCanceled
		}

		if in, ok := frame.Intent(); ok {
			if err := guard.Admit(in); err != nil {
				return Terminal{}, fmt.Errorf("frame %d: %w", frame.Sequence, err)
			}
			if onIntent != nil {
				if err := onIntent(in); err != nil {
					return Terminal{}, fmt.Errorf("intent callback: %w", err)
				}
			}
			continue
		}
		if frame.Status != nil {
			statusCount++
			statuses.observe(*frame.Status)
			if onStatus != nil {
				if err := onStatus(*frame.Status); err != nil {
					return Terminal{}, fmt.Errorf("status callback: %w", err)
				}
			}
			continue
		}
		return finishTerminal(br, hasNewline, *frame.Terminal, guard.Count(), statusCount, statuses, opts)
	}
}

func finishTerminal(br *bufio.Reader, hasNewline bool, term Terminal, intents, statusCount int, statuses statusTracker, opts ReadOptions) (Terminal, error) {
	if term.IntentCount != intents || term.StatusCount != statusCount {
		return Terminal{}, fmt.Errorf(
			"%w: declared intents=%d statuses=%d, observed intents=%d statuses=%d",
			ErrCountMismatch, term.IntentCount, term.StatusCount, intents, statusCount,
		)
	}
	if err := statuses.validateForState(term.State); err != nil {
		return Terminal{}, err
	}
	if opts.ExpectedClaim != nil && !claimsEqual(term.Claim, *opts.ExpectedClaim) {
		return Terminal{}, ErrClaimMismatch
	}
	if hasNewline {
		if _, err := br.ReadByte(); err == nil {
			return Terminal{}, ErrTrailingFrame
		} else if !errors.Is(err, io.EOF) {
			return Terminal{}, ErrReadFailed
		}
	}
	return term, nil
}

func readBufferSize(maxFrameBytes int64) int {
	if maxFrameBytes+1 < maxReadBufferBytes {
		return int(maxFrameBytes + 1)
	}
	return maxReadBufferBytes
}

// readBoundedLine reads one newline-delimited line up to maxBytes (including
// the trailing '\n') using bufio.Reader.ReadSlice so an unbounded input line
// fails closed without allocating past maxBytes.
func readBoundedLine(br *bufio.Reader, maxBytes int64) ([]byte, bool, error) {
	var line []byte
	for {
		frag, err := br.ReadSlice('\n')
		if int64(len(line))+int64(len(frag)) > maxBytes {
			return nil, false, ErrFrameTooLarge
		}
		if len(frag) > 0 {
			line = append(line, frag...)
		}
		if err == nil {
			return line, true, nil
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if errors.Is(err, io.EOF) {
			if len(line) == 0 {
				return nil, false, io.EOF
			}
			return line, false, nil
		}
		return nil, false, ErrReadFailed
	}
}

func decodeFrameLine(line []byte) (Frame, error) {
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var frame *Frame
	if err := decoder.Decode(&frame); err != nil || frame == nil {
		return Frame{}, ErrInvalidFrame
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return Frame{}, ErrInvalidFrame
	}
	return *frame, nil
}
