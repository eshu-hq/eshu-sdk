// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// terminalJSON renders a valid complete terminal as a JSON object with the
// named keys removed.
func terminalJSON(t *testing.T, drop ...string) []byte {
	t.Helper()
	raw, err := json.Marshal(testTerminal(testClaim(), collector.ResultComplete))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, key := range drop {
		delete(doc, key)
	}
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// terminalStream renders a one-frame stream whose terminal payload lacks the
// named JSON keys.
func terminalStream(t *testing.T, drop ...string) io.Reader {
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

func TestTerminalDecodeRequiresBothCounts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		drop []string
	}{
		{"fact_count", []string{"fact_count"}},
		{"status_count", []string{"status_count"}},
		{"both", []string{"fact_count", "status_count"}},
	}
	for _, tt := range tests {
		var term Terminal
		if err := json.Unmarshal(terminalJSON(t, tt.drop...), &term); err != nil {
			t.Fatalf("%s: decode: %v", tt.name, err)
		}
		if err := term.Validate(); !errors.Is(err, ErrInvalidTerminal) {
			t.Errorf("%s: Terminal.Validate err = %v, want ErrInvalidTerminal", tt.name, err)
		}
		frame := Frame{Type: FrameTerminal, Sequence: 1, Terminal: &term}
		if err := frame.Validate(); !errors.Is(err, ErrInvalidTerminal) {
			t.Errorf("%s: Frame.Validate err = %v, want ErrInvalidTerminal", tt.name, err)
		}
		_, err := Read(t.Context(), terminalStream(t, tt.drop...), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
		if !errors.Is(err, ErrInvalidTerminal) {
			t.Errorf("%s: Read err = %v, want ErrInvalidTerminal", tt.name, err)
		}
	}
}

func TestTerminalDecodeRejectsNullCounts(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"fact_count", "status_count"} {
		var doc map[string]any
		if err := json.Unmarshal(terminalJSON(t), &doc); err != nil {
			t.Fatal(err)
		}
		doc[field] = nil
		rawTerm, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		var term Terminal
		if err := json.Unmarshal(rawTerm, &term); err != nil {
			t.Fatalf("%s=null: decode: %v", field, err)
		}
		if err := term.Validate(); !errors.Is(err, ErrInvalidTerminal) {
			t.Errorf("%s=null: Validate err = %v, want ErrInvalidTerminal", field, err)
		}

		rawFrame, err := json.Marshal(map[string]any{"type": "terminal", "seq": 1, "terminal": doc})
		if err != nil {
			t.Fatal(err)
		}
		_, err = Read(t.Context(), bytes.NewReader(append(rawFrame, '\n')), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
		if !errors.Is(err, ErrInvalidTerminal) {
			t.Errorf("Read with null %s: err = %v, want ErrInvalidTerminal", field, err)
		}
	}
}

func TestTerminalDecodeAcceptsExplicitZeroCounts(t *testing.T) {
	t.Parallel()
	var term Terminal
	if err := json.Unmarshal(terminalJSON(t), &term); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if err := term.Validate(); err != nil {
		t.Errorf("explicit zero counts rejected: %v", err)
	}
	if err := testTerminal(testClaim(), collector.ResultComplete).Validate(); err != nil {
		t.Errorf("Go-constructed terminal with zero counts rejected: %v", err)
	}
	got, err := Read(t.Context(), terminalStream(t), ReadOptions{MaxFrameBytes: DefaultMaxFrameBytes}, nil, nil)
	if err != nil {
		t.Fatalf("empty complete stream with explicit zero counts: %v", err)
	}
	if got.FactCount != 0 || got.StatusCount != 0 {
		t.Errorf("counts = %d/%d, want 0/0", got.FactCount, got.StatusCount)
	}
}

func TestTerminalDecodeIsStrict(t *testing.T) {
	t.Parallel()
	var term Terminal
	if err := json.Unmarshal([]byte(`{"fact_count":0,"status_count":0,"extra":1}`), &term); err == nil {
		t.Error("an unknown terminal key must be rejected")
	}
	if err := json.Unmarshal([]byte(`{"fact_count":"x","status_count":0}`), &term); err == nil {
		t.Error("a non-integer count must be rejected")
	}
}

func TestTerminalMarshalKeepsExplicitZeroCounts(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(testTerminal(testClaim(), collector.ResultComplete))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"fact_count":0`, `"status_count":0`} {
		if !bytes.Contains(raw, []byte(key)) {
			t.Errorf("encoded terminal lacks explicit %s: %s", key, raw)
		}
	}
}

// TestV1Alpha4SchemaRequiresTerminalCounts pins the schema side of the same
// rule: the committed schema lists both counts as required, matching the Go
// decoder that rejects a terminal payload omitting either one.
func TestV1Alpha4SchemaRequiresTerminalCounts(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "schema", "collector-sdk-v1alpha4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	terminal := doc["$defs"].(map[string]any)["terminal"].(map[string]any)
	var required []string
	for _, name := range terminal["required"].([]any) {
		required = append(required, name.(string))
	}
	for _, field := range []string{"fact_count", "status_count"} {
		if !slices.Contains(required, field) {
			t.Errorf("schema terminal.required = %v, want it to contain %s", required, field)
		}
	}
}
