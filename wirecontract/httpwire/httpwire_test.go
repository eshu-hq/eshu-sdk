// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package httpwire

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// goldenValue is the shared fixture. It carries the three characters
// json.Marshal escapes by default (<, >, &) so the golden separates the
// canonical encoder from the one eshu-api used.
func goldenValue() map[string]any {
	return map[string]any{
		"name": "eshu",
		"html": `<a href="x">Tom & Jerry</a>`,
		"list": []int{1, 2},
	}
}

func TestWriteJSONMatchesSharedGolden(t *testing.T) {
	t.Parallel()

	want, err := os.ReadFile("testdata/write_json_golden.json")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	recorder := httptest.NewRecorder()
	WriteJSON(recorder, http.StatusCreated, goldenValue())

	if got := recorder.Code; got != http.StatusCreated {
		t.Errorf("status = %d, want %d", got, http.StatusCreated)
	}
	if got := recorder.Header().Get("Content-Type"); got != JSONContentType {
		t.Errorf("Content-Type = %q, want %q", got, JSONContentType)
	}
	if got := recorder.Body.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("body = %q, want golden %q", got, want)
	}
}

// TestWriteJSONDiffersFromMarshal documents the eshu-api drift this package
// closes: json.Marshal escapes <, >, & and adds no trailing newline.
func TestWriteJSONDiffersFromMarshal(t *testing.T) {
	t.Parallel()

	marshaled, err := json.Marshal(goldenValue())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	recorder := httptest.NewRecorder()
	WriteJSON(recorder, http.StatusOK, goldenValue())

	if bytes.Equal(marshaled, recorder.Body.Bytes()) {
		t.Fatal("WriteJSON bytes equal json.Marshal bytes; the canonical encoder must differ")
	}
	if !bytes.Contains(marshaled, []byte(`\u003c`)) {
		t.Errorf("json.Marshal did not HTML-escape %q; the drift premise changed", marshaled)
	}
	body := recorder.Body.String()
	if strings.Contains(body, `\u003c`) || strings.Contains(body, `\u0026`) {
		t.Errorf("body %q HTML-escaped; canonical bytes keep <, >, & literal", body)
	}
	if !strings.HasSuffix(body, "}\n") {
		t.Errorf("body %q must end with one newline", body)
	}
}

// TestWriteJSONUnencodableValueKeepsStatus pins core's behavior: status and
// header are already sent, so an encode failure leaves an empty body.
func TestWriteJSONUnencodableValueKeepsStatus(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	WriteJSON(recorder, http.StatusAccepted, map[string]any{"bad": make(chan int)})

	if recorder.Code != http.StatusAccepted {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", recorder.Body.String())
	}
}

func TestAcceptsEnvelope(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		accept string
		nilReq bool
		want   bool
	}{
		{name: "exact", accept: EnvelopeMIME, want: true},
		{name: "among others", accept: "text/html, " + EnvelopeMIME + ";q=0.9", want: true},
		{name: "plain json", accept: "application/json", want: false},
		{name: "empty", accept: "", want: false},
		{name: "nil request", nilReq: true, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var r *http.Request
			if !tt.nilReq {
				r = httptest.NewRequest(http.MethodGet, "/", nil)
				r.Header.Set("Accept", tt.accept)
			}
			if got := AcceptsEnvelope(r); got != tt.want {
				t.Errorf("AcceptsEnvelope() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCorrelationIDHeaderPrecedence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{name: "correlation wins", headers: map[string]string{CorrelationIDHeader: " corr-1 ", RequestIDHeader: "req-1"}, want: "corr-1"},
		{name: "request id fallback", headers: map[string]string{RequestIDHeader: "req-1"}, want: "req-1"},
		{name: "blank correlation falls through", headers: map[string]string{CorrelationIDHeader: "  ", RequestIDHeader: "req-2"}, want: "req-2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range tt.headers {
				r.Header.Set(k, v)
			}
			if got := CorrelationID(r); got != tt.want {
				t.Errorf("CorrelationID() = %q, want %q", got, tt.want)
			}
		})
	}
}

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

func TestCorrelationIDGeneratesRandomHex(t *testing.T) {
	t.Parallel()

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	first, second := CorrelationID(r), CorrelationID(r)
	if !hex32.MatchString(first) || !hex32.MatchString(second) {
		t.Fatalf("CorrelationID() = %q, %q, want 32 lowercase hex characters", first, second)
	}
	if first == second {
		t.Errorf("two generated identifiers matched: %q", first)
	}
	if got := CorrelationID(nil); !hex32.MatchString(got) {
		t.Errorf("CorrelationID(nil) = %q, want generated hex", got)
	}
}

// TestCorrelationIDFallsBackToTimestamp drives the unexported randRead seam:
// crypto/rand.Read does not fail on supported Go versions, so only the seam
// reaches this branch.
func TestCorrelationIDFallsBackToTimestamp(t *testing.T) {
	// Swaps package variables, so it must not run in parallel.
	prevRand, prevNow := randRead, now
	t.Cleanup(func() { randRead, now = prevRand, prevNow })
	randRead = func([]byte) (int, error) { return 0, errors.New("entropy unavailable") }
	now = func() time.Time { return time.Unix(0, 1700000000123456789) }

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if got, want := CorrelationID(r), "1700000000123456789"; got != want {
		t.Errorf("CorrelationID() = %q, want %q", got, want)
	}
}
