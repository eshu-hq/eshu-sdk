// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

func readOpts() ReadOptions { return ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes} }

func completeTerminal(intents, statuses int) Terminal {
	term := testTerminal(reducer.StateComplete)
	term.IntentCount, term.StatusCount = intents, statuses
	return term
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestReadDeliversIntentsAndStatuses(t *testing.T) {
	t.Parallel()
	in := encodeFrames(t,
		nodeFrame(1, testNode("n1")),
		statusFrame(2, reducer.Status{Class: reducer.StatusProgress}),
		terminalFrame(3, completeTerminal(1, 1)),
	)
	var intents, statuses int
	term, err := Read(t.Context(), in, readOpts(),
		func(reducer.Intent) error { intents++; return nil },
		func(reducer.Status) error { statuses++; return nil })
	if err != nil || intents != 1 || statuses != 1 || term.IntentCount != 1 {
		t.Fatalf("Read: %v intents=%d statuses=%d", err, intents, statuses)
	}
}

func TestReadRejectsBrokenStreams(t *testing.T) {
	t.Parallel()
	n1, n2 := testNode("n1"), testNode("n2")
	dupA, dupB := testNode("same"), testNode("same")
	stray := encodeFrames(t, nodeFrame(1, n1), terminalFrame(2, completeTerminal(1, 0)))
	stray.WriteString("{}\n")
	tests := []struct {
		name string
		in   io.Reader
		opts ReadOptions
		want error
	}{
		{"empty", strings.NewReader(""), readOpts(), ErrMissingTerminal},
		{"no terminal", encodeFrames(t, nodeFrame(1, n1)), readOpts(), ErrMissingTerminal},
		{"seq gap", encodeFrames(t, nodeFrame(2, n1)), readOpts(), ErrSequenceMismatch},
		{"seq replay", encodeFrames(t, nodeFrame(1, n1), nodeFrame(1, n2)), readOpts(), ErrSequenceMismatch},
		{"count mismatch", encodeFrames(t, nodeFrame(1, n1), terminalFrame(2, completeTerminal(2, 0))), readOpts(), ErrCountMismatch},
		{"status count mismatch", encodeFrames(t, terminalFrame(1, completeTerminal(0, 3))), readOpts(), ErrCountMismatch},
		{"duplicate key", encodeFrames(t, nodeFrame(1, dupA), nodeFrame(2, dupB)), readOpts(), reducer.ErrDuplicateIdempotencyKey},
		{"invalid json", strings.NewReader("not json\n"), readOpts(), ErrInvalidFrame},
		{"unknown field", strings.NewReader(`{"type":"status","seq":1,"status":{"class":"progress"},"sql":"x"}` + "\n"), readOpts(), ErrInvalidFrame},
		{"trailing value on line", strings.NewReader(`{"type":"status","seq":1,"status":{"class":"progress"}} {}` + "\n"), readOpts(), ErrInvalidFrame},
		{"null frame", strings.NewReader("null\n"), readOpts(), ErrInvalidFrame},
		{"invalid frame", strings.NewReader(`{"type":"node_intent","seq":1}` + "\n"), readOpts(), ErrInvalidFrame},
		{"trailing frame", stray, readOpts(), ErrTrailingFrame},
		{"too large", encodeFrames(t, nodeFrame(1, n1)), ReadOptions{MaxFrameBytes: 50}, ErrFrameTooLarge},
		{"read failure", errReader{}, readOpts(), ErrReadFailed},
		{"terminal omits intent_count", terminalLine(t, "intent_count"), readOpts(), ErrInvalidTerminal},
		{"terminal omits status_count", terminalLine(t, "status_count"), readOpts(), ErrInvalidTerminal},
		{"terminal omits both counts", terminalLine(t, "intent_count", "status_count"), readOpts(), ErrInvalidTerminal},
		{"retryable needs failure", encodeFrames(t, terminalFrame(1, Terminal{
			ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateRetryable,
			Claim: testClaim(), Generation: reducer.Generation{ID: "gen-1"},
		})), readOpts(), reducer.ErrInvalidStatus},
	}
	for _, tt := range tests {
		if _, err := Read(t.Context(), tt.in, tt.opts, nil, nil); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestReadBindsClaimQuotaAndSurface(t *testing.T) {
	t.Parallel()
	other := testClaim()
	other.WorkItemID = "other"
	stream := func() *bytes.Buffer {
		return encodeFrames(t, nodeFrame(1, testNode("n1")), nodeFrame(2, testNode("n2")),
			terminalFrame(3, completeTerminal(2, 0)))
	}
	if _, err := Read(t.Context(), stream(), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes, ExpectedClaim: &other}, nil, nil); !errors.Is(err, ErrClaimMismatch) {
		t.Errorf("claim: %v", err)
	}
	tight := reducer.Quotas{MaxFactsPerGeneration: 1, MaxIntentsPerClaim: 1, MaxBytesPerIntent: 4096}
	if _, err := Read(t.Context(), stream(), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes, Quotas: &tight}, nil, nil); !errors.Is(err, reducer.ErrQuotaExceeded) {
		t.Errorf("quota: %v", err)
	}
	narrow := testContract()
	narrow.Labels = []string{"Workload"}
	if _, err := Read(t.Context(), stream(), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes, Contract: &narrow}, nil, nil); !errors.Is(err, reducer.ErrUndeclaredSurface) {
		t.Errorf("surface: %v", err)
	}
}

func TestReadCallbackErrorsAndOptions(t *testing.T) {
	t.Parallel()
	boom := errors.New("callback failed")
	in := func() *bytes.Buffer {
		return encodeFrames(t, nodeFrame(1, testNode("n1")),
			statusFrame(2, reducer.Status{Class: reducer.StatusProgress}), terminalFrame(3, completeTerminal(1, 1)))
	}
	if _, err := Read(t.Context(), in(), readOpts(), func(reducer.Intent) error { return boom }, nil); !errors.Is(err, boom) {
		t.Errorf("intent callback: %v", err)
	}
	if _, err := Read(t.Context(), in(), readOpts(), nil, func(reducer.Status) error { return boom }); !errors.Is(err, boom) {
		t.Errorf("status callback: %v", err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Read(canceled, in(), readOpts(), nil, nil); !errors.Is(err, ErrCanceled) {
		t.Errorf("canceled: %v", err)
	}
	cancelMid, cancelFn := context.WithCancel(t.Context())
	_, err := Read(cancelMid, in(), readOpts(), func(reducer.Intent) error { cancelFn(); return nil }, nil)
	if !errors.Is(err, ErrCanceled) {
		t.Errorf("canceled mid-stream: %v", err)
	}
	var nilCtx context.Context
	for name, err := range map[string]error{
		"nil ctx":     func() error { _, e := Read(nilCtx, in(), readOpts(), nil, nil); return e }(),
		"nil reader":  func() error { _, e := Read(t.Context(), nil, readOpts(), nil, nil); return e }(),
		"zero budget": func() error { _, e := Read(t.Context(), in(), ReadOptions{}, nil, nil); return e }(),
		"max int64": func() error {
			_, e := Read(t.Context(), in(), ReadOptions{MaxFrameBytes: 1<<63 - 1}, nil, nil)
			return e
		}(),
	} {
		if !errors.Is(err, ErrInvalidOptions) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestReadHandlesLongLinesAndNoFinalNewline(t *testing.T) {
	t.Parallel()
	big := testNode("big")
	big.Properties = map[string]any{"note": strings.Repeat("x", 200<<10)}
	in := encodeFrames(t, nodeFrame(1, big), terminalFrame(2, completeTerminal(1, 0)))
	if _, err := Read(t.Context(), in, ReadOptions{MaxFrameBytes: 1 << 20}, nil, nil); err != nil {
		t.Fatalf("long line across buffer refills: %v", err)
	}
	last := strings.TrimRight(encodeFrames(t, terminalFrame(1, completeTerminal(0, 0))).String(), "\n")
	if _, err := Read(t.Context(), strings.NewReader(last), readOpts(), nil, nil); err != nil {
		t.Fatalf("terminal without trailing newline: %v", err)
	}
}

func TestReadBufferSize(t *testing.T) {
	t.Parallel()
	if readBufferSize(100) != 101 || readBufferSize(1<<30) != maxReadBufferBytes {
		t.Fatal("read buffer must be min(frame+1, cap)")
	}
}

// terminalLine renders a one-frame stream whose terminal payload lacks the
// named JSON keys.
func terminalLine(t *testing.T, drop ...string) io.Reader {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(terminalJSON(t, drop...), &doc); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{"type": "terminal", "seq": 1, "terminal": doc})
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(append(raw, '\n'))
}

func TestReadAcceptsExplicitZeroCountsOnEmptyStream(t *testing.T) {
	t.Parallel()
	term, err := Read(t.Context(), terminalLine(t), readOpts(), nil, nil)
	if err != nil {
		t.Fatalf("empty complete stream with explicit zero counts: %v", err)
	}
	if term.IntentCount != 0 || term.StatusCount != 0 {
		t.Errorf("counts = %d/%d, want 0/0", term.IntentCount, term.StatusCount)
	}
}
