// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import "errors"

// Sentinel errors returned by Request.Validate, Intent.Validate, Guard.Admit,
// Telemetry.Validate, and the helpers built on them. Every failure wraps one of
// these with %w, so callers classify with errors.Is and never parse text.
var (
	// ErrUnsupportedProtocol reports a protocol version other than
	// reducer-sdk/v1alpha1.
	ErrUnsupportedProtocol = errors.New("reducer protocol unsupported")
	// ErrInvalidRequest reports a structurally invalid request envelope.
	ErrInvalidRequest = errors.New("reducer request invalid")
	// ErrInvalidClaim reports a structurally invalid claim.
	ErrInvalidClaim = errors.New("reducer claim invalid")
	// ErrInvalidQuota reports a missing, non-positive, or oversized quota.
	ErrInvalidQuota = errors.New("reducer quota invalid")
	// ErrInvalidContract reports an invalid host-declared contract.
	ErrInvalidContract = errors.New("reducer contract invalid")
	// ErrInvalidFact reports an invalid or undeclared input fact.
	ErrInvalidFact = errors.New("reducer fact invalid")
	// ErrInvalidIntent reports a structurally invalid intent.
	ErrInvalidIntent = errors.New("reducer intent invalid")
	// ErrInvalidStatus reports an invalid status record.
	ErrInvalidStatus = errors.New("reducer status invalid")
	// ErrInvalidTelemetry reports an invalid telemetry delta snapshot.
	ErrInvalidTelemetry = errors.New("reducer telemetry invalid")
	// ErrUnsafeContent reports a secret-like key, credential-bearing value, or
	// raw SQL/Cypher/query text where only structured data is allowed.
	ErrUnsafeContent = errors.New("reducer content unsafe")
	// ErrUndeclaredSurface reports an intent label, relationship type, or
	// finding kind that the contract does not declare.
	ErrUndeclaredSurface = errors.New("reducer surface undeclared")
	// ErrQuotaExceeded reports an intent count or intent size above its quota.
	ErrQuotaExceeded = errors.New("reducer quota exceeded")
	// ErrDuplicateIdempotencyKey reports two intents in one claim that share an
	// idempotency key.
	ErrDuplicateIdempotencyKey = errors.New("reducer idempotency key duplicated")
)
