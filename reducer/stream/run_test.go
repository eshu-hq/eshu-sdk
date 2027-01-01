// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

func runOpts() RunOptions {
	return RunOptions{MaxRequestBytes: DefaultMaxRequestBytes, MaxFrameBytes: DefaultMaxFrameBytes}
}

func marshalRequest(t *testing.T, req reducer.Request) *bytes.Reader {
	t.Helper()
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(raw)
}

func echoHandler(_ context.Context, req reducer.Request, e *Emitter) (Terminal, error) {
	if err := e.EmitNode(testNode("n-" + req.Facts[0].StableKey)); err != nil {
		return Terminal{}, err
	}
	return Terminal{ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateComplete,
		Claim: req.Claim, Generation: reducer.Generation{ID: req.Claim.GenerationID}}, nil
}

func TestRunRoundTripsThroughRead(t *testing.T) {
	t.Parallel()
	req := testRequest()
	var out bytes.Buffer
	if err := Run(t.Context(), marshalRequest(t, req), &out, echoHandler, runOpts()); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var seen []reducer.Intent
	term, err := Read(t.Context(), &out, ReadOptions{
		MaxFrameBytes: DefaultMaxFrameBytes, ExpectedClaim: &req.Claim, Quotas: &req.Quotas, Contract: &req.Contract,
	}, func(in reducer.Intent) error { seen = append(seen, in); return nil }, nil)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if term.State != reducer.StateComplete || term.IntentCount != 1 || len(seen) != 1 {
		t.Fatalf("terminal %+v, intents %d", term, len(seen))
	}
}

func TestRunRejectsBadInputs(t *testing.T) {
	t.Parallel()
	good := func() *bytes.Reader { return marshalRequest(t, testRequest()) }
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired := testRequest()
	expired.Claim.Deadline = time.Now().Add(-time.Minute)
	invalid := testRequest()
	invalid.GrantID = ""
	unknown := strings.Replace(string(mustJSON(t, testRequest())), `"grant_id"`, `"dsn":"x","grant_id"`, 1)
	tests := []struct {
		name string
		ctx  context.Context
		in   *bytes.Reader
		opts RunOptions
		want error
	}{
		{"canceled", canceled, good(), runOpts(), ErrCanceled},
		{"nil handler budget", t.Context(), good(), RunOptions{MaxFrameBytes: 1}, ErrInvalidOptions},
		{"too large", t.Context(), good(), RunOptions{MaxRequestBytes: 10, MaxFrameBytes: 1 << 20}, ErrRequestTooLarge},
		{"expired", t.Context(), marshalRequest(t, expired), runOpts(), ErrDeadlineExpired},
		{"invalid request", t.Context(), marshalRequest(t, invalid), runOpts(), ErrInvalidRequest},
		{"unknown field", t.Context(), bytes.NewReader([]byte(unknown)), runOpts(), ErrInvalidRequest},
		{"not json", t.Context(), bytes.NewReader([]byte("nope")), runOpts(), ErrInvalidRequest},
		{"null", t.Context(), bytes.NewReader([]byte("null")), runOpts(), ErrInvalidRequest},
		{"trailing", t.Context(), bytes.NewReader(append(mustJSON(t, testRequest()), []byte(` {}`)...)), runOpts(), ErrInvalidRequest},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		if err := Run(tt.ctx, tt.in, &out, echoHandler, tt.opts); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
		if out.Len() != 0 {
			t.Errorf("%s: a rejected run must write nothing", tt.name)
		}
	}
	var out bytes.Buffer
	for name, err := range map[string]error{
		"nil ctx":    Run(nil, good(), &out, echoHandler, runOpts()), //nolint:staticcheck // nil ctx is the case under test
		"nil reader": Run(t.Context(), nil, &out, echoHandler, runOpts()),
		"nil writer": Run(t.Context(), good(), nil, echoHandler, runOpts()),
		"nil func":   Run(t.Context(), good(), &out, nil, runOpts()),
	} {
		if !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRunHandlerOutcomes(t *testing.T) {
	t.Parallel()
	failing := func(context.Context, reducer.Request, *Emitter) (Terminal, error) {
		return Terminal{}, errors.New("secret provider detail")
	}
	wrongClaim := func(_ context.Context, req reducer.Request, _ *Emitter) (Terminal, error) {
		term := testTerminal(reducer.StateComplete)
		term.Claim = req.Claim
		term.Claim.WorkItemID = "other"
		return term, nil
	}
	slow := func(ctx context.Context, req reducer.Request, _ *Emitter) (Terminal, error) {
		<-ctx.Done()
		return Terminal{ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateComplete, Claim: req.Claim}, nil
	}
	short := testRequest()
	short.Claim.Deadline = time.Now().Add(40 * time.Millisecond)
	tests := []struct {
		name    string
		req     reducer.Request
		handler Handler
		want    error
	}{
		{"handler error", testRequest(), failing, ErrHandlerFailed},
		{"claim mismatch", testRequest(), wrongClaim, ErrClaimMismatch},
		{"deadline during handler", short, slow, ErrCanceled},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		err := Run(t.Context(), marshalRequest(t, tt.req), &out, tt.handler, runOpts())
		if !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
		if strings.Contains(fmtErr(err), "secret provider detail") {
			t.Errorf("%s: handler error text leaked: %v", tt.name, err)
		}
		if strings.Contains(out.String(), `"terminal"`) {
			t.Errorf("%s: no terminal frame may be written on failure", tt.name)
		}
	}
}

func fmtErr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestRunEnforcesRequestContractOnHandlerIntents(t *testing.T) {
	t.Parallel()
	handler := func(_ context.Context, req reducer.Request, e *Emitter) (Terminal, error) {
		undeclared := testNode("n1")
		undeclared.Label = "Database"
		if err := e.EmitNode(undeclared); !errors.Is(err, reducer.ErrUndeclaredSurface) {
			return Terminal{}, errors.New("expected the request contract to reject the label")
		}
		return Terminal{ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateComplete,
			Claim: req.Claim, Generation: reducer.Generation{ID: req.Claim.GenerationID}}, nil
	}
	var out bytes.Buffer
	if err := Run(t.Context(), marshalRequest(t, testRequest()), &out, handler, runOpts()); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestDecodeRequest(t *testing.T) {
	t.Parallel()
	req, err := DecodeRequest(mustJSON(t, testRequest()))
	if err != nil || req.GrantID != "grant-1" {
		t.Fatalf("DecodeRequest: %v %+v", err, req)
	}
	if _, err := DecodeRequest([]byte(`{"protocol_version":"reducer-sdk/v1alpha1"}`)); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("incomplete request: %v", err)
	}
}
