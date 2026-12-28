// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

func TestStateStatusRulesEnforcedInEmitterAndRead(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	f1 := testFact(claim, "k1", nil)

	cases := []struct {
		name      string
		state     collector.ResultState
		emitFact  bool
		statuses  []collector.Status
		wantValid bool
	}{
		{
			name:      "complete without statuses",
			state:     collector.ResultComplete,
			emitFact:  true,
			wantValid: true,
		},
		{
			name:      "unchanged without statuses",
			state:     collector.ResultUnchanged,
			wantValid: true,
		},
		{
			name:      "partial with warning status",
			state:     collector.ResultPartial,
			emitFact:  true,
			statuses:  []collector.Status{{Class: collector.StatusWarning, WarningCount: 1}},
			wantValid: true,
		},
		{
			name:      "partial with partial flag status",
			state:     collector.ResultPartial,
			emitFact:  true,
			statuses:  []collector.Status{{Class: collector.StatusProgress, Partial: true}},
			wantValid: true,
		},
		{
			name:      "partial without warning or partial status rejected",
			state:     collector.ResultPartial,
			emitFact:  true,
			statuses:  []collector.Status{{Class: collector.StatusProgress}},
			wantValid: false,
		},
		{
			name:      "retryable with positive retry_after failure status",
			state:     collector.ResultRetryable,
			statuses:  []collector.Status{{Class: collector.StatusFailure, FailureClass: "rate_limited", RetryAfterSeconds: 30}},
			wantValid: true,
		},
		{
			name:      "retryable without failure status rejected",
			state:     collector.ResultRetryable,
			statuses:  []collector.Status{{Class: collector.StatusProgress}},
			wantValid: false,
		},
		{
			name:      "retryable with zero retry_after failure status rejected",
			state:     collector.ResultRetryable,
			statuses:  []collector.Status{{Class: collector.StatusFailure, FailureClass: "timeout", RetryAfterSeconds: 0}},
			wantValid: false,
		},
		{
			name:  "retryable with mixed zero and nonzero retry_after rejected",
			state: collector.ResultRetryable,
			statuses: []collector.Status{
				{Class: collector.StatusFailure, FailureClass: "rate_limited", RetryAfterSeconds: 15},
				{Class: collector.StatusFailure, FailureClass: "timeout", RetryAfterSeconds: 0},
			},
			wantValid: false,
		},
		{
			name:      "terminal with failure status",
			state:     collector.ResultTerminal,
			statuses:  []collector.Status{{Class: collector.StatusFailure, FailureClass: "auth_failed"}},
			wantValid: true,
		},
		{
			name:      "terminal without failure status rejected",
			state:     collector.ResultTerminal,
			statuses:  []collector.Status{{Class: collector.StatusWarning, WarningCount: 1}},
			wantValid: false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Exercise Emitter / Run path.
			reqBytes := testRequestBytes(t, testRequest(claim))
			var wire bytes.Buffer
			runErr := Run(context.Background(), bytes.NewReader(reqBytes), &wire, func(_ context.Context, req collector.Request, em *Emitter) (Terminal, error) {
				if tc.emitFact {
					if err := em.EmitFact(f1); err != nil {
						return Terminal{}, err
					}
				}
				for _, s := range tc.statuses {
					if err := em.EmitStatus(s); err != nil {
						return Terminal{}, err
					}
				}
				return testTerminal(req.Claim, tc.state), nil
			}, RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes})

			if tc.wantValid {
				if runErr != nil {
					t.Fatalf("Run() error = %v, want nil", runErr)
				}
				if _, err := Read(context.Background(), &wire, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes, ExpectedClaim: &claim}, nil, nil); err != nil {
					t.Fatalf("Read() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(runErr, ErrInvalidTerminal) || !errors.Is(runErr, collector.ErrInvalidStatus) {
				t.Fatalf("Run() error = %v, want ErrInvalidTerminal + ErrInvalidStatus", runErr)
			}

			// Exercise Read path independently with hand-encoded wire frames.
			var frames []Frame
			seq := 1
			factCount := 0
			if tc.emitFact {
				f := f1
				frames = append(frames, Frame{Type: FrameFact, Sequence: seq, Fact: &f})
				seq++
				factCount = 1
			}
			for _, s := range tc.statuses {
				st := s
				frames = append(frames, Frame{Type: FrameStatus, Sequence: seq, Status: &st})
				seq++
			}
			term := testTerminal(claim, tc.state)
			term.FactCount = factCount
			term.StatusCount = len(tc.statuses)
			frames = append(frames, Frame{Type: FrameTerminal, Sequence: seq, Terminal: &term})

			raw := encodeLines(t, frames...)
			_, readErr := Read(context.Background(), bytes.NewReader(raw), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
			if !errors.Is(readErr, ErrInvalidTerminal) || !errors.Is(readErr, collector.ErrInvalidStatus) {
				t.Fatalf("Read() error = %v, want ErrInvalidTerminal + ErrInvalidStatus", readErr)
			}
		})
	}
}

func TestClaimBindingRejectsForgedTerminalClaimInRunAndRead(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	claim.ScopeQueries = []collector.ScopeQuery{{Ecosystem: "go", Package: "example.com/p", Version: "1.0.0"}}
	claim.ScopeCVEIDs = []string{"CVE-2026-0001"}

	// Same instant in a different timezone must still match.
	otherTZ := claim
	otherTZ.Deadline = claim.Deadline.In(time.FixedZone("UTC+2", 2*3600))
	termMatch := testTerminal(otherTZ, collector.ResultUnchanged)
	matchWire := encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &termMatch})
	if _, err := Read(context.Background(), bytes.NewReader(matchWire), ReadOptions{
		MaxFrameBytes: DefaultMaxFrameBytes,
		ExpectedClaim: &claim,
	}, nil, nil); err != nil {
		t.Fatalf("Read() with equal instant in another TZ = %v, want nil", err)
	}

	mutations := map[string]func(*collector.Claim){
		"forged fencing_token": func(c *collector.Claim) { c.FencingToken = "forged-fence" },
		"forged work_item_id":  func(c *collector.Claim) { c.WorkItemID = "forged-work" },
		"forged generation_id": func(c *collector.Claim) { c.GenerationID = "forged-gen" },
		"forged scope":         func(c *collector.Claim) { c.Scope.ID = "repo:other/repo" },
		"forged deadline":      func(c *collector.Claim) { c.Deadline = c.Deadline.Add(time.Minute) },
		"forged attempt":       func(c *collector.Claim) { c.Attempt++ },
		"forged scope_queries": func(c *collector.Claim) { c.ScopeQueries = nil },
		"forged scope_cve_ids": func(c *collector.Claim) { c.ScopeCVEIDs = []string{"CVE-2026-9999"} },
	}

	reqBytes := testRequestBytes(t, testRequest(claim))
	for name, mutate := range mutations {
		mutate := mutate
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			forged := claim
			mutate(&forged)

			var out bytes.Buffer
			err := Run(context.Background(), bytes.NewReader(reqBytes), &out, func(_ context.Context, _ collector.Request, _ *Emitter) (Terminal, error) {
				term := testTerminal(forged, collector.ResultUnchanged)
				term.Generation.ID = forged.GenerationID
				return term, nil
			}, RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes})
			if !errors.Is(err, ErrClaimMismatch) {
				t.Fatalf("Run() error = %v, want ErrClaimMismatch", err)
			}
			if out.Len() != 0 {
				t.Fatalf("Run() wrote terminal on claim mismatch: %q", out.String())
			}

			forgedTerm := testTerminal(forged, collector.ResultUnchanged)
			forgedTerm.Generation.ID = forged.GenerationID
			raw := encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &forgedTerm})
			_, readErr := Read(context.Background(), bytes.NewReader(raw), ReadOptions{
				MaxFrameBytes: DefaultMaxFrameBytes,
				ExpectedClaim: &claim,
			}, nil, nil)
			if !errors.Is(readErr, ErrClaimMismatch) {
				t.Fatalf("Read() error = %v, want ErrClaimMismatch", readErr)
			}
		})
	}
}

func TestUntrustedFrameTypeAndStatusClassNotEchoedInErrors(t *testing.T) {
	t.Parallel()

	const canary = "UNTRUSTED-CANARY-VALUE-8842"
	err := Frame{Type: FrameType(canary), Sequence: 1}.Validate()
	if !errors.Is(err, ErrInvalidFrame) || strings.Contains(err.Error(), canary) {
		t.Fatalf("Frame.Validate(untrusted type) = %v, must fail without echoing canary", err)
	}

	err = Frame{Type: FrameStatus, Sequence: 1, Status: &collector.Status{Class: collector.StatusClass(canary)}}.Validate()
	if !errors.Is(err, ErrInvalidFrame) || !errors.Is(err, collector.ErrInvalidStatus) || strings.Contains(err.Error(), canary) {
		t.Fatalf("Frame.Validate(untrusted status class) = %v, must fail without echoing canary", err)
	}

	em, _ := NewEmitter(io.Discard, DefaultMaxFrameBytes)
	err = em.EmitStatus(collector.Status{Class: collector.StatusClass(canary)})
	if !errors.Is(err, ErrInvalidFrame) || strings.Contains(err.Error(), canary) {
		t.Fatalf("EmitStatus(untrusted status class) = %v, must fail without echoing canary", err)
	}

	raw := []byte(`{"type":"` + canary + `","seq":1}` + "\n")
	_, err = Read(context.Background(), bytes.NewReader(raw), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
	if !errors.Is(err, ErrInvalidFrame) || strings.Contains(err.Error(), canary) {
		t.Fatalf("Read(untrusted type) = %v, must fail without echoing canary", err)
	}
}

func TestReadBridgedWithCollectorStreamValidator(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	contract := collector.Contract{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		Facts: []collector.FactDeclaration{{
			Kind:             "git.file",
			SchemaVersions:   []string{"1.0.0"},
			SourceConfidence: []collector.SourceConfidence{collector.SourceConfidenceObserved},
		}},
	}
	validator := collector.NewValidator(contract)

	// Valid stream passes Read + StreamValidator + Finalize.
	reqBytes := testRequestBytes(t, collector.Request{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		Claim:           claim,
		Contract:        contract,
	})
	var wire bytes.Buffer
	if err := Run(context.Background(), bytes.NewReader(reqBytes), &wire, func(_ context.Context, req collector.Request, em *Emitter) (Terminal, error) {
		if err := em.EmitFact(testFact(req.Claim, "main.go", nil)); err != nil {
			return Terminal{}, err
		}
		return testTerminal(req.Claim, collector.ResultComplete), nil
	}, RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	sv, err := validator.NewStreamValidator(claim)
	if err != nil {
		t.Fatalf("NewStreamValidator() = %v", err)
	}
	term, err := Read(context.Background(), &wire, ReadOptions{
		MaxFrameBytes: DefaultMaxFrameBytes,
		ExpectedClaim: &claim,
	}, sv.ValidateFact, sv.ValidateStatus)
	if err != nil {
		t.Fatalf("Read() with StreamValidator = %v", err)
	}
	report, err := sv.Finalize(term.State, term.Generation)
	if err != nil {
		t.Fatalf("Finalize() = %v", err)
	}
	if report.FactCount != 1 || report.DuplicateCount != 0 {
		t.Fatalf("report = %+v, want FactCount=1", report)
	}

	// Zero-value Fact{} on wire fails closed inside Read via sv.ValidateFact.
	emptyFact := collector.Fact{}
	term1 := testTerminal(claim, collector.ResultComplete)
	term1.FactCount = 1
	badWire := encodeLines(t,
		Frame{Type: FrameFact, Sequence: 1, Fact: &emptyFact},
		Frame{Type: FrameTerminal, Sequence: 2, Terminal: &term1},
	)
	sv2, err := validator.NewStreamValidator(claim)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(context.Background(), bytes.NewReader(badWire), ReadOptions{
		MaxFrameBytes: DefaultMaxFrameBytes,
		ExpectedClaim: &claim,
	}, sv2.ValidateFact, sv2.ValidateStatus); !errors.Is(err, collector.ErrInvalidFact) {
		t.Fatalf("Read(zero Fact{}) with StreamValidator = %v, want ErrInvalidFact", err)
	}
}
