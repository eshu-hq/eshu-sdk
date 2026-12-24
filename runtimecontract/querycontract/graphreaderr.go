// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// Reader-fence sentinels, decoupled from Eshu core's storage layer. The
// values and messages below match core's storage/postgres/db byte-for-byte
// so either side's errors.Is verdicts read the same; this package declares
// its own copies and NEVER imports storage/postgres/db.
var (
	// ErrReaderStale reports that a reader replica did not replay to the
	// writer checkpoint within the replay timeout. Transient: a retry
	// normally succeeds once replay catches up.
	ErrReaderStale = errors.New("PostgreSQL reader has not reached writer checkpoint")
	// ErrReaderUnavailable reports that a reader connection could not be
	// acquired, identified, or replay-checked. It is a classification
	// marker, not a promise of transience: only a timeout inside the replay
	// window (joined with context.DeadlineExceeded) is retryable.
	ErrReaderUnavailable = errors.New("PostgreSQL reader unavailable")
	// ErrSnapshotExportUnqualified means a snapshot set was refused because
	// the PostgreSQL reader build is not qualified for snapshot export. The
	// refusal is permanent until the operator upgrades or declares the
	// reader build: callers must not retry it.
	ErrSnapshotExportUnqualified = errors.New("shared snapshot export refused: PostgreSQL reader build is not qualified")
)

// ReaderRetryAfterSeconds is the Retry-After hint, in seconds, that every
// retryable PostgreSQL reader failure sends to HTTP clients. It matches
// core's storage/postgres/db value (2) and is a fixed constant: no clock is
// read to derive it.
const ReaderRetryAfterSeconds = 2

// Sentinel errors for the bounded graph-read policy. Handlers compare
// against these with errors.Is to decide the HTTP contract below.
var (
	// ErrGraphReadDeadline reports that the bounded graph-read budget
	// expired.
	ErrGraphReadDeadline = errors.New("graph query exceeded its deadline")
	// ErrGraphUnavailable reports that the graph backend could not serve a
	// read.
	ErrGraphUnavailable = errors.New("graph temporarily unavailable; retry after graph health is restored")
	// ErrGraphQueryFailed reports that the graph backend rejected or failed
	// a read for a reason that is neither a deadline nor an availability
	// problem. Its text is the only thing a caller may show a client.
	ErrGraphQueryFailed = errors.New("graph query failed")
	// ErrReaderRetryable is the public, fixed-text face of a PostgreSQL
	// reader that could not serve a fenced read in time. Its text is the
	// only thing a caller may show a client; the reader sentinel stays
	// reachable through errors.Is.
	ErrReaderRetryable = errors.New("database read temporarily unavailable; retry shortly")
	// ErrSnapshotExportRefused is the public, fixed-text face of
	// ErrSnapshotExportUnqualified: the read is refused before it starts.
	// It is permanent, so it never carries a retry hint.
	ErrSnapshotExportRefused = errors.New("shared-snapshot read refused: the PostgreSQL reader build is not qualified for snapshot export")
)

// SnapshotExportUnqualifiedReason is the closed details.reason value of the
// permanent 503 for an unqualified shared-snapshot reader.
const SnapshotExportUnqualifiedReason = "snapshot_export_unqualified"

// BackendUnavailableRetryAfterSeconds is the Retry-After value, in seconds,
// sent with the transient 503 backend_unavailable verdicts. It aliases
// ReaderRetryAfterSeconds so the hint never drifts.
const BackendUnavailableRetryAfterSeconds = ReaderRetryAfterSeconds

// ReaderRetryableEnvelope answers a snapshot read that outran its own
// bounded budget without ever reaching the fence mapper. It carries the
// same verdict as the fenced reader timeout (backend_unavailable with the
// ErrReaderRetryable face, a retry_after_seconds hint, and the retryable
// marker so WriteErrorEnvelope sets Retry-After itself).
func ReaderRetryableEnvelope(capability string) *ErrorEnvelope {
	return &ErrorEnvelope{
		Code:       ErrorCodeBackendUnavailable,
		Message:    ErrReaderRetryable.Error(),
		Capability: capability,
		Details:    map[string]any{"retry_after_seconds": BackendUnavailableRetryAfterSeconds},
		retryable:  true,
	}
}

// ClassifyBoundedGraphReadError maps a graph-read error onto
// ErrGraphReadDeadline when the read ran out of time, so the caller answers
// the stable 504 backend_timeout contract instead of a generic 500. The
// read counts as timed out when err wraps context.DeadlineExceeded or when
// ctx's deadline has expired, whatever error the reader returned. A
// canceled ctx is not a deadline and err is returned unchanged, as is any
// error while ctx is still live. An error that already carries a graph-read
// sentinel or a PostgreSQL reader fence verdict is returned unchanged. When
// it does classify, the returned error wraps both ErrGraphReadDeadline and
// the reader's original err. A nil err stays nil.
func ClassifyBoundedGraphReadError(ctx context.Context, err error) error {
	if err == nil || errors.Is(err, ErrGraphReadDeadline) || errors.Is(err, ErrGraphUnavailable) || isReaderFenceError(err) {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrGraphReadDeadline, err)
	}
	return err
}

// isReaderFenceError reports whether err carries a transient PostgreSQL
// reader verdict that is safe to tell a client to retry: a stale replica
// (always a replay-window deadline), or a reader connection acquisition or
// identity check that timed out inside the replay window.
// ErrReaderUnavailable alone is NOT enough: permanent failures
// (authentication, connection refused, permission denied) and a client
// cancel fall through to the caller's own failure step.
func isReaderFenceError(err error) bool {
	if errors.Is(err, ErrReaderStale) {
		return true
	}
	return errors.Is(err, ErrReaderUnavailable) && errors.Is(err, context.DeadlineExceeded)
}

type graphReadHTTPError struct {
	status    int
	code      ErrorCode
	message   string
	details   map[string]any
	retryable bool
}

// WriteGraphReadError writes the stable HTTP contract for a bounded
// graph-read availability error and for a retryable PostgreSQL reader
// fence. It returns false without touching the response when err is not
// one of the shared graph-read errors.
func WriteGraphReadError(w http.ResponseWriter, r *http.Request, err error, capability string) bool {
	status, errEnv, ok := GraphReadErrorEnvelope(err, capability)
	if !ok {
		return false
	}
	WriteErrorEnvelope(w, r, status, errEnv)
	return true
}

// IsSnapshotExportRefused reports whether err is a shared-snapshot export
// qualification refusal.
func IsSnapshotExportRefused(err error) bool {
	return errors.Is(err, ErrSnapshotExportUnqualified)
}

// GraphReadErrorEnvelope returns the same stable status and error envelope
// that WriteGraphReadError would write, for seams that return an envelope
// to their caller instead of writing the response themselves.
func GraphReadErrorEnvelope(err error, capability string) (int, *ErrorEnvelope, bool) {
	mapped, ok := mapGraphReadError(err)
	if !ok {
		return 0, nil, false
	}
	return mapped.status, mapped.envelope(capability), true
}

func (e graphReadHTTPError) envelope(capability string) *ErrorEnvelope {
	return &ErrorEnvelope{
		Code:       e.code,
		Message:    e.message,
		Capability: capability,
		Details:    e.details,
		retryable:  e.retryable,
	}
}

// mapGraphReadError is the verdict mapper GraphReadErrorEnvelope runs. It
// is a variable only so a test can drive a verdict the production mapping
// does not produce today through the real envelope and writer path.
var mapGraphReadError = mapGraphReadHTTPError

func mapGraphReadHTTPError(err error) (graphReadHTTPError, bool) {
	switch {
	case errors.Is(err, ErrSnapshotExportUnqualified):
		// Checked first: the refusal happened before any transaction began,
		// so it is the cause even if the bounded budget expired afterward.
		// Permanent: no retryable marker, no hint.
		return graphReadHTTPError{
			status:  http.StatusServiceUnavailable,
			code:    ErrorCodeBackendUnavailable,
			message: ErrSnapshotExportRefused.Error(),
			details: map[string]any{"reason": SnapshotExportUnqualifiedReason},
		}, true
	case errors.Is(err, ErrGraphUnavailable):
		return graphReadHTTPError{
			status:    http.StatusServiceUnavailable,
			code:      ErrorCodeBackendUnavailable,
			message:   ErrGraphUnavailable.Error(),
			retryable: true,
		}, true
	case isReaderFenceError(err):
		// Checked before the deadline sentinel: the stale verdict wraps
		// context.DeadlineExceeded, but it is a retryable 503, not the 504
		// bounded-read budget.
		return graphReadHTTPError{
			status:    http.StatusServiceUnavailable,
			code:      ErrorCodeBackendUnavailable,
			message:   ErrReaderRetryable.Error(),
			details:   map[string]any{"retry_after_seconds": BackendUnavailableRetryAfterSeconds},
			retryable: true,
		}, true
	case errors.Is(err, ErrGraphReadDeadline):
		return graphReadHTTPError{
			status:  http.StatusGatewayTimeout,
			code:    ErrorCodeBackendTimeout,
			message: ErrGraphReadDeadline.Error(),
		}, true
	default:
		return graphReadHTTPError{}, false
	}
}

// statementRejecter is implemented by a graph-read error that wraps the
// backend rejecting the statement itself (a Cypher syntax or semantic
// error).
type statementRejecter interface {
	StatementRejection() (string, bool)
}

// GraphStatementRejection reports whether err is the graph backend
// rejecting the submitted statement as malformed, and returns the backend's
// redacted message. It is for routes that run a caller-authored statement,
// which answer 400 with this message. Any other error, including nil,
// reports false.
func GraphStatementRejection(err error) (string, bool) {
	var rejecter statementRejecter
	if err == nil || !errors.As(err, &rejecter) {
		return "", false
	}
	return rejecter.StatementRejection()
}
