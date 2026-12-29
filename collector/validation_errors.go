// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"fmt"
)

// Validation sentinel errors returned by Request.Validate,
// Validator.ValidateResult, PageBoundForStdout, and SplitFacts (wrapped inside
// *ValidationError so callers can inspect failures with errors.Is and
// errors.As without matching error text).
var (
	// ErrUnsupportedProtocol reports an unknown or unsupported collector wire protocol version.
	ErrUnsupportedProtocol = errors.New("unsupported protocol version")
	// ErrInvalidClaim reports a malformed claim or generation envelope.
	ErrInvalidClaim = errors.New("invalid claim")
	// ErrInvalidFact reports a malformed, undeclared, or conflicting fact.
	ErrInvalidFact = errors.New("invalid fact")
	// ErrInvalidPayload reports a missing, unserializable, or schema-incompatible fact payload.
	ErrInvalidPayload = errors.New("invalid payload")
	// ErrSensitivePayloadKey reports an unredacted sensitive-looking payload key.
	ErrSensitivePayloadKey = errors.New("sensitive payload key")
	// ErrInvalidSourceRef reports a missing, mismatched, or unsafe fact source reference.
	ErrInvalidSourceRef = errors.New("invalid source reference")
	// ErrInvalidStatus reports an unsupported result state or invalid status record.
	ErrInvalidStatus = errors.New("invalid status")
	// ErrInvalidPage reports an invalid result page, continuation, or page bound argument.
	ErrInvalidPage = errors.New("invalid page")
	// ErrPageBoundExceeded reports a single fact whose wire size exceeds the page byte bound.
	ErrPageBoundExceeded = errors.New("page bound exceeded")
	// ErrInvalidRequest reports an invalid collector request envelope or continuation.
	ErrInvalidRequest = errors.New("invalid request")
	// ErrInvalidTelemetry reports malformed, unbounded, or unsafe collector telemetry deltas.
	ErrInvalidTelemetry = errors.New("invalid telemetry")
)

// ValidationError describes one contract validation failure without carrying
// raw credential or URI values. Callers may match its sentinel with errors.Is
// and inspect Field with errors.As.
type ValidationError struct {
	// Field names the failing field or payload key path (never a raw value).
	Field string
	// Err is the underlying validation sentinel.
	Err error
	// Message preserves the human-readable validation message.
	Message string
}

// Error returns the validation message.
func (e *ValidationError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		if e.Field != "" {
			return fmt.Sprintf("%s: %v", e.Field, e.Err)
		}
		return e.Err.Error()
	}
	return e.Field
}

// Unwrap returns the underlying sentinel error for errors.Is and errors.As.
func (e *ValidationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func newValidationError(field string, sentinel error, message string) error {
	return &ValidationError{
		Field:   field,
		Err:     sentinel,
		Message: message,
	}
}

func validationErrorf(field string, sentinel error, format string, args ...any) error {
	return &ValidationError{
		Field:   field,
		Err:     sentinel,
		Message: fmt.Sprintf(format, args...),
	}
}

// wrapPayloadFieldError preserves internal canonical-payload deferral and
// existing *ValidationError values (such as ErrSensitivePayloadKey) while
// classifying plain helper errors under ErrInvalidPayload.
func wrapPayloadFieldError(field string, err error) error {
	if err == nil || errors.Is(err, errCanonicalPayloadRequired) {
		return err
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		return fmt.Errorf("%s: %w", field, err)
	}
	return validationErrorf(field, ErrInvalidPayload, "%s: %v", field, err)
}
