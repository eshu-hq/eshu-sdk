// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stdio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector"
)

type request struct {
	ProtocolVersion string         `json:"protocol_version"`
	Config          map[string]any `json:"config,omitempty"`
}

func TestDecodeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{name: "one value", input: `{"protocol_version":"p"}` + "\n"},
		{name: "unknown field", input: `{"protocol_version":"p","extra":1}`, wantErr: "decode SDK request: json: unknown field"},
		{name: "malformed", input: `{"protocol_version":`, wantErr: "decode SDK request: "},
		{name: "empty", input: ``, wantErr: "decode SDK request: EOF"},
		{name: "trailing value", input: `{"protocol_version":"p"} {}`, wantErr: "decode SDK request: trailing JSON value"},
		{name: "trailing garbage", input: `{"protocol_version":"p"} {`, wantErr: "decode SDK request trailer: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got request
			err := DecodeRequest(strings.NewReader(tt.input), &got)
			if tt.wantErr == "" {
				if err != nil || got.ProtocolVersion != "p" {
					t.Fatalf("DecodeRequest() = (%+v, %v), want a decoded request", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("DecodeRequest() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestDecodeRequestKeepsWrappedCause(t *testing.T) {
	t.Parallel()

	var got request
	err := DecodeRequest(strings.NewReader(`{"protocol_version":1}`), &got)
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("DecodeRequest() error = %v, want the json type error reachable through %%w", err)
	}
}

func TestDecodeReasonThroughDecodeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      string
		wantReason string
	}{
		{name: "success maps nil to empty", input: `{"protocol_version":"p"}`, wantReason: ""},
		{name: "empty input is EOF", input: ``, wantReason: "malformed JSON"},
		{name: "syntax error", input: `{"protocol_version":`, wantReason: "malformed JSON"},
		{name: "type error", input: `{"protocol_version":1}`, wantReason: "field has the wrong type"},
		{name: "unknown field", input: `{"protocol_version":"p","mystery":1}`, wantReason: "unknown field"},
		{name: "trailing value", input: `{"protocol_version":"p"} {}`, wantReason: "trailing JSON value"},
		{name: "trailing garbage", input: `{"protocol_version":"p"} {`, wantReason: "malformed JSON"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got request
			err := DecodeRequest(strings.NewReader(tt.input), &got)
			if reason := DecodeReason(err); reason != tt.wantReason {
				t.Fatalf("DecodeReason(%v) = %q, want %q", err, reason, tt.wantReason)
			}
		})
	}
}

func TestDecodeReasonTrailingValueErrorContract(t *testing.T) {
	t.Parallel()

	var got request
	err := DecodeRequest(strings.NewReader(`{"protocol_version":"p"} {}`), &got)
	if err == nil || err.Error() != "decode SDK request: trailing JSON value" {
		t.Fatalf("DecodeRequest trailing error = %v, want verbatim legacy message", err)
	}
	if !errors.Is(err, errTrailingJSONValue) {
		t.Fatalf("trailing error %v does not match the sentinel via errors.Is", err)
	}
	wrapped := fmt.Errorf("caller stage: %w", err)
	if !errors.Is(wrapped, errTrailingJSONValue) {
		t.Fatalf("caller-wrapped trailing error lost the sentinel: %v", wrapped)
	}
	if reason := DecodeReason(wrapped); reason != "trailing JSON value" {
		t.Fatalf("DecodeReason(caller-wrapped) = %q, want trailing JSON value", reason)
	}
}

// The attacker string is planted as an unknown field name, a map key, and a
// wrong-typed value so encoding/json embeds it in its own error text;
// DecodeReason must classify without ever echoing it.
func TestDecodeReasonNeverEchoesAttackerInput(t *testing.T) {
	t.Parallel()

	const attacker = "SECRET-ATTACKER"
	approved := map[string]bool{
		"": true, "malformed JSON": true, "field has the wrong type": true,
		"unknown field": true, "trailing JSON value": true,
	}

	type mapBearing struct {
		M map[string]struct {
			N int `json:"n"`
		} `json:"m"`
	}

	produce := map[string]func() error{
		"unknown field name": func() error {
			var got request
			return DecodeRequest(strings.NewReader(`{"`+attacker+`":"x"}`), &got)
		},
		"map key with wrong-typed value": func() error {
			var got mapBearing
			return json.Unmarshal([]byte(`{"m":{"`+attacker+`":{"n":"x"}}}`), &got)
		},
		"wrong-typed secret value": func() error {
			var got request
			return DecodeRequest(strings.NewReader(`{"protocol_version":"`+attacker+`","config":1}`), &got)
		},
		"syntax error quoting secret": func() error {
			var got request
			return DecodeRequest(strings.NewReader(`{"protocol_version":`+attacker), &got)
		},
		"trailing value": func() error {
			var got request
			return DecodeRequest(strings.NewReader(`{"protocol_version":"p"} {"k":"`+attacker+`"}`), &got)
		},
		"unrelated error carrying secret": func() error {
			return fmt.Errorf("upstream said %s", attacker)
		},
	}

	want := map[string]string{
		"unknown field name":              "unknown field",
		"map key with wrong-typed value":  "field has the wrong type",
		"wrong-typed secret value":        "field has the wrong type",
		"syntax error quoting secret":     "malformed JSON",
		"trailing value":                  "trailing JSON value",
		"unrelated error carrying secret": "malformed JSON",
	}

	for name, makeErr := range produce {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			raw := makeErr()
			if raw == nil {
				t.Fatal("producer returned nil error")
			}
			variants := map[string]error{
				"raw":     raw,
				"wrapped": fmt.Errorf("collector stage: %w", raw),
				"joined":  errors.Join(errors.New("context note"), fmt.Errorf("collector stage: %w", raw)),
			}
			for variant, err := range variants {
				reason := DecodeReason(err)
				if !approved[reason] {
					t.Fatalf("%s: DecodeReason = %q, want one of the five approved strings", variant, reason)
				}
				if strings.Contains(reason, attacker) {
					t.Fatalf("%s: DecodeReason echoes attacker input: %q", variant, reason)
				}
				if reason != want[name] {
					t.Fatalf("%s: DecodeReason = %q, want %q (err %v)", variant, reason, want[name], err)
				}
			}
		})
	}
}

func TestDecodeReasonClassificationOrder(t *testing.T) {
	t.Parallel()

	if reason := DecodeReason(nil); reason != "" {
		t.Fatalf("DecodeReason(nil) = %q, want empty", reason)
	}
	if reason := DecodeReason(io.EOF); reason != "malformed JSON" {
		t.Fatalf("DecodeReason(EOF) = %q, want malformed JSON", reason)
	}
	if reason := DecodeReason(fmt.Errorf("read: %w", io.ErrUnexpectedEOF)); reason != "malformed JSON" {
		t.Fatalf("DecodeReason(wrapped ErrUnexpectedEOF) = %q, want malformed JSON", reason)
	}

	// Syntax outranks unknown field, and type outranks unknown field, when a
	// joined tree carries several classifications at once.
	var syntaxTarget map[string]any
	syntaxErr := json.Unmarshal([]byte(`{`), &syntaxTarget)
	unknownErr := func() error {
		var got request
		return DecodeRequest(strings.NewReader(`{"mystery":1}`), &got)
	}()
	typeErr := func() error {
		var got request
		return DecodeRequest(strings.NewReader(`{"protocol_version":1}`), &got)
	}()
	if syntaxErr == nil || unknownErr == nil || typeErr == nil {
		t.Fatal("classification fixtures must all error")
	}
	if reason := DecodeReason(errors.Join(unknownErr, syntaxErr)); reason != "malformed JSON" {
		t.Fatalf("syntax+unknown = %q, want malformed JSON", reason)
	}
	if reason := DecodeReason(errors.Join(unknownErr, typeErr)); reason != "field has the wrong type" {
		t.Fatalf("unknown+type = %q, want field has the wrong type", reason)
	}
	if reason := DecodeReason(errors.Join(errors.New("note"), unknownErr)); reason != "unknown field" {
		t.Fatalf("joined unknown = %q, want unknown field", reason)
	}
	syntheticUnknown := fmt.Errorf("outer: %w", errors.New("json: unknown field \"planted\""))
	if reason := DecodeReason(syntheticUnknown); reason != "unknown field" {
		t.Fatalf("wrapped synthetic unknown = %q, want unknown field", reason)
	}
}

func TestRequireProtocol(t *testing.T) {
	t.Parallel()

	if err := RequireProtocol(" a ", "b", "a"); err != nil {
		t.Errorf("RequireProtocol(trimmed match) error = %v, want nil", err)
	}
	err := RequireProtocol(" c ", "a", "b")
	if err == nil || !strings.Contains(err.Error(), `" c "`) {
		t.Errorf("RequireProtocol(no match) error = %v, want it to quote the received value", err)
	}
	if err := RequireProtocol("a"); err == nil {
		t.Error("RequireProtocol with no allowed values succeeded")
	}
}

func TestFirstLineAndTerminalCause(t *testing.T) {
	t.Parallel()

	if got := FirstLine("a\nb"); got != "a" {
		t.Errorf("FirstLine(multi) = %q", got)
	}
	if got := FirstLine("single"); got != "single" {
		t.Errorf("FirstLine(single) = %q", got)
	}
	if got := FirstLine(""); got != "" {
		t.Errorf("FirstLine(empty) = %q", got)
	}

	withClass := collector.Result{Statuses: []collector.Status{
		{FailureClass: "  "},
		{FailureClass: "terminal_auth\nsecret detail"},
		{FailureClass: "later"},
	}}
	if got := TerminalCause(withClass); got != "terminal_auth" {
		t.Errorf("TerminalCause() = %q, want the first non-blank class cut at the newline", got)
	}
	if got := TerminalCause(collector.Result{}); got != DefaultTerminalCause {
		t.Errorf("TerminalCause(empty) = %q, want %q", got, DefaultTerminalCause)
	}
}

func decode(t *testing.T, raw string) map[string]any {
	t.Helper()
	var config map[string]any
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}
	return config
}

func TestOptionalString(t *testing.T) {
	t.Parallel()

	config := decode(t, `{"source":{"input":"/in","n":1,"nil":null},"flat":"x","scalar":5}`)
	tests := []struct {
		name    string
		keys    []string
		want    string
		present bool
		wantErr string
	}{
		{name: "nested", keys: []string{"source", "input"}, want: "/in", present: true},
		{name: "flat", keys: []string{"flat"}, want: "x", present: true},
		{name: "absent key", keys: []string{"source", "missing"}},
		{name: "absent parent", keys: []string{"nope", "child"}},
		{name: "wrong type", keys: []string{"source", "n"}, present: true, wantErr: `config "source.n" must be a string`},
		{name: "explicit null fails closed", keys: []string{"source", "nil"}, present: true, wantErr: `must be a string`},
		{name: "parent not an object", keys: []string{"scalar", "child"}, present: true, wantErr: `config "scalar.child" must be an object`},
	}
	for _, tt := range tests {
		got, present, err := OptionalString(config, tt.keys...)
		if got != tt.want || present != tt.present || (err == nil) != (tt.wantErr == "") ||
			(err != nil && !strings.Contains(err.Error(), tt.wantErr)) {
			t.Errorf("%s: OptionalString() = (%q, %v, %v), want (%q, %v, %q)", tt.name, got, present, err, tt.want, tt.present, tt.wantErr)
		}
	}
	if _, present, err := OptionalString(nil, "a"); present || err != nil {
		t.Errorf("OptionalString(nil config) = (%v, %v), want absent", present, err)
	}
}

func TestOptionalBool(t *testing.T) {
	t.Parallel()

	config := decode(t, `{"live":true,"off":false,"bad":"yes","scalar":1}`)
	if got, present, err := OptionalBool(config, "live"); !got || !present || err != nil {
		t.Errorf("live = (%v, %v, %v)", got, present, err)
	}
	if got, present, err := OptionalBool(config, "off"); got || !present || err != nil {
		t.Errorf("off = (%v, %v, %v), want present false", got, present, err)
	}
	if _, present, err := OptionalBool(config, "missing"); present || err != nil {
		t.Errorf("missing = (%v, %v)", present, err)
	}
	if _, _, err := OptionalBool(config, "bad"); err == nil || !strings.Contains(err.Error(), "must be a boolean") {
		t.Errorf("bad error = %v", err)
	}
	if _, _, err := OptionalBool(config, "scalar", "child"); err == nil || !strings.Contains(err.Error(), "must be an object") {
		t.Errorf("scalar parent error = %v", err)
	}
}

func TestOptionalNumber(t *testing.T) {
	t.Parallel()

	config := map[string]any{
		"float":    float64(7),
		"number":   json.Number("9"),
		"badnum":   json.Number("abc"),
		"zero":     float64(0),
		"negative": float64(-1),
		"fraction": 1.5,
		"huge":     float64(1 << 40),
		"string":   "7",
		"limits":   map[string]any{"max": float64(3)},
	}
	for key, want := range map[string]int{"float": 7, "number": 9} {
		if got, present, err := OptionalNumber(config, key); got != want || !present || err != nil {
			t.Errorf("%s = (%d, %v, %v), want %d", key, got, present, err, want)
		}
	}
	for _, key := range []string{"zero", "negative", "fraction", "huge"} {
		if _, present, err := OptionalNumber(config, key); !present || err == nil || !strings.Contains(err.Error(), "positive integer") {
			t.Errorf("%s = (%v, %v), want a positive-integer error", key, present, err)
		}
	}
	for _, key := range []string{"string", "badnum"} {
		if _, _, err := OptionalNumber(config, key); err == nil || !strings.Contains(err.Error(), "must be a number") {
			t.Errorf("%s error = %v, want a number error", key, err)
		}
	}
	if _, present, err := OptionalNumber(config, "absent"); present || err != nil {
		t.Errorf("absent = (%v, %v)", present, err)
	}
	if _, _, err := OptionalNumber(config, "string", "child"); err == nil {
		t.Error("non-object parent succeeded")
	}
}

func TestOptionalStringSlice(t *testing.T) {
	t.Parallel()

	config := map[string]any{
		"array":  []any{" a ", "", "b"},
		"typed":  []string{"c", " "},
		"csv":    " d, e ,, ",
		"empty":  "  ",
		"badele": []any{"x", 1},
		"number": 4,
		"live":   map[string]any{"zones": []any{"z"}},
	}
	for key, want := range map[string][]string{
		"array": {"a", "b"}, "typed": {"c"}, "csv": {"d", "e"}, "empty": nil, "absent": nil,
	} {
		got, err := OptionalStringSlice(config, key)
		if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s = (%v, %v), want %v", key, got, err, want)
		}
	}
	if got, err := OptionalStringSlice(config, "live", "zones"); err != nil || len(got) != 1 || got[0] != "z" {
		t.Errorf("nested = (%v, %v)", got, err)
	}
	if _, err := OptionalStringSlice(config, "badele"); err == nil || !strings.Contains(err.Error(), "badele[1] must be a string") {
		t.Errorf("badele error = %v", err)
	}
	if _, err := OptionalStringSlice(config, "number"); err == nil || !strings.Contains(err.Error(), "array of strings") {
		t.Errorf("number error = %v", err)
	}
	if _, err := OptionalStringSlice(config, "number", "child"); err == nil {
		t.Error("non-object parent succeeded")
	}
}

func TestOptionalLimits(t *testing.T) {
	t.Parallel()

	records, payload := 5000, 32768
	fields := []LimitField{{"maxRecordsPerClaim", &records}, {"maxPayloadBytes", &payload}}

	if err := OptionalLimits(nil, fields...); err != nil || records != 5000 || payload != 32768 {
		t.Fatalf("no limits = (%d, %d, %v), want defaults kept", records, payload, err)
	}
	if err := OptionalLimits(decode(t, `{"limits":{"maxRecordsPerClaim":10}}`), fields...); err != nil || records != 10 || payload != 32768 {
		t.Fatalf("partial limits = (%d, %d, %v), want only records overridden", records, payload, err)
	}
	if err := OptionalLimits(decode(t, `{"limits":{"maxPayloadBytes":"big"}}`), fields...); err == nil {
		t.Fatal("malformed limit succeeded, want fail closed")
	}
	if err := OptionalLimits(decode(t, `{"limits":3}`), fields...); err == nil {
		t.Fatal("non-object limits succeeded")
	}
	if err := OptionalLimits(decode(t, `{"limits":null}`), fields...); err == nil {
		t.Fatal("explicit null limits succeeded, want fail closed like a non-object")
	}
	if err := OptionalLimits(decode(t, `{}`), LimitField{Key: "maxRecordsPerClaim"}); err == nil || !strings.Contains(err.Error(), "no target") {
		t.Fatalf("nil Target error = %v, want a clear no-target error instead of a panic", err)
	}
}

func TestLookupFailsClosedOnNullIntermediate(t *testing.T) {
	t.Parallel()

	config := decode(t, `{"a":null,"b":{"c":null}}`)
	if _, present, err := OptionalString(config, "a", "x"); err == nil || !present {
		t.Fatalf("null intermediate = (present %v, %v), want present error", present, err)
	}
	if _, present, err := OptionalString(config, "missing", "x"); err != nil || present {
		t.Fatalf("absent intermediate = (present %v, %v), want not present, no error", present, err)
	}
	if _, present, err := OptionalString(config, "b", "c", "d"); err == nil || !present {
		t.Fatalf("null nested intermediate = (present %v, %v), want present error", present, err)
	}
}
