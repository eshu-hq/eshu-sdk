// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package redact_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/marker"
	"github.com/eshu-hq/eshu-sdk/collector/redact"
)

func testKey(t *testing.T) redact.Key {
	t.Helper()
	key, err := redact.NewKey([]byte("wave0-redaction-key"))
	if err != nil {
		t.Fatalf("NewKey() error = %v", err)
	}
	return key
}

func TestTypeIdentityWithMarker(t *testing.T) {
	t.Parallel()

	if reflect.TypeOf(redact.Key{}) != reflect.TypeOf(marker.Key{}) {
		t.Fatalf("redact.Key type != marker.Key type")
	}
	if reflect.TypeOf(redact.Value{}) != reflect.TypeOf(marker.Value{}) {
		t.Fatalf("redact.Value type != marker.Value type")
	}
	if redact.Prefix != marker.Prefix {
		t.Fatalf("redact.Prefix = %q, want %q", redact.Prefix, marker.Prefix)
	}

	mk := testKey(t)
	rv := marker.String("secret-value", "sensitive_output", "db.password", mk)
	got := redact.String("secret-value", "sensitive_output", "db.password", mk)
	if got != rv {
		t.Fatalf("redact.String() = %+v, want marker.String() %+v", got, rv)
	}
	if _, err := redact.NewKey([]byte("   ")); err == nil {
		t.Fatal("redact.NewKey(blank) = nil, want error")
	}
}

type sampleTextMarshaler struct {
	text string
	err  error
}

func (s sampleTextMarshaler) MarshalText() ([]byte, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []byte(s.text), nil
}

func TestScalarEncodesSupportedTypesAndProtectsUnsupported(t *testing.T) {
	t.Parallel()
	key := testKey(t)

	supported := []struct {
		name string
		raw  any
		want string
	}{
		{"nil", nil, ""},
		{"string", "s3cr3t", "s3cr3t"},
		{"bytes", []byte("raw-bytes"), "raw-bytes"},
		{"bool", true, "true"},
		{"int", int(-42), "-42"},
		{"int8", int8(-8), "-8"},
		{"int16", int16(-16), "-16"},
		{"int32", int32(-32), "-32"},
		{"int64", int64(-64), "-64"},
		{"uint", uint(42), "42"},
		{"uint8", uint8(8), "8"},
		{"uint16", uint16(16), "16"},
		{"uint32", uint32(32), "32"},
		{"uint64", uint64(64), "64"},
		{"float32", float32(1.5), "1.5"},
		{"float32 NaN", float32(math.NaN()), "NaN"},
		{"float64", float64(2.25), "2.25"},
		{"float64 NaN", math.NaN(), "NaN"},
		{"json.Number", json.Number("9007199254740993"), "9007199254740993"},
		{"text marshaler", sampleTextMarshaler{text: "marshaled-token"}, "marshaled-token"},
	}

	for _, tc := range supported {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := redact.Scalar(tc.raw, "sensitive_output", "attr.secret", key)
			want := redact.String(tc.want, "sensitive_output", "attr.secret", key)
			if got != want {
				t.Fatalf("Scalar(%T) = %+v, want %+v", tc.raw, got, want)
			}
		})
	}

	type leakStruct struct{ Secret string }
	unsupportedCases := []any{
		leakStruct{Secret: "TOP-SECRET-STRUCT"},
		map[string]any{"secret": "TOP-SECRET-MAP"},
		[]string{"TOP-SECRET-SLICE"},
		sampleTextMarshaler{err: errors.New("boom")},
	}
	wantUnsupported := redact.String("unsupported", "unknown_sensitive_value", "unknown_provider_schema", key)
	for _, raw := range unsupportedCases {
		got := redact.Scalar(raw, "unknown_sensitive_value", "unknown_provider_schema", key)
		if got != wantUnsupported {
			t.Fatalf("Scalar(%T) = %+v, want unsupported marker %+v", raw, got, wantUnsupported)
		}
		if strings.Contains(got.Marker, "TOP-SECRET") {
			t.Fatalf("Scalar(%T) leaked raw secret in marker %q", raw, got.Marker)
		}
	}
}

func TestIsRedactedValueContract(t *testing.T) {
	t.Parallel()
	key := testKey(t)

	value := redact.String("ami-0123456789abcdef0", "unknown_provider_schema", "resources.*.attributes.ami", key)
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if !redact.IsRedactedValue(decoded) {
		t.Fatalf("IsRedactedValue(round-tripped Value) = false, want true")
	}

	validMarker := redact.Prefix + strings.Repeat("0", 64)
	negatives := map[string]any{
		"nil":                     nil,
		"plain string":            "ami-0123456789abcdef0",
		"bare marker string":      validMarker,
		"bare sha256 fingerprint": redact.Fingerprint("secret"),
		"number":                  float64(42),
		"bool":                    true,
		"slice":                   []any{"a"},
		"wrong prefix":            map[string]any{"marker": "other", "reason": "r", "source": "s"},
		"missing reason":          map[string]any{"marker": validMarker, "source": "s"},
		"missing source":          map[string]any{"marker": validMarker, "reason": "r"},
		"missing both":            map[string]any{"marker": validMarker},
		"non-string marker":       map[string]any{"marker": 123, "reason": "r", "source": "s"},
		"non-string reason":       map[string]any{"marker": validMarker, "reason": 1, "source": "s"},
		"non-string source":       map[string]any{"marker": validMarker, "reason": "r", "source": 2},
	}
	for name, candidate := range negatives {
		if redact.IsRedactedValue(candidate) {
			t.Fatalf("IsRedactedValue(%s = %#v) = true, want false", name, candidate)
		}
	}
}

func TestFingerprintAndFingerprintJoined(t *testing.T) {
	t.Parallel()

	if got := redact.Fingerprint(""); got != "" {
		t.Fatalf("Fingerprint(\"\") = %q, want empty", got)
	}
	if got := redact.Fingerprint("   \t\n "); got != "" {
		t.Fatalf("Fingerprint(whitespace) = %q, want empty", got)
	}
	sum := sha256.Sum256([]byte("tenant-alpha"))
	want := "sha256:" + hex.EncodeToString(sum[:])
	if got := redact.Fingerprint("tenant-alpha"); got != want {
		t.Fatalf("Fingerprint() = %q, want %q", got, want)
	}
	if got := redact.Fingerprint("  tenant-alpha  "); got != want {
		t.Fatalf("Fingerprint(padded) = %q, want %q", got, want)
	}

	if got := redact.FingerprintJoined(); got != "" {
		t.Fatalf("FingerprintJoined() = %q, want empty", got)
	}
	if got := redact.FingerprintJoined("", "   "); got != "" {
		t.Fatalf("FingerprintJoined(blanks) = %q, want empty", got)
	}
	joinedSum := sha256.Sum256([]byte("loki\x00tenant-a"))
	wantJoined := "sha256:" + hex.EncodeToString(joinedSum[:])
	if got := redact.FingerprintJoined("loki", "tenant-a"); got != wantJoined {
		t.Fatalf("FingerprintJoined(loki, tenant-a) = %q, want %q", got, wantJoined)
	}
	if redact.FingerprintJoined("a", "b") == redact.FingerprintJoined("ab", "") {
		t.Fatal("FingerprintJoined failed to separate positional boundaries")
	}
	if redact.FingerprintJoined("a", "") == redact.Fingerprint("a") {
		t.Fatal("FingerprintJoined(\"a\", \"\") unexpectedly collapsed trailing empty part")
	}
}

type ptrTextMarshaler struct {
	text string
}

func (p *ptrTextMarshaler) MarshalText() ([]byte, error) {
	return []byte(p.text), nil
}

func TestScalarTypedNilTextMarshalerMatchesNil(t *testing.T) {
	t.Parallel()
	key := testKey(t)

	wantNil := redact.Scalar(nil, "sensitive_output", "attr.timestamp", key)

	var nilTime *time.Time
	gotNilTime := redact.Scalar(nilTime, "sensitive_output", "attr.timestamp", key)
	if gotNilTime != wantNil {
		t.Fatalf("Scalar((*time.Time)(nil)) = %+v, want %+v", gotNilTime, wantNil)
	}

	var nilPtr *ptrTextMarshaler
	gotNilPtr := redact.Scalar(nilPtr, "sensitive_output", "attr.timestamp", key)
	if gotNilPtr != wantNil {
		t.Fatalf("Scalar((*ptrTextMarshaler)(nil)) = %+v, want %+v", gotNilPtr, wantNil)
	}

	// Positive pair: non-nil pointers still marshal their text representation.
	now := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	gotTime := redact.Scalar(&now, "sensitive_output", "attr.timestamp", key)
	wantTime := redact.String("2026-12-26T00:00:00Z", "sensitive_output", "attr.timestamp", key)
	if gotTime != wantTime {
		t.Fatalf("Scalar(&time.Time) = %+v, want %+v", gotTime, wantTime)
	}

	nonNilPtr := &ptrTextMarshaler{text: "ptr-secret"}
	gotPtr := redact.Scalar(nonNilPtr, "sensitive_output", "attr.timestamp", key)
	wantPtr := redact.String("ptr-secret", "sensitive_output", "attr.timestamp", key)
	if gotPtr != wantPtr {
		t.Fatalf("Scalar(&ptrTextMarshaler) = %+v, want %+v", gotPtr, wantPtr)
	}
}
