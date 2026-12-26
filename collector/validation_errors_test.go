// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidationErrorFormattingAndUnwrap(t *testing.T) {
	t.Parallel()

	var nilErr *ValidationError
	if nilErr.Error() != "" {
		t.Fatalf("(*ValidationError)(nil).Error() = %q, want empty", nilErr.Error())
	}
	if nilErr.Unwrap() != nil {
		t.Fatalf("(*ValidationError)(nil).Unwrap() = %v, want nil", nilErr.Unwrap())
	}

	explicit := &ValidationError{Field: "claim.attempt", Err: ErrInvalidClaim, Message: "claim.attempt must be >= 1"}
	if explicit.Error() != "claim.attempt must be >= 1" {
		t.Fatalf("explicit.Error() = %q", explicit.Error())
	}
	if !errors.Is(explicit, ErrInvalidClaim) {
		t.Fatalf("errors.Is(explicit, ErrInvalidClaim) = false, want true")
	}

	fromFieldAndErr := &ValidationError{Field: "page.cursor", Err: ErrInvalidPage}
	if !strings.Contains(fromFieldAndErr.Error(), "page.cursor") || !errors.Is(fromFieldAndErr, ErrInvalidPage) {
		t.Fatalf("fromFieldAndErr = %q, want field and sentinel", fromFieldAndErr.Error())
	}

	fromErrOnly := &ValidationError{Err: ErrInvalidRequest}
	if fromErrOnly.Error() != ErrInvalidRequest.Error() {
		t.Fatalf("fromErrOnly.Error() = %q, want %q", fromErrOnly.Error(), ErrInvalidRequest.Error())
	}

	fromFieldOnly := &ValidationError{Field: "fact.kind"}
	if fromFieldOnly.Error() != "fact.kind" {
		t.Fatalf("fromFieldOnly.Error() = %q, want %q", fromFieldOnly.Error(), "fact.kind")
	}
}

func TestValidateResultTypedSentinels(t *testing.T) {
	t.Parallel()

	validator := NewValidator(testContract())
	v3Contract := testContract()
	v3Contract.ProtocolVersion = ProtocolVersionV1Alpha3
	v3Validator := NewValidator(v3Contract)
	base := readFixture(t, "complete")

	cases := []struct {
		name      string
		validator Validator
		mutate    func(*Result)
		wantErr   error
		wantField string
	}{
		{
			name:      "unsupported protocol",
			validator: validator,
			mutate:    func(r *Result) { r.ProtocolVersion = "collector-sdk/v99" },
			wantErr:   ErrUnsupportedProtocol,
			wantField: "protocol_version",
		},
		{
			name:      "unsupported state",
			validator: validator,
			mutate:    func(r *Result) { r.State = ResultState("bogus") },
			wantErr:   ErrInvalidStatus,
			wantField: "state",
		},
		{
			name:      "missing claim field",
			validator: validator,
			mutate:    func(r *Result) { r.Claim.ComponentID = "" },
			wantErr:   ErrInvalidClaim,
			wantField: "claim.component_id",
		},
		{
			name:      "invalid claim attempt",
			validator: validator,
			mutate:    func(r *Result) { r.Claim.Attempt = 0 },
			wantErr:   ErrInvalidClaim,
			wantField: "claim.attempt",
		},
		{
			name:      "missing generation id",
			validator: validator,
			mutate:    func(r *Result) { r.Generation.ID = "" },
			wantErr:   ErrInvalidClaim,
			wantField: "generation.id",
		},
		{
			name:      "undeclared fact kind",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].Kind = "undeclared_kind" },
			wantErr:   ErrInvalidFact,
			wantField: "fact.kind",
		},
		{
			name:      "conflicting duplicate stable key",
			validator: validator,
			mutate: func(r *Result) {
				dup := r.Facts[0]
				dup.Payload = map[string]any{"account_id": "123456789012", "arn": "arn:other"}
				r.Facts = append(r.Facts, dup)
			},
			wantErr:   ErrInvalidFact,
			wantField: "facts",
		},
		{
			name:      "empty payload",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].Payload = nil },
			wantErr:   ErrInvalidPayload,
			wantField: "fact.payload",
		},
		{
			name:      "non-serializable payload",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].Payload["bad"] = func() {} },
			wantErr:   ErrInvalidPayload,
			wantField: "payload",
		},
		{
			name:      "sensitive payload key",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].Payload["api_token"] = "raw-secret" },
			wantErr:   ErrSensitivePayloadKey,
			wantField: "api_token",
		},
		{
			name:      "source ref missing uri",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].SourceRef.URI = "" },
			wantErr:   ErrInvalidSourceRef,
			wantField: "source_ref.uri",
		},
		{
			name:      "source ref host path",
			validator: validator,
			mutate:    func(r *Result) { r.Facts[0].SourceRef.URI = "/etc/passwd" },
			wantErr:   ErrInvalidSourceRef,
			wantField: "source_ref.uri",
		},
		{
			name:      "source ref credentials",
			validator: validator,
			mutate: func(r *Result) {
				r.Facts[0].SourceRef.URI = "https://user:EMBEDDED-CRED-SENTINEL-6119@example.invalid/x"
			},
			wantErr:   ErrInvalidSourceRef,
			wantField: "source_ref.uri",
		},
		{
			name:      "invalid status class",
			validator: validator,
			mutate:    func(r *Result) { r.Statuses = []Status{{Class: StatusClass("weird")}} },
			wantErr:   ErrInvalidStatus,
			wantField: "status.class",
		},
		{
			name:      "retryable missing failure status",
			validator: validator,
			mutate: func(r *Result) {
				r.State = ResultRetryable
				r.Facts = nil
				r.Statuses = []Status{{Class: StatusProgress}}
			},
			wantErr:   ErrInvalidStatus,
			wantField: "statuses",
		},
		{
			name:      "page on non-v1alpha3",
			validator: validator,
			mutate:    func(r *Result) { r.Page = &ResultPage{PageIndex: 0} },
			wantErr:   ErrInvalidPage,
			wantField: "page",
		},
		{
			name:      "page missing cursor with more",
			validator: v3Validator,
			mutate: func(r *Result) {
				r.ProtocolVersion = ProtocolVersionV1Alpha3
				r.Page = &ResultPage{PageIndex: 0, More: true}
			},
			wantErr:   ErrInvalidPage,
			wantField: "page.cursor",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			candidate := cloneResult(base)
			tc.mutate(&candidate)
			_, err := tc.validator.ValidateResult(candidate)
			if err == nil {
				t.Fatalf("ValidateResult() = nil, want %v", tc.wantErr)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("errors.Is(%v, %v) = false, want true", err, tc.wantErr)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("errors.As(%T, *ValidationError) = false, want true", err)
			}
			if ve.Field != tc.wantField {
				t.Fatalf("ValidationError.Field = %q, want %q", ve.Field, tc.wantField)
			}
			if strings.Contains(ve.Field, credentialSentinel) || strings.Contains(ve.Message, credentialSentinel) {
				t.Fatalf("ValidationError leaked credential sentinel: field=%q message=%q", ve.Field, ve.Message)
			}
		})
	}
}

func TestRequestAndPagingTypedSentinels(t *testing.T) {
	t.Parallel()

	baseReq := Request{
		ProtocolVersion: ProtocolVersionV1Alpha3,
		Contract:        Contract{ProtocolVersion: ProtocolVersionV1Alpha3},
		Claim: Claim{
			ComponentID:   "comp-1",
			InstanceID:    "inst-1",
			CollectorKind: "aws",
			SourceSystem:  "aws",
			Scope:         Scope{ID: "scope-1", Kind: "account"},
			SourceRunID:   "run-1",
			GenerationID:  "gen-1",
			WorkItemID:    "work-1",
			FencingToken:  "fence-1",
			Attempt:       1,
			Deadline:      time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
			ConfigHandle:  "cfg-1",
		},
	}

	badProto := baseReq
	badProto.ProtocolVersion = "collector-sdk/v99"
	if err := badProto.Validate(); !errors.Is(err, ErrUnsupportedProtocol) {
		t.Fatalf("bad protocol error = %v, want ErrUnsupportedProtocol", err)
	}

	mismatch := baseReq
	mismatch.Contract.ProtocolVersion = ProtocolVersionV1Alpha1
	if err := mismatch.Validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("protocol mismatch error = %v, want ErrInvalidRequest", err)
	}

	badContProto := baseReq
	badContProto.ProtocolVersion = ProtocolVersionV1Alpha1
	badContProto.Contract.ProtocolVersion = ProtocolVersionV1Alpha1
	badContProto.Continuation = &PageContinuation{Cursor: "tok"}
	if err := badContProto.Validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("v1alpha1 continuation error = %v, want ErrInvalidRequest", err)
	}

	v4Cont := baseReq
	v4Cont.ProtocolVersion = ProtocolVersionV1Alpha4
	v4Cont.Contract.ProtocolVersion = ProtocolVersionV1Alpha4
	v4Cont.Continuation = &PageContinuation{Cursor: "tok"}
	if err := v4Cont.Validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("v1alpha4 continuation error = %v, want ErrInvalidRequest", err)
	}

	blankCursor := baseReq
	blankCursor.Continuation = &PageContinuation{Cursor: "   "}
	if err := blankCursor.Validate(); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("blank cursor error = %v, want ErrInvalidRequest", err)
	}

	badClaim := baseReq
	badClaim.Claim.ComponentID = ""
	if err := badClaim.Validate(); !errors.Is(err, ErrInvalidClaim) {
		t.Fatalf("blank claim error = %v, want ErrInvalidClaim", err)
	}

	if _, err := PageBoundForStdout(0); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("PageBoundForStdout(0) = %v, want ErrInvalidPage", err)
	}
	if _, err := PageBoundForStdout(1024); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("PageBoundForStdout(1024) = %v, want ErrInvalidPage", err)
	}
	if _, err := SplitFacts(nil, 1024); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("SplitFacts(nil, 1024) = %v, want ErrInvalidPage", err)
	}
	if _, err := SplitFacts([]Fact{{Kind: "k"}}, 0); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("SplitFacts(facts, 0) = %v, want ErrInvalidPage", err)
	}
	oversized := Fact{Kind: "k", StableKey: "sk", Payload: map[string]any{"blob": strings.Repeat("a", 128)}}
	_, err := SplitFacts([]Fact{oversized}, 32)
	if !errors.Is(err, ErrPageBoundExceeded) {
		t.Fatalf("SplitFacts(oversized) = %v, want ErrPageBoundExceeded", err)
	}
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Field != "facts" {
		t.Fatalf("SplitFacts(oversized) ValidationError = %#v, want Field=facts", ve)
	}

	unmarshalable := Fact{Kind: "k", StableKey: "sk", Payload: map[string]any{"bad": func() {}}}
	_, err = SplitFacts([]Fact{unmarshalable}, 1024)
	if !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("SplitFacts(unmarshalable) = %v, want ErrInvalidPayload", err)
	}
	var marshalVE *ValidationError
	if !errors.As(err, &marshalVE) || marshalVE.Field != "facts" {
		t.Fatalf("SplitFacts(unmarshalable) ValidationError = %#v, want Field=facts", marshalVE)
	}
	if !strings.HasPrefix(err.Error(), `marshal fact "k": `) {
		t.Fatalf("SplitFacts(unmarshalable).Error() = %q, want prefix %q", err.Error(), `marshal fact "k": `)
	}
}
