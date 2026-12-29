// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import "strings"

// Request is one core-owned claim and the contract/configuration given to a collector.
// Config is opaque to the SDK. The command.Run decoder preserves numbers as
// json.Number; its handlers should convert explicitly rather than assert float64.
type Request struct {
	ProtocolVersion string         `json:"protocol_version"`
	Claim           Claim          `json:"claim"`
	Contract        Contract       `json:"contract"`
	Config          map[string]any `json:"config,omitempty"`
	// Continuation carries the resume cursor on a collector-sdk/v1alpha3
	// continuation call. It is absent on the first call and on every call
	// to a collector that never paginates.
	Continuation *PageContinuation `json:"continuation,omitempty"`
	// TraceContext carries optional W3C Trace Context headers propagated from
	// the host span into a short-lived stdio collector on collector-sdk/v1alpha3
	// and collector-sdk/v1alpha4. It is rejected on legacy v1alpha1/v1alpha2
	// requests whose strict decoders do not recognize the field; hosts pass
	// TRACEPARENT/TRACESTATE via process environment for universal compatibility.
	TraceContext *TraceContext `json:"trace_context,omitempty"`
}

// Validate checks request structure and protocol agreement. A continuation
// is admitted only on ProtocolVersionV1Alpha3 and must name a non-blank
// cursor; ProtocolVersionV1Alpha4 streams frames on stdout and rejects
// continuation cursors. It does not check the clock, host admission, grants,
// fact declarations, provider config, or whether the cursor is one the
// collector minted; the collector owns its cursor format.
func (r Request) Validate() error {
	switch r.ProtocolVersion {
	case ProtocolVersionV1Alpha1, ProtocolVersionV1Alpha2, ProtocolVersionV1Alpha3, ProtocolVersionV1Alpha4:
	default:
		return newValidationError("protocol_version", ErrUnsupportedProtocol, "request protocol is unsupported")
	}
	if r.Contract.ProtocolVersion != r.ProtocolVersion {
		return newValidationError("contract.protocol_version", ErrInvalidRequest, "request and contract protocols differ")
	}
	if r.Continuation != nil {
		if r.ProtocolVersion != ProtocolVersionV1Alpha3 {
			return newValidationError("continuation", ErrInvalidRequest, "request continuation requires collector-sdk/v1alpha3")
		}
		if strings.TrimSpace(r.Continuation.Cursor) == "" {
			return newValidationError("continuation.cursor", ErrInvalidRequest, "request continuation cursor is required")
		}
	}
	if r.TraceContext != nil {
		if r.ProtocolVersion != ProtocolVersionV1Alpha3 && r.ProtocolVersion != ProtocolVersionV1Alpha4 {
			return newValidationError("trace_context", ErrInvalidRequest, "request trace_context requires collector-sdk/v1alpha3 or collector-sdk/v1alpha4")
		}
		if err := r.TraceContext.Validate(); err != nil {
			return err
		}
	}
	return validateClaim(r.Claim)
}
