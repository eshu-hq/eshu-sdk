// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestStreamValidatorParityWithGoldenFixtures(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		wantErr bool
	}{
		{name: "complete"},
		{name: "unchanged"},
		{name: "partial"},
		{name: "retryable"},
		{name: "terminal"},
		{name: "duplicate"},
		{name: "conflict", wantErr: true},
		{name: "tombstone"},
		{name: "redaction"},
	}

	validator := NewValidator(testContract())
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := readFixture(t, tc.name)
			wantReport, wantErr := validator.ValidateResult(result)

			sv, err := validator.NewStreamValidator(result.Claim)
			if err != nil {
				t.Fatalf("NewStreamValidator() error = %v", err)
			}
			var gotErr error
			for _, status := range result.Statuses {
				if err := sv.ValidateStatus(status); err != nil {
					gotErr = err
					break
				}
			}
			if gotErr == nil {
				for _, fact := range result.Facts {
					if err := sv.ValidateFact(fact); err != nil {
						gotErr = err
						break
					}
				}
			}
			var gotReport ValidationReport
			if gotErr == nil {
				gotReport, gotErr = sv.Finalize(result.State, result.Generation)
			}

			if tc.wantErr {
				if wantErr == nil || gotErr == nil {
					t.Fatalf("wantErr=%v gotErr=%v, want both non-nil", wantErr, gotErr)
				}
				return
			}
			if gotErr != nil {
				t.Fatalf("StreamValidator error = %v, want nil", gotErr)
			}
			if gotReport != wantReport {
				t.Fatalf("StreamValidator report = %+v, want %+v", gotReport, wantReport)
			}
		})
	}
}

func TestStreamValidatorFailClosedCases(t *testing.T) {
	t.Parallel()

	validator := NewValidator(testContract())
	base := readFixture(t, "complete")

	// Invalid claim rejected upfront.
	badClaim := base.Claim
	badClaim.WorkItemID = ""
	if _, err := validator.NewStreamValidator(badClaim); !errors.Is(err, ErrInvalidClaim) {
		t.Fatalf("NewStreamValidator(bad claim) = %v, want ErrInvalidClaim", err)
	}

	// Nil StreamValidator rejected cleanly.
	var nilSV *StreamValidator
	if err := nilSV.ValidateFact(base.Facts[0]); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("nil ValidateFact = %v, want ErrInvalidRequest", err)
	}
	if err := nilSV.ValidateStatus(Status{Class: StatusProgress}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("nil ValidateStatus = %v, want ErrInvalidRequest", err)
	}
	if _, err := nilSV.Finalize(ResultComplete, base.Generation); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("nil Finalize = %v, want ErrInvalidRequest", err)
	}

	// Per-fact fail-closed matrix.
	factCases := map[string]struct {
		fact    Fact
		wantErr error
	}{
		"zero value fact": {
			fact:    Fact{},
			wantErr: ErrInvalidFact,
		},
		"bad source_ref scope": {
			fact: func() Fact {
				f := cloneResult(base).Facts[0]
				f.SourceRef.ScopeID = "repo:other"
				return f
			}(),
			wantErr: ErrInvalidSourceRef,
		},
		"bad source_ref generation": {
			fact: func() Fact {
				f := cloneResult(base).Facts[0]
				f.SourceRef.GenerationID = "gen-wrong"
				return f
			}(),
			wantErr: ErrInvalidSourceRef,
		},
		"credential bearing uri": {
			fact: func() Fact {
				f := cloneResult(base).Facts[0]
				f.SourceRef.URI = "https://user:" + credentialSentinel + "@example.invalid/repo"
				return f
			}(),
			wantErr: ErrInvalidSourceRef,
		},
		"sensitive payload key": {
			fact: func() Fact {
				f := cloneResult(base).Facts[0]
				f.Payload["api_token"] = credentialSentinel
				return f
			}(),
			wantErr: ErrSensitivePayloadKey,
		},
	}

	for name, tc := range factCases {
		tc := tc
		t.Run("fact/"+name, func(t *testing.T) {
			t.Parallel()
			sv, err := validator.NewStreamValidator(base.Claim)
			if err != nil {
				t.Fatal(err)
			}
			err = sv.ValidateFact(tc.fact)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidateFact() = %v, want %v", err, tc.wantErr)
			}
			if strings.Contains(err.Error(), credentialSentinel) {
				t.Fatalf("ValidateFact error leaked credential sentinel: %v", err)
			}
		})
	}

	// Duplicate keys: identical accepted as duplicate, conflicting rejected.
	t.Run("duplicate keys", func(t *testing.T) {
		t.Parallel()
		sv, err := validator.NewStreamValidator(base.Claim)
		if err != nil {
			t.Fatal(err)
		}
		f1 := cloneResult(base).Facts[0]
		if err := sv.ValidateFact(f1); err != nil {
			t.Fatalf("first fact: %v", err)
		}
		if err := sv.ValidateFact(cloneResult(base).Facts[0]); err != nil {
			t.Fatalf("identical duplicate fact: %v", err)
		}
		conflict := cloneResult(base).Facts[0]
		conflict.Payload["score"] = 999
		if err := sv.ValidateFact(conflict); !errors.Is(err, ErrInvalidFact) {
			t.Fatalf("conflicting duplicate = %v, want ErrInvalidFact", err)
		}
	})

	// Status & Finalize rules.
	t.Run("status and finalize rules", func(t *testing.T) {
		t.Parallel()

		// Invalid status rejected immediately.
		sv, _ := validator.NewStreamValidator(base.Claim)
		if err := sv.ValidateStatus(Status{Class: StatusClass("bogus")}); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("bad status class = %v, want ErrInvalidStatus", err)
		}

		// Retryable without failure status rejected.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultRetryable, base.Generation); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("retryable without failure status = %v, want ErrInvalidStatus", err)
		}

		// Retryable with zero retry_after_seconds rejected.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if err := sv.ValidateStatus(Status{Class: StatusFailure, FailureClass: "timeout", RetryAfterSeconds: 0}); err != nil {
			t.Fatalf("ValidateStatus(failure) = %v", err)
		}
		if _, err := sv.Finalize(ResultRetryable, base.Generation); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("retryable with zero retry_after = %v, want ErrInvalidStatus", err)
		}

		// Partial without warning/partial status rejected.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultPartial, base.Generation); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("partial without warning/partial = %v, want ErrInvalidStatus", err)
		}

		// Terminal with facts rejected.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if err := sv.ValidateFact(cloneResult(base).Facts[0]); err != nil {
			t.Fatal(err)
		}
		if err := sv.ValidateStatus(Status{Class: StatusFailure, FailureClass: "fatal"}); err != nil {
			t.Fatal(err)
		}
		if _, err := sv.Finalize(ResultTerminal, base.Generation); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("terminal with facts = %v, want ErrInvalidStatus", err)
		}

		// Generation validation and invalid state on Finalize.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultState("bogus"), base.Generation); !errors.Is(err, ErrInvalidStatus) {
			t.Fatalf("invalid state = %v, want ErrInvalidStatus", err)
		}
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultUnchanged, Generation{ID: "", ObservedAt: time.Now().UTC()}); !errors.Is(err, ErrInvalidClaim) {
			t.Fatalf("blank generation id = %v, want ErrInvalidClaim", err)
		}
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultUnchanged, Generation{ID: base.Claim.GenerationID}); !errors.Is(err, ErrInvalidClaim) {
			t.Fatalf("zero generation observed_at = %v, want ErrInvalidClaim", err)
		}
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultUnchanged, Generation{ID: "gen-other", ObservedAt: time.Now().UTC()}); !errors.Is(err, ErrInvalidClaim) {
			t.Fatalf("mismatched generation id = %v, want ErrInvalidClaim", err)
		}

		// Reuse after Finalize rejected.
		sv, _ = validator.NewStreamValidator(base.Claim)
		if _, err := sv.Finalize(ResultUnchanged, base.Generation); err != nil {
			t.Fatalf("valid Finalize = %v", err)
		}
		if err := sv.ValidateFact(cloneResult(base).Facts[0]); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("ValidateFact after Finalize = %v, want ErrInvalidRequest", err)
		}
		if err := sv.ValidateStatus(Status{Class: StatusProgress}); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("ValidateStatus after Finalize = %v, want ErrInvalidRequest", err)
		}
		if _, err := sv.Finalize(ResultUnchanged, base.Generation); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("Finalize twice = %v, want ErrInvalidRequest", err)
		}
	})
}
