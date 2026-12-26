// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"crypto/sha256"
	"encoding/json"
	"strings"
)

// StreamValidator incrementally validates a streaming collector generation
// (such as collector-sdk/v1alpha4) against the host-declared Contract without
// buffering every fact payload in memory.
//
// Construct one via Validator.NewStreamValidator(claim), feed each streamed
// fact to ValidateFact and each streamed status to ValidateStatus (both match
// the stream.Read callback signatures directly), and close the generation with
// Finalize(state, generation).
//
// StreamValidator is not safe for concurrent use; callers with concurrent
// producers must serialize calls (for example inside stream.Read callbacks).
type StreamValidator struct {
	validator           Validator
	envelope            Result
	seen                map[string][32]byte
	rawFactCount        int
	hasFailure          bool
	hasZeroRetryFailure bool
	hasPartialOrWarning bool
	finalized           bool
	report              ValidationReport
}

// NewStreamValidator starts incremental validation for one claimed generation.
// It validates claim immediately and binds subsequent source_ref checks to
// claim.SourceSystem, claim.Scope.ID, and claim.GenerationID. Generation
// timestamps and result-state rules are checked in Finalize.
func (v Validator) NewStreamValidator(claim Claim) (*StreamValidator, error) {
	if err := validateClaim(claim); err != nil {
		return nil, err
	}
	return &StreamValidator{
		validator: v,
		envelope: Result{
			ProtocolVersion: v.protocolVersion,
			Claim:           claim,
			Generation:      Generation{ID: claim.GenerationID},
		},
		seen: make(map[string][32]byte),
	}, nil
}

// ValidateFact validates one streamed fact against the contract, claim,
// source_ref, payload redaction/share-safety, and duplicate-stable-key rules
// without retaining the fact payload in memory. Identical duplicate facts are
// counted in ValidationReport.DuplicateCount; conflicting duplicates fail
// closed with ErrInvalidFact.
func (sv *StreamValidator) ValidateFact(fact Fact) error {
	if sv == nil {
		return newValidationError("validator", ErrInvalidRequest, "stream validator is nil")
	}
	if sv.finalized {
		return newValidationError("validator", ErrInvalidRequest, "stream validator is already finalized")
	}
	if err := sv.validator.validateFact(sv.envelope, fact); err != nil {
		return err
	}
	raw, err := json.Marshal(fact)
	if err != nil {
		return validationErrorf("facts", ErrInvalidPayload, "fact %q must be JSON serializable: %v", fact.Kind, err)
	}
	digest := sha256.Sum256(raw)
	key := fact.Kind + "\x00" + fact.StableKey
	if existing, ok := sv.seen[key]; ok {
		if existing != digest {
			return validationErrorf("facts", ErrInvalidFact, "fact %q has conflicting duplicate stable key %q", fact.Kind, fact.StableKey)
		}
		sv.rawFactCount++
		sv.report.DuplicateCount++
		return nil
	}
	sv.seen[key] = digest
	sv.rawFactCount++
	sv.report.FactCount++
	if fact.Tombstone {
		sv.report.TombstoneCount++
	}
	sv.report.RedactionCount += len(fact.Redactions)
	return nil
}

// ValidateStatus validates one streamed status record and records the status
// flags needed by Finalize to enforce result-state status requirements.
func (sv *StreamValidator) ValidateStatus(status Status) error {
	if sv == nil {
		return newValidationError("validator", ErrInvalidRequest, "stream validator is nil")
	}
	if sv.finalized {
		return newValidationError("validator", ErrInvalidRequest, "stream validator is already finalized")
	}
	if err := validateStatus("", status); err != nil {
		return err
	}
	if status.Class == StatusFailure {
		sv.hasFailure = true
		if status.RetryAfterSeconds == 0 {
			sv.hasZeroRetryFailure = true
		}
	}
	if status.Partial || status.Class == StatusWarning {
		sv.hasPartialOrWarning = true
	}
	sv.report.StatusCount++
	return nil
}

// Finalize closes incremental validation for the generation, checking result
// state validity, generation identity and timestamp, state-to-fact allowance,
// and state-to-status requirements (failure status for retryable/terminal,
// positive retry_after_seconds for retryable, and warning/partial status for
// partial). A StreamValidator cannot be reused after Finalize.
func (sv *StreamValidator) Finalize(state ResultState, generation Generation) (ValidationReport, error) {
	if sv == nil {
		return ValidationReport{}, newValidationError("validator", ErrInvalidRequest, "stream validator is nil")
	}
	if sv.finalized {
		return ValidationReport{}, newValidationError("validator", ErrInvalidRequest, "stream validator is already finalized")
	}
	sv.finalized = true

	if !validResultState(state) {
		return ValidationReport{}, validationErrorf("state", ErrInvalidStatus, "state %q is unsupported", state)
	}
	if strings.TrimSpace(generation.ID) == "" {
		return ValidationReport{}, newValidationError("generation.id", ErrInvalidClaim, "generation.id is required")
	}
	if generation.ObservedAt.IsZero() {
		return ValidationReport{}, newValidationError("generation.observed_at", ErrInvalidClaim, "generation.observed_at is required")
	}
	if generation.ID != sv.envelope.Claim.GenerationID {
		return ValidationReport{}, validationErrorf("generation.id", ErrInvalidClaim, "generation.id %q does not match claim generation %q", generation.ID, sv.envelope.Claim.GenerationID)
	}
	if err := validateStateFactAllowance(state, sv.rawFactCount); err != nil {
		return ValidationReport{}, err
	}
	switch state {
	case ResultRetryable:
		if sv.hasZeroRetryFailure {
			return ValidationReport{}, newValidationError("status.retry_after_seconds", ErrInvalidStatus, "retryable status requires retry_after_seconds")
		}
		if !sv.hasFailure {
			return ValidationReport{}, validationErrorf("statuses", ErrInvalidStatus, "%s result requires a failure status", state)
		}
	case ResultTerminal:
		if !sv.hasFailure {
			return ValidationReport{}, validationErrorf("statuses", ErrInvalidStatus, "%s result requires a failure status", state)
		}
	case ResultPartial:
		if !sv.hasPartialOrWarning {
			return ValidationReport{}, newValidationError("statuses", ErrInvalidStatus, "partial result requires a partial or warning status")
		}
	}
	return sv.report, nil
}
