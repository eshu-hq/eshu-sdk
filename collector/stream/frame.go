// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// FrameType discriminates one NDJSON frame on the collector-sdk/v1alpha4 wire.
type FrameType string

const (
	// FrameFact carries one collector.Fact record.
	FrameFact FrameType = "fact"
	// FrameStatus carries one collector.Status record.
	FrameStatus FrameType = "status"
	// FrameTerminal carries the single closing Terminal record.
	FrameTerminal FrameType = "terminal"
)

const (
	// DefaultMaxRequestBytes is a recommended default stdin request byte budget (1 MiB).
	DefaultMaxRequestBytes int64 = 1 << 20
	// DefaultMaxFrameBytes is a recommended default per-frame NDJSON byte budget (4 MiB).
	DefaultMaxFrameBytes int64 = 4 << 20
	// MaxTerminalMetadataBytes bounds the serialized JSON size of Terminal.Metadata (1 MiB).
	MaxTerminalMetadataBytes int64 = 1 << 20
)

// Sentinel errors returned by Run, Emitter, Read, Frame.Validate, and Terminal.Validate.
var (
	// ErrInvalidOptions reports missing arguments or invalid byte budgets.
	ErrInvalidOptions = errors.New("stream options invalid")
	// ErrCanceled reports context cancellation before or during streaming.
	ErrCanceled = errors.New("stream canceled")
	// ErrRequestTooLarge reports a stdin request exceeding MaxRequestBytes.
	ErrRequestTooLarge = errors.New("stream request limit exceeded")
	// ErrInvalidRequest reports a malformed, non-v1alpha4, or structurally invalid request.
	ErrInvalidRequest = errors.New("stream request invalid")
	// ErrDeadlineExpired reports a request whose claim deadline is not in the future.
	ErrDeadlineExpired = errors.New("stream deadline expired")
	// ErrHandlerFailed reports a non-nil error returned by the collector handler.
	ErrHandlerFailed = errors.New("stream handler failed")
	// ErrEmitterClosed reports an emit attempted after Close or EmitTerminal.
	ErrEmitterClosed = errors.New("stream emitter closed")
	// ErrFrameTooLarge reports an encoded or incoming frame exceeding MaxFrameBytes.
	ErrFrameTooLarge = errors.New("stream frame limit exceeded")
	// ErrInvalidFrame reports a malformed, unknown-type, or structurally invalid frame.
	ErrInvalidFrame = errors.New("stream frame invalid")
	// ErrInvalidTerminal reports a structurally invalid Terminal payload.
	ErrInvalidTerminal = errors.New("stream terminal invalid")
	// ErrSequenceMismatch reports a non-monotonic, skipped, or reordered frame sequence.
	ErrSequenceMismatch = errors.New("stream sequence mismatch")
	// ErrMissingTerminal reports EOF before a terminal frame was received.
	ErrMissingTerminal = errors.New("stream missing terminal frame")
	// ErrTrailingFrame reports unexpected data after the closing terminal frame.
	ErrTrailingFrame = errors.New("stream trailing data after terminal frame")
	// ErrCountMismatch reports a disagreement between emitted and declared frame counts.
	ErrCountMismatch = errors.New("stream frame count mismatch")
	// ErrClaimMismatch reports a terminal claim that disagrees with the expected request claim.
	ErrClaimMismatch = errors.New("stream claim mismatch")
	// ErrWriteFailed reports an underlying writer or flush failure.
	ErrWriteFailed = errors.New("stream write failed")
	// ErrReadFailed reports an underlying reader failure.
	ErrReadFailed = errors.New("stream read failed")
)

// Frame is one NDJSON line emitted on stdout by a collector-sdk/v1alpha4 collector.
type Frame struct {
	// Type discriminates which payload field is populated.
	Type FrameType `json:"type"`
	// Sequence is a strictly monotonic 1-based frame counter.
	Sequence int `json:"seq"`
	// Fact is required iff Type == FrameFact.
	Fact *collector.Fact `json:"fact,omitempty"`
	// Status is required iff Type == FrameStatus.
	Status *collector.Status `json:"status,omitempty"`
	// Terminal is required iff Type == FrameTerminal.
	Terminal *Terminal `json:"terminal,omitempty"`
}

// Terminal is the single closing record of a collector-sdk/v1alpha4 stream.
type Terminal struct {
	ProtocolVersion string                `json:"protocol_version"`
	State           collector.ResultState `json:"state"`
	Claim           collector.Claim       `json:"claim"`
	Generation      collector.Generation  `json:"generation"`
	// FactCount is the exact number of fact frames emitted before this terminal frame.
	FactCount int `json:"fact_count"`
	// StatusCount is the exact number of status frames emitted before this terminal frame.
	StatusCount int `json:"status_count"`
	// Metadata carries optional bounded, share-safe terminal metadata (for example
	// resolved delta paths, preparse decision, fallback reason, or summary metrics).
	Metadata map[string]any `json:"metadata,omitempty"`
	// Telemetry carries optional bounded metric deltas captured in-process
	// during the collector invocation for host-side cumulative replay.
	Telemetry *collector.Telemetry `json:"telemetry,omitempty"`

	// missingCounts names the required count keys that were absent or null in
	// the decoded JSON. It stays empty for a Go-constructed Terminal, whose zero
	// counts are real, and is never encoded.
	missingCounts []string
}

// terminalFields has Terminal's JSON fields and none of its methods, so
// decoding it does not recurse into Terminal.UnmarshalJSON.
type terminalFields Terminal

// UnmarshalJSON decodes a terminal payload strictly and records whether
// fact_count or status_count was absent or null. The JSON Schema requires both
// keys, and a plain int cannot tell an omitted key from an explicit 0, so
// Validate (and therefore Frame.Validate and Read) rejects a payload that
// omitted either one while still accepting an explicit 0. Unknown keys are
// rejected and numbers decode as json.Number, matching how Read decodes a
// whole frame.
func (t *Terminal) UnmarshalJSON(data []byte) error {
	var wire struct {
		terminalFields
		// These shadow the embedded fields so presence can be observed.
		FactCount   *int `json:"fact_count"`
		StatusCount *int `json:"status_count"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(&wire); err != nil {
		return err
	}
	decoded := Terminal(wire.terminalFields)
	decoded.missingCounts = nil
	if wire.FactCount == nil {
		decoded.missingCounts = append(decoded.missingCounts, "fact_count")
	} else {
		decoded.FactCount = *wire.FactCount
	}
	if wire.StatusCount == nil {
		decoded.missingCounts = append(decoded.missingCounts, "status_count")
	} else {
		decoded.StatusCount = *wire.StatusCount
	}
	*t = decoded
	return nil
}

// Validate checks frame structural invariants: positive sequence, known frame
// type, exclusive matching payload field, valid status fields on status frames,
// and valid Terminal payload on terminal frames.
func (f Frame) Validate() error {
	if f.Sequence < 1 {
		return fmt.Errorf("%w: seq must be >= 1", ErrInvalidFrame)
	}
	switch f.Type {
	case FrameFact:
		if f.Fact == nil || f.Status != nil || f.Terminal != nil {
			return fmt.Errorf("%w: fact frame requires fact and forbids status/terminal", ErrInvalidFrame)
		}
		return nil
	case FrameStatus:
		if f.Status == nil || f.Fact != nil || f.Terminal != nil {
			return fmt.Errorf("%w: status frame requires status and forbids fact/terminal", ErrInvalidFrame)
		}
		if err := validateStatusFrame(*f.Status); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFrame, err)
		}
		return nil
	case FrameTerminal:
		if f.Terminal == nil || f.Fact != nil || f.Status != nil {
			return fmt.Errorf("%w: terminal frame requires terminal and forbids fact/status", ErrInvalidFrame)
		}
		return f.Terminal.Validate()
	default:
		return fmt.Errorf("%w: unsupported frame type", ErrInvalidFrame)
	}
}

// Validate checks terminal envelope invariants: v1alpha4 protocol version,
// valid result state, valid claim and matching generation, present non-negative
// counts (a decoded payload must carry both fact_count and status_count),
// state fact allowance, and bounded share-safe metadata.
func (t Terminal) Validate() error {
	if t.ProtocolVersion != collector.ProtocolVersionV1Alpha4 {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, collector.ErrUnsupportedProtocol)
	}
	if !validResultState(t.State) {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, collector.ErrInvalidStatus)
	}
	req := collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		Claim:           t.Claim,
		Contract:        collector.Contract{ProtocolVersion: collector.ProtocolVersionV1Alpha4},
	}
	if err := req.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	if strings.TrimSpace(t.Generation.ID) == "" {
		return fmt.Errorf("%w: %w: generation.id is required", ErrInvalidTerminal, collector.ErrInvalidClaim)
	}
	if t.Generation.ObservedAt.IsZero() {
		return fmt.Errorf("%w: %w: generation.observed_at is required", ErrInvalidTerminal, collector.ErrInvalidClaim)
	}
	if t.Generation.ID != t.Claim.GenerationID {
		return fmt.Errorf("%w: %w: generation.id does not match claim generation_id", ErrInvalidTerminal, collector.ErrInvalidClaim)
	}
	if len(t.missingCounts) > 0 {
		return fmt.Errorf("%w: terminal omitted required %s", ErrInvalidTerminal, strings.Join(t.missingCounts, " and "))
	}
	if t.FactCount < 0 {
		return fmt.Errorf("%w: fact_count must be >= 0", ErrInvalidTerminal)
	}
	if t.StatusCount < 0 {
		return fmt.Errorf("%w: status_count must be >= 0", ErrInvalidTerminal)
	}
	switch t.State {
	case collector.ResultUnchanged, collector.ResultRetryable, collector.ResultTerminal:
		if t.FactCount > 0 {
			return fmt.Errorf("%w: %w: %s terminal must not include facts", ErrInvalidTerminal, collector.ErrInvalidStatus, t.State)
		}
	}
	if err := validateMetadata(t.Metadata); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	if err := t.Telemetry.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	return nil
}

func validateStatusFrame(status collector.Status) error {
	switch status.Class {
	case collector.StatusProgress, collector.StatusWarning, collector.StatusFailure, collector.StatusComplete:
	default:
		return fmt.Errorf("%w: unsupported status class", collector.ErrInvalidStatus)
	}
	if status.Class == collector.StatusFailure && strings.TrimSpace(status.FailureClass) == "" {
		return fmt.Errorf("%w: status.failure_class is required for failure status", collector.ErrInvalidStatus)
	}
	if status.RetryAfterSeconds < 0 || status.WarningCount < 0 || status.FactCount < 0 || status.SourceLatencyMS < 0 {
		return fmt.Errorf("%w: status counts and latency must be >= 0", collector.ErrInvalidStatus)
	}
	return nil
}

// statusTracker summarizes emitted or received status frames in O(1) memory so
// Emitter.EmitTerminal and Read can enforce the same result-state status rules
// as collector.Validator without buffering every status.
type statusTracker struct {
	hasFailure          bool
	hasZeroRetryFailure bool
	hasPartialOrWarning bool
}

func (s *statusTracker) observe(status collector.Status) {
	if status.Class == collector.StatusFailure {
		s.hasFailure = true
		if status.RetryAfterSeconds == 0 {
			s.hasZeroRetryFailure = true
		}
	}
	if status.Partial || status.Class == collector.StatusWarning {
		s.hasPartialOrWarning = true
	}
}

func (s statusTracker) validateForState(state collector.ResultState) error {
	switch state {
	case collector.ResultRetryable:
		if s.hasZeroRetryFailure {
			return fmt.Errorf("%w: %w: retryable failure status requires retry_after_seconds", ErrInvalidTerminal, collector.ErrInvalidStatus)
		}
		if !s.hasFailure {
			return fmt.Errorf("%w: %w: retryable result requires a failure status", ErrInvalidTerminal, collector.ErrInvalidStatus)
		}
	case collector.ResultTerminal:
		if !s.hasFailure {
			return fmt.Errorf("%w: %w: terminal result requires a failure status", ErrInvalidTerminal, collector.ErrInvalidStatus)
		}
	case collector.ResultPartial:
		if !s.hasPartialOrWarning {
			return fmt.Errorf("%w: %w: partial result requires a partial or warning status", ErrInvalidTerminal, collector.ErrInvalidStatus)
		}
	}
	return nil
}

func claimsEqual(a, b collector.Claim) bool {
	return a.ComponentID == b.ComponentID &&
		a.InstanceID == b.InstanceID &&
		a.CollectorKind == b.CollectorKind &&
		a.SourceSystem == b.SourceSystem &&
		a.Scope == b.Scope &&
		a.SourceRunID == b.SourceRunID &&
		a.GenerationID == b.GenerationID &&
		a.WorkItemID == b.WorkItemID &&
		a.FencingToken == b.FencingToken &&
		a.Attempt == b.Attempt &&
		a.Deadline.Equal(b.Deadline) &&
		a.ConfigHandle == b.ConfigHandle &&
		slices.Equal(a.ScopeQueries, b.ScopeQueries) &&
		slices.Equal(a.ScopeCVEIDs, b.ScopeCVEIDs)
}

func validResultState(state collector.ResultState) bool {
	switch state {
	case collector.ResultComplete,
		collector.ResultUnchanged,
		collector.ResultPartial,
		collector.ResultRetryable,
		collector.ResultTerminal:
		return true
	default:
		return false
	}
}

func validateMetadata(metadata map[string]any) error {
	if len(metadata) == 0 {
		return nil
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("%w: metadata must be JSON serializable", collector.ErrInvalidPayload)
	}
	if int64(len(raw)) > MaxTerminalMetadataBytes {
		return fmt.Errorf("%w: metadata exceeds %d bytes", collector.ErrInvalidPayload, MaxTerminalMetadataBytes)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return fmt.Errorf("%w: metadata JSON is invalid", collector.ErrInvalidPayload)
	}
	return collector.ValidateShareSafeKeys(decoded)
}
