// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

func encodeLines(t *testing.T, frames ...Frame) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, f := range frames {
		if err := enc.Encode(f); err != nil {
			t.Fatalf("encode frame: %v", err)
		}
	}
	return buf.Bytes()
}

func TestFrameAndTerminalValidation(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	f := testFact(claim, "k1", nil)
	s := collector.Status{Class: collector.StatusProgress}
	term := testTerminal(claim, collector.ResultComplete)

	// Positive cases.
	for _, frame := range []Frame{
		{Type: FrameFact, Sequence: 1, Fact: &f},
		{Type: FrameStatus, Sequence: 2, Status: &s},
		{Type: FrameTerminal, Sequence: 3, Terminal: &term},
	} {
		if err := frame.Validate(); err != nil {
			t.Fatalf("Frame.Validate(%s) = %v, want nil", frame.Type, err)
		}
	}

	// Negative Frame cases.
	frameCases := map[string]Frame{
		"zero seq":              {Type: FrameFact, Sequence: 0, Fact: &f},
		"unknown type":          {Type: FrameType("bogus"), Sequence: 1},
		"fact missing":          {Type: FrameFact, Sequence: 1},
		"fact with status":      {Type: FrameFact, Sequence: 1, Fact: &f, Status: &s},
		"status missing":        {Type: FrameStatus, Sequence: 1},
		"status with fact":      {Type: FrameStatus, Sequence: 1, Status: &s, Fact: &f},
		"status bad class":      {Type: FrameStatus, Sequence: 1, Status: &collector.Status{Class: "weird"}},
		"failure missing class": {Type: FrameStatus, Sequence: 1, Status: &collector.Status{Class: collector.StatusFailure}},
		"status negative count": {Type: FrameStatus, Sequence: 1, Status: &collector.Status{Class: collector.StatusProgress, FactCount: -1}},
		"terminal missing":      {Type: FrameTerminal, Sequence: 1},
		"terminal with fact":    {Type: FrameTerminal, Sequence: 1, Terminal: &term, Fact: &f},
	}
	for name, candidate := range frameCases {
		candidate := candidate
		t.Run("frame/"+name, func(t *testing.T) {
			t.Parallel()
			if err := candidate.Validate(); !errors.Is(err, ErrInvalidFrame) {
				t.Fatalf("Validate() = %v, want ErrInvalidFrame", err)
			}
		})
	}

	// Negative Terminal cases.
	const credSentinel = "EMBEDDED-CRED-SENTINEL-9001"
	type structWithSecret struct {
		Password string `json:"password"`
	}
	termCases := map[string]struct {
		mutate  func(*Terminal)
		wantErr error
	}{
		"wrong protocol": {
			mutate:  func(tm *Terminal) { tm.ProtocolVersion = collector.ProtocolVersionV1Alpha3 },
			wantErr: collector.ErrUnsupportedProtocol,
		},
		"invalid state": {
			mutate:  func(tm *Terminal) { tm.State = collector.ResultState("bogus") },
			wantErr: collector.ErrInvalidStatus,
		},
		"invalid claim": {
			mutate:  func(tm *Terminal) { tm.Claim.WorkItemID = "" },
			wantErr: collector.ErrInvalidClaim,
		},
		"blank generation id": {
			mutate:  func(tm *Terminal) { tm.Generation.ID = "" },
			wantErr: collector.ErrInvalidClaim,
		},
		"zero generation observed_at": {
			mutate:  func(tm *Terminal) { tm.Generation.ObservedAt = time.Time{} },
			wantErr: collector.ErrInvalidClaim,
		},
		"generation id mismatch": {
			mutate:  func(tm *Terminal) { tm.Generation.ID = "gen-other" },
			wantErr: collector.ErrInvalidClaim,
		},
		"negative fact_count": {
			mutate:  func(tm *Terminal) { tm.FactCount = -1 },
			wantErr: ErrInvalidTerminal,
		},
		"negative status_count": {
			mutate:  func(tm *Terminal) { tm.StatusCount = -1 },
			wantErr: ErrInvalidTerminal,
		},
		"unchanged with facts": {
			mutate:  func(tm *Terminal) { tm.State = collector.ResultUnchanged; tm.FactCount = 1 },
			wantErr: collector.ErrInvalidStatus,
		},
		"retryable with facts": {
			mutate:  func(tm *Terminal) { tm.State = collector.ResultRetryable; tm.FactCount = 1 },
			wantErr: collector.ErrInvalidStatus,
		},
		"terminal with facts": {
			mutate:  func(tm *Terminal) { tm.State = collector.ResultTerminal; tm.FactCount = 1 },
			wantErr: collector.ErrInvalidStatus,
		},
		"sensitive metadata key": {
			mutate:  func(tm *Terminal) { tm.Metadata = map[string]any{"api_token": credSentinel} },
			wantErr: collector.ErrSensitivePayloadKey,
		},
		"nested sensitive struct in metadata": {
			mutate:  func(tm *Terminal) { tm.Metadata = map[string]any{"nested": structWithSecret{Password: credSentinel}} },
			wantErr: collector.ErrSensitivePayloadKey,
		},
		"nested sensitive typed map in metadata": {
			mutate: func(tm *Terminal) {
				tm.Metadata = map[string]any{"list": []map[string]string{{"secret": credSentinel}}}
			},
			wantErr: collector.ErrSensitivePayloadKey,
		},
		"unserializable metadata": {
			mutate:  func(tm *Terminal) { tm.Metadata = map[string]any{"bad": make(chan int)} },
			wantErr: collector.ErrInvalidPayload,
		},
		"oversized metadata": {
			mutate: func(tm *Terminal) {
				tm.Metadata = map[string]any{"blob": strings.Repeat("x", int(MaxTerminalMetadataBytes)+16)}
			},
			wantErr: collector.ErrInvalidPayload,
		},
	}
	for name, tc := range termCases {
		tc := tc
		t.Run("terminal/"+name, func(t *testing.T) {
			t.Parallel()
			candidate := testTerminal(claim, collector.ResultComplete)
			tc.mutate(&candidate)
			err := candidate.Validate()
			if !errors.Is(err, ErrInvalidTerminal) || !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate() = %v, want ErrInvalidTerminal + %v", err, tc.wantErr)
			}
			if strings.Contains(err.Error(), credSentinel) {
				t.Fatalf("error leaked credential sentinel: %v", err)
			}
		})
	}
}

// infiniteLineReader produces an unbounded stream of 'a' bytes with no newline
// and tracks how many bytes were read so tests can prove Read fails closed
// without OOMing or draining the stream.
type infiniteLineReader struct {
	bytesRead int64
}

func (r *infiniteLineReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'a'
	}
	r.bytesRead += int64(len(p))
	return len(p), nil
}

func TestReadLargeFrameExceedsScanner64KiBAndHugeLineFailsClosedWithoutOOM(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	// 200 KiB payload > bufio.Scanner's 64 KiB default token limit.
	bigBlob := strings.Repeat("z", 200*1024)
	bigFact := testFact(claim, "big-file", map[string]any{"content": bigBlob})
	term := testTerminal(claim, collector.ResultComplete)
	term.FactCount = 1

	streamBytes := encodeLines(t,
		Frame{Type: FrameFact, Sequence: 1, Fact: &bigFact},
		Frame{Type: FrameTerminal, Sequence: 2, Terminal: &term},
	)

	var gotBlob string
	gotTerm, err := Read(context.Background(), bytes.NewReader(streamBytes), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(f collector.Fact) error {
			gotBlob, _ = f.Payload["content"].(string)
			return nil
		},
		nil,
	)
	if err != nil {
		t.Fatalf("Read(200KiB frame) error = %v", err)
	}
	if gotTerm.FactCount != 1 || gotBlob != bigBlob {
		t.Fatalf("large frame corrupted: len=%d want=%d", len(gotBlob), len(bigBlob))
	}

	// Hostile infinite line with no newline fails closed quickly without OOM.
	const limit int64 = 128 << 10
	inf := &infiniteLineReader{}
	_, err = Read(context.Background(), inf, ReadOptions{MaxFrameBytes: limit}, nil, nil)
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("infinite line error = %v, want ErrFrameTooLarge", err)
	}
	// Should read at most limit + one 64 KiB read buffer chunk.
	if inf.bytesRead > limit+2*maxReadBufferBytes {
		t.Fatalf("infinite line read %d bytes before failing, want bounded near %d", inf.bytesRead, limit)
	}
}

func TestReadFailureMatrix(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	f1 := testFact(claim, "k1", nil)
	f2 := testFact(claim, "k2", nil)
	s1 := collector.Status{Class: collector.StatusProgress}
	term0 := testTerminal(claim, collector.ResultUnchanged)
	term1 := testTerminal(claim, collector.ResultComplete)
	term1.FactCount = 1

	termLine := encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &term0})
	// Valid terminal without trailing newline at EOF is accepted.
	noNL := bytes.TrimSuffix(termLine, []byte("\n"))
	if got, err := Read(context.Background(), bytes.NewReader(noNL), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil); err != nil || got.State != collector.ResultUnchanged {
		t.Fatalf("terminal without trailing newline: got=%+v err=%v", got, err)
	}

	cases := map[string]struct {
		input   []byte
		opts    ReadOptions
		wantErr error
	}{
		"empty stream": {
			input:   nil,
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrMissingTerminal,
		},
		"eof before terminal": {
			input:   encodeLines(t, Frame{Type: FrameFact, Sequence: 1, Fact: &f1}),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrMissingTerminal,
		},
		"trailing frame after terminal": {
			input: encodeLines(t,
				Frame{Type: FrameTerminal, Sequence: 1, Terminal: &term0},
				Frame{Type: FrameFact, Sequence: 2, Fact: &f1},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrTrailingFrame,
		},
		"trailing blank line after terminal": {
			input:   append(append([]byte{}, termLine...), '\n'),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrTrailingFrame,
		},
		"sequence starts at 0": {
			input:   encodeLines(t, Frame{Type: FrameTerminal, Sequence: 0, Terminal: &term0}),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrSequenceMismatch,
		},
		"sequence skipped": {
			input: encodeLines(t,
				Frame{Type: FrameFact, Sequence: 1, Fact: &f1},
				Frame{Type: FrameTerminal, Sequence: 3, Terminal: &term1},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrSequenceMismatch,
		},
		"sequence duplicate": {
			input: encodeLines(t,
				Frame{Type: FrameFact, Sequence: 1, Fact: &f1},
				Frame{Type: FrameTerminal, Sequence: 1, Terminal: &term1},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrSequenceMismatch,
		},
		"sequence reordered": {
			input: encodeLines(t,
				Frame{Type: FrameFact, Sequence: 2, Fact: &f2},
				Frame{Type: FrameFact, Sequence: 1, Fact: &f1},
				Frame{Type: FrameTerminal, Sequence: 3, Terminal: &term1},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrSequenceMismatch,
		},
		"fact count mismatch too low": {
			input: encodeLines(t,
				Frame{Type: FrameFact, Sequence: 1, Fact: &f1},
				Frame{Type: FrameFact, Sequence: 2, Fact: &f2},
				Frame{Type: FrameTerminal, Sequence: 3, Terminal: &term1},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrCountMismatch,
		},
		"fact count mismatch too high": {
			input:   encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &term1}),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrCountMismatch,
		},
		"status count mismatch": {
			input: encodeLines(t,
				Frame{Type: FrameStatus, Sequence: 1, Status: &s1},
				Frame{Type: FrameTerminal, Sequence: 2, Terminal: &term0},
			),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrCountMismatch,
		},
		"blank line": {
			input:   append([]byte("\n"), termLine...),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrInvalidFrame,
		},
		"null line": {
			input:   []byte("null\n"),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrInvalidFrame,
		},
		"unknown field on frame": {
			input:   []byte(`{"type":"terminal","seq":1,"extra":true}` + "\n"),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrInvalidFrame,
		},
		"two json objects on one line": {
			input:   append(bytes.TrimSuffix(termLine, []byte("\n")), termLine...),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: ErrInvalidFrame,
		},
		"frame exceeds max bytes": {
			input:   termLine,
			opts:    ReadOptions{MaxFrameBytes: int64(len(termLine)) - 1},
			wantErr: ErrFrameTooLarge,
		},
		"sensitive metadata on wire": {
			input: func() []byte {
				bad := testTerminal(claim, collector.ResultUnchanged)
				bad.Metadata = map[string]any{"password": "SECRET"}
				return encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &bad})
			}(),
			opts:    ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
			wantErr: collector.ErrSensitivePayloadKey,
		},
	}

	for name, tc := range cases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := Read(context.Background(), bytes.NewReader(tc.input), tc.opts, nil, nil)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestReadOptionsCallbacksCancellationAndReaderErrors(t *testing.T) {
	t.Parallel()

	claim := testClaim()
	f1 := testFact(claim, "k1", nil)
	s1 := collector.Status{Class: collector.StatusProgress}
	term := testTerminal(claim, collector.ResultComplete)
	term.FactCount = 1
	term.StatusCount = 1
	wire := encodeLines(t,
		Frame{Type: FrameFact, Sequence: 1, Fact: &f1},
		Frame{Type: FrameStatus, Sequence: 2, Status: &s1},
		Frame{Type: FrameTerminal, Sequence: 3, Terminal: &term},
	)

	// Invalid options.
	var nilCtx context.Context
	if _, err := Read(nilCtx, bytes.NewReader(wire), ReadOptions{MaxFrameBytes: 4096}, nil, nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil ctx = %v", err)
	}
	if _, err := Read(context.Background(), nil, ReadOptions{MaxFrameBytes: 4096}, nil, nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("nil reader = %v", err)
	}
	if _, err := Read(context.Background(), bytes.NewReader(wire), ReadOptions{MaxFrameBytes: 0}, nil, nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("zero limit = %v", err)
	}
	if _, err := Read(context.Background(), bytes.NewReader(wire), ReadOptions{MaxFrameBytes: math.MaxInt64}, nil, nil); !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("maxint64 limit = %v", err)
	}

	// Pre-canceled context.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Read(canceledCtx, bytes.NewReader(wire), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil); !errors.Is(err, ErrCanceled) {
		t.Fatalf("canceled ctx = %v", err)
	}

	// Mid-stream cancellation.
	midCtx, midCancel := context.WithCancel(context.Background())
	_, err := Read(midCtx, bytes.NewReader(wire), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(collector.Fact) error {
			midCancel()
			return nil
		},
		nil,
	)
	if !errors.Is(err, ErrCanceled) {
		t.Fatalf("mid-stream cancel = %v, want ErrCanceled", err)
	}

	// Fact callback error propagates wrapped.
	boom := errors.New("downstream channel closed")
	_, err = Read(context.Background(), bytes.NewReader(wire), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		func(collector.Fact) error { return boom },
		nil,
	)
	if !errors.Is(err, boom) {
		t.Fatalf("fact callback error = %v, want %v", err, boom)
	}

	// Status callback error propagates wrapped.
	_, err = Read(context.Background(), bytes.NewReader(wire), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes},
		nil,
		func(collector.Status) error { return boom },
	)
	if !errors.Is(err, boom) {
		t.Fatalf("status callback error = %v, want %v", err, boom)
	}

	// Reader I/O error returns ErrReadFailed.
	if _, err := Read(context.Background(), errReader{err: errors.New("broken pipe")}, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil); !errors.Is(err, ErrReadFailed) {
		t.Fatalf("reader error = %v, want ErrReadFailed", err)
	}

	// Reader I/O error right after terminal newline returns ErrReadFailed.
	termOnly := encodeLines(t, Frame{Type: FrameTerminal, Sequence: 1, Terminal: &Terminal{
		ProtocolVersion: collector.ProtocolVersionV1Alpha4,
		State:           collector.ResultUnchanged,
		Claim:           claim,
		Generation:      collector.Generation{ID: claim.GenerationID, ObservedAt: time.Now().UTC()},
	}})
	r := &concatErrReader{data: termOnly, err: errors.New("pipe reset")}
	if _, err := Read(context.Background(), r, ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil); !errors.Is(err, ErrReadFailed) {
		t.Fatalf("post-terminal reader error = %v, want ErrReadFailed", err)
	}
}

type concatErrReader struct {
	data []byte
	err  error
}

func (r *concatErrReader) Read(p []byte) (int, error) {
	if len(r.data) > 0 {
		n := copy(p, r.data)
		r.data = r.data[n:]
		return n, nil
	}
	return 0, r.err
}
