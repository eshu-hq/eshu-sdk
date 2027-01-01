// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

// FrameType discriminates one NDJSON frame on the reducer-sdk/v1alpha1 wire.
type FrameType string

const (
	// FrameNodeIntent carries one reducer.NodeIntent.
	FrameNodeIntent FrameType = "node_intent"
	// FrameEdgeIntent carries one reducer.EdgeIntent.
	FrameEdgeIntent FrameType = "edge_intent"
	// FrameFindingIntent carries one reducer.FindingIntent.
	FrameFindingIntent FrameType = "finding_intent"
	// FrameStatus carries one reducer.Status record.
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

// Sentinel errors returned by Run, Emitter, Read, Frame.Validate, and
// Terminal.Validate. Intent, quota, and surface failures wrap the sentinels in
// package reducer, so errors.Is sees both.
var (
	// ErrInvalidOptions reports missing arguments or invalid byte budgets.
	ErrInvalidOptions = errors.New("stream options invalid")
	// ErrCanceled reports context cancellation before or during streaming.
	ErrCanceled = errors.New("stream canceled")
	// ErrRequestTooLarge reports a stdin request exceeding MaxRequestBytes.
	ErrRequestTooLarge = errors.New("stream request limit exceeded")
	// ErrInvalidRequest reports a malformed or structurally invalid request.
	ErrInvalidRequest = errors.New("stream request invalid")
	// ErrDeadlineExpired reports a request whose claim deadline is not in the future.
	ErrDeadlineExpired = errors.New("stream deadline expired")
	// ErrHandlerFailed reports a non-nil error returned by the reducer handler.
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

// Frame is one NDJSON line emitted on stdout by a reducer-sdk/v1alpha1 plugin.
type Frame struct {
	// Type discriminates which payload field is populated.
	Type FrameType `json:"type"`
	// Sequence is a strictly monotonic 1-based frame counter.
	Sequence int `json:"seq"`
	// NodeIntent is required iff Type == FrameNodeIntent.
	NodeIntent *reducer.NodeIntent `json:"node_intent,omitempty"`
	// EdgeIntent is required iff Type == FrameEdgeIntent.
	EdgeIntent *reducer.EdgeIntent `json:"edge_intent,omitempty"`
	// FindingIntent is required iff Type == FrameFindingIntent.
	FindingIntent *reducer.FindingIntent `json:"finding_intent,omitempty"`
	// Status is required iff Type == FrameStatus.
	Status *reducer.Status `json:"status,omitempty"`
	// Terminal is required iff Type == FrameTerminal.
	Terminal *Terminal `json:"terminal,omitempty"`
}

// Terminal is the single closing record of a reducer-sdk/v1alpha1 stream.
type Terminal struct {
	ProtocolVersion string             `json:"protocol_version"`
	State           reducer.State      `json:"state"`
	Claim           reducer.Claim      `json:"claim"`
	Generation      reducer.Generation `json:"generation"`
	// IntentCount is the exact number of intent frames emitted before this terminal frame.
	IntentCount int `json:"intent_count"`
	// StatusCount is the exact number of status frames emitted before this terminal frame.
	StatusCount int `json:"status_count"`
	// Metadata carries optional bounded, share-safe terminal metadata.
	Metadata map[string]any `json:"metadata,omitempty"`
	// Telemetry carries optional bounded metric deltas captured in-process
	// during the invocation, for host-side cumulative replay.
	Telemetry *reducer.Telemetry `json:"telemetry,omitempty"`

	// missingCounts names the required count keys that were absent or null in
	// the decoded JSON. It stays empty for a Go-constructed Terminal, whose zero
	// counts are real, and is never encoded.
	missingCounts []string
}

// terminalFields has Terminal's JSON fields and none of its methods, so
// decoding it does not recurse into Terminal.UnmarshalJSON.
type terminalFields Terminal

// UnmarshalJSON decodes a terminal payload strictly and records whether
// intent_count or status_count was absent or null. The JSON Schema requires
// both keys, and a plain int cannot tell an omitted key from an explicit 0, so
// Validate (and therefore Frame.Validate and Read) rejects a payload that
// omitted either one while still accepting an explicit 0. Unknown keys are
// rejected and numbers decode as json.Number, matching how Read decodes a
// whole frame.
func (t *Terminal) UnmarshalJSON(data []byte) error {
	var wire struct {
		terminalFields
		// These shadow the embedded fields so presence can be observed.
		IntentCount *int `json:"intent_count"`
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
	if wire.IntentCount == nil {
		decoded.missingCounts = append(decoded.missingCounts, "intent_count")
	} else {
		decoded.IntentCount = *wire.IntentCount
	}
	if wire.StatusCount == nil {
		decoded.missingCounts = append(decoded.missingCounts, "status_count")
	} else {
		decoded.StatusCount = *wire.StatusCount
	}
	*t = decoded
	return nil
}

// payloadCount returns how many payload fields the frame populates.
func (f Frame) payloadCount() int {
	count := 0
	for _, present := range []bool{
		f.NodeIntent != nil, f.EdgeIntent != nil, f.FindingIntent != nil,
		f.Status != nil, f.Terminal != nil,
	} {
		if present {
			count++
		}
	}
	return count
}

// Intent returns the populated intent payload, or false for a status or
// terminal frame.
func (f Frame) Intent() (reducer.Intent, bool) {
	switch {
	case f.NodeIntent != nil:
		return *f.NodeIntent, true
	case f.EdgeIntent != nil:
		return *f.EdgeIntent, true
	case f.FindingIntent != nil:
		return *f.FindingIntent, true
	default:
		return nil, false
	}
}

// Validate checks frame structural invariants: positive sequence, known frame
// type, exactly one payload field matching the type, a valid intent or status
// payload, and a valid Terminal on terminal frames. Surface and quota checks
// need the request and belong to reducer.Guard.
func (f Frame) Validate() error {
	if f.Sequence < 1 {
		return fmt.Errorf("%w: seq must be >= 1", ErrInvalidFrame)
	}
	var present bool
	switch f.Type {
	case FrameNodeIntent:
		present = f.NodeIntent != nil
	case FrameEdgeIntent:
		present = f.EdgeIntent != nil
	case FrameFindingIntent:
		present = f.FindingIntent != nil
	case FrameStatus:
		present = f.Status != nil
	case FrameTerminal:
		present = f.Terminal != nil
	default:
		return fmt.Errorf("%w: unsupported frame type", ErrInvalidFrame)
	}
	if !present || f.payloadCount() != 1 {
		return fmt.Errorf("%w: %s frame requires exactly its own payload field", ErrInvalidFrame, f.Type)
	}
	if in, ok := f.Intent(); ok {
		if err := in.Validate(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFrame, err)
		}
		return nil
	}
	if f.Status != nil {
		if err := f.Status.Validate(); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidFrame, err)
		}
		return nil
	}
	return f.Terminal.Validate()
}

// Validate checks terminal envelope invariants: protocol version, result state,
// a valid claim with a matching generation, present non-negative counts (a
// decoded payload must carry both intent_count and status_count), zero intents
// on a retryable or terminal state, and bounded share-safe metadata and
// telemetry.
func (t Terminal) Validate() error {
	if t.ProtocolVersion != reducer.ProtocolVersionV1Alpha1 {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, reducer.ErrUnsupportedProtocol)
	}
	if !t.State.Valid() {
		return fmt.Errorf("%w: state %q is not recognized", ErrInvalidTerminal, t.State)
	}
	if err := t.Claim.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	if t.Generation.ID == "" || t.Generation.ID != t.Claim.GenerationID {
		return fmt.Errorf("%w: %w: generation.id must equal claim generation_id",
			ErrInvalidTerminal, reducer.ErrInvalidClaim)
	}
	if len(t.missingCounts) > 0 {
		return fmt.Errorf("%w: terminal omitted required %s", ErrInvalidTerminal, strings.Join(t.missingCounts, " and "))
	}
	if t.IntentCount < 0 || t.StatusCount < 0 {
		return fmt.Errorf("%w: intent_count and status_count must be >= 0", ErrInvalidTerminal)
	}
	if t.State != reducer.StateComplete && t.IntentCount > 0 {
		return fmt.Errorf("%w: a %s terminal must not include intents", ErrInvalidTerminal, t.State)
	}
	if err := validateMetadata(t.Metadata); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	if err := t.Telemetry.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidTerminal, err)
	}
	return nil
}

// statusTracker summarizes emitted or received status frames in O(1) memory so
// Emitter.EmitTerminal and Read enforce the same result-state status rules
// without buffering every status.
type statusTracker struct {
	hasFailure          bool
	hasZeroRetryFailure bool
}

func (s *statusTracker) observe(status reducer.Status) {
	if status.Class == reducer.StatusFailure {
		s.hasFailure = true
		if status.RetryAfterSeconds == 0 {
			s.hasZeroRetryFailure = true
		}
	}
}

func (s statusTracker) validateForState(state reducer.State) error {
	switch state {
	case reducer.StateRetryable:
		if s.hasZeroRetryFailure {
			return fmt.Errorf("%w: %w: retryable failure status requires retry_after_seconds",
				ErrInvalidTerminal, reducer.ErrInvalidStatus)
		}
		if !s.hasFailure {
			return fmt.Errorf("%w: %w: retryable result requires a failure status",
				ErrInvalidTerminal, reducer.ErrInvalidStatus)
		}
	case reducer.StateTerminal:
		if !s.hasFailure {
			return fmt.Errorf("%w: %w: terminal result requires a failure status",
				ErrInvalidTerminal, reducer.ErrInvalidStatus)
		}
	}
	return nil
}

func claimsEqual(a, b reducer.Claim) bool {
	return a.ComponentID == b.ComponentID &&
		a.InstanceID == b.InstanceID &&
		a.Domain == b.Domain &&
		a.Scope == b.Scope &&
		a.GenerationID == b.GenerationID &&
		a.WorkItemID == b.WorkItemID &&
		a.FencingToken == b.FencingToken &&
		a.Attempt == b.Attempt &&
		a.Deadline.Equal(b.Deadline)
}

func validateMetadata(metadata map[string]any) error {
	if len(metadata) == 0 {
		return nil
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("%w: metadata must be JSON serializable", reducer.ErrUnsafeContent)
	}
	if int64(len(raw)) > MaxTerminalMetadataBytes {
		return fmt.Errorf("%w: metadata exceeds %d bytes", reducer.ErrUnsafeContent, MaxTerminalMetadataBytes)
	}
	var decoded map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		return fmt.Errorf("%w: metadata JSON is invalid", reducer.ErrUnsafeContent)
	}
	return reducer.ValidateShareSafe(decoded)
}
