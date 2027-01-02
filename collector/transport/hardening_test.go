// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestDoJSONRejectsResponseOverMaxResponseBytes(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"value":"` + strings.Repeat("x", 64) + `"}`))
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)

	var out map[string]string
	err := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/big", Operation: "get_big",
		Out: &out, Client: server.Client(), MaxResponseBytes: 16,
	})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("DoJSON() error = %v, want ErrResponseTooLarge", err)
	}
	var httpErr HTTPError
	if !errors.As(err, &httpErr) || httpErr.Operation != "get_big" {
		t.Fatalf("DoJSON() error = %#v, want HTTPError carrying operation get_big", err)
	}

	failure := ClassifyProviderFailure("test", err, StatusPolicy{}, FailureRetryable)
	if !failure.TerminalFailure() || failure.FailureClass() != string(FailureTerminal) {
		t.Fatalf("classified = %+v, want terminal: retrying re-downloads the same oversize body", failure)
	}
}

func TestDoJSONMaxResponseBytesBoundsCustomDecoder(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("y", 1024)))
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)

	err := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/raw", Client: server.Client(), MaxResponseBytes: 8,
		Decode: func(r io.Reader) error {
			buf := make([]byte, 2048)
			total := 0
			for {
				n, readErr := r.Read(buf)
				total += n
				if readErr != nil {
					break
				}
			}
			if total > 9 {
				t.Errorf("decoder read %d bytes, want the cap to bound it to 9", total)
			}
			return nil
		},
	})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("DoJSON() error = %v, want ErrResponseTooLarge when the decoder consumed past the cap", err)
	}
}

func TestDoJSONWithoutCapDecodesLargeBody(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"value":"` + strings.Repeat("x", 4096) + `"}`))
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)

	var out map[string]string
	if err := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/big", Out: &out, Client: server.Client(),
	}); err != nil {
		t.Fatalf("DoJSON() error = %v, want nil: the cap is opt-in", err)
	}
	if len(out["value"]) != 4096 {
		t.Fatalf("decoded %d bytes, want 4096", len(out["value"]))
	}
}

func TestParseRetryAfterIsClamped(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	if got := ParseRetryAfter(strconv.Itoa(10*365*24*3600), now); got != MaxRetryAfter {
		t.Errorf("huge seconds = %s, want clamp %s", got, MaxRetryAfter)
	}
	far := now.Add(30 * 24 * time.Hour).Format(http.TimeFormat)
	if got := ParseRetryAfter(far, now); got != MaxRetryAfter {
		t.Errorf("far HTTP date = %s, want clamp %s", got, MaxRetryAfter)
	}
	if got := ParseRetryAfter("90", now); got != 90*time.Second {
		t.Errorf("small value = %s, want 90s unchanged", got)
	}
}

func TestParseRetryAfterWithMaxClampsAndRejectsInvalid(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	if got, ok := ParseRetryAfterWithMax("90", now, 30*time.Second); !ok || got != 30*time.Second {
		t.Errorf("clamp below 24h = (%s, %v), want 30s", got, ok)
	}
	if got, ok := ParseRetryAfterWithMax("90000", now, 48*time.Hour); !ok || got != MaxRetryAfter {
		t.Errorf("clamp above 24h = (%s, %v), want %s", got, ok, MaxRetryAfter)
	}
	if got, ok := ParseRetryAfterWithMax("90", now, 0); !ok || got != 90*time.Second {
		t.Errorf("maxDelay <= 0 = (%s, %v), want 90s under the 24h default", got, ok)
	}
	if got, ok := ParseRetryAfterWithMax(strconv.FormatInt(math.MaxInt64, 10), now, 0); !ok || got != MaxRetryAfter {
		t.Errorf("MaxInt64 seconds = (%s, %v), want clamp %s", got, ok, MaxRetryAfter)
	}
	if got, ok := ParseRetryAfterWithMax("999999999999999999999999", now, time.Minute); !ok || got != time.Minute {
		t.Errorf("huge decimal overflow = (%s, %v), want 1m clamp", got, ok)
	}
	far := now.Add(2 * time.Hour).Format(http.TimeFormat)
	if got, ok := ParseRetryAfterWithMax(far, now, 10*time.Minute); !ok || got != 10*time.Minute {
		t.Errorf("HTTP-date clamp = (%s, %v), want 10m", got, ok)
	}
	for _, raw := range []string{"", "   ", "0", "-5", "-999999999999999999999999", "not-a-date", now.Add(-time.Second).Format(http.TimeFormat)} {
		if got, ok := ParseRetryAfterWithMax(raw, now, time.Minute); ok || got != 0 {
			t.Errorf("ParseRetryAfterWithMax(%q) = (%s, %v), want (0, false)", raw, got, ok)
		}
	}
	if got, ok := ParseRetryAfterHeaderWithMax(nil, now, time.Minute); ok || got != 0 {
		t.Errorf("nil header = (%s, %v), want (0, false)", got, ok)
	}
	header := make(http.Header)
	header.Set("Retry-After", "120")
	if got, ok := ParseRetryAfterHeaderWithMax(header, now, 45*time.Second); !ok || got != 45*time.Second {
		t.Errorf("header clamp = (%s, %v), want 45s", got, ok)
	}
}

func TestDoJSONHonorsJSONRequestMaxRetryAfter(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)

	err := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/limited", Client: server.Client(),
		MaxRetryAfter: 15 * time.Second,
	})
	var httpErr HTTPError
	if !errors.As(err, &httpErr) || httpErr.RetryAfter != 15*time.Second {
		t.Fatalf("DoJSON() RetryAfter = %v (%v), want 15s clamp", httpErr.RetryAfter, err)
	}

	legacy := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/limited", Client: server.Client(),
	})
	if !errors.As(legacy, &httpErr) || httpErr.RetryAfter != 120*time.Second {
		t.Fatalf("DoJSON() legacy RetryAfter = %v (%v), want 120s under the 24h default", httpErr.RetryAfter, legacy)
	}
}

func TestSSRFBlockedFailureIsTerminalAndNonTransient(t *testing.T) {
	t.Parallel()

	cause := HTTPError{
		Provider: "test", Message: "request failed",
		Cause: fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrBlockedIP),
	}
	failure := ClassifyProviderFailure("test", cause, StatusPolicy{}, FailureRetryable)
	if !failure.TerminalFailure() || failure.FailureClass() != string(FailureTerminal) {
		t.Fatalf("classified = %+v, want terminal SSRF failure", failure)
	}
	if IsTransientTransportError(context.Background(), cause) {
		t.Fatal("IsTransientTransportError(SSRF) = true, want false")
	}
	if IsTransientTransportError(context.Background(), ErrSSRFBlocked) {
		t.Fatal("IsTransientTransportError(ErrSSRFBlocked) = true, want false")
	}
	if IsTransientTransportError(context.Background(), errors.Join(syscall.ECONNRESET, ErrSSRFBlocked)) {
		t.Fatal("IsTransientTransportError(joined ECONNRESET and ErrSSRFBlocked) = true, want false")
	}
}

func TestParseBaseURLNeverEchoesInput(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"https://host:notaport/x?token=SECRET",
		"ftp://example.test",
		"https://user:SECRET@example.test",
		"https:// bad host/SECRET",
	} {
		_, err := ParseBaseURL("jira", raw)
		if err == nil {
			t.Fatalf("ParseBaseURL(%q) error = nil, want rejection", raw)
		}
		if strings.Contains(err.Error(), "SECRET") || strings.Contains(err.Error(), "notaport") {
			t.Errorf("ParseBaseURL(%q) error %q echoes the input", raw, err)
		}
	}
	if _, err := ParseBaseURL("jira", "https://host:notaport/x?token=SECRET"); !errors.Is(err, ErrInvalidBaseURL) {
		t.Errorf("ParseBaseURL(unparseable) error = %v, want it to wrap ErrInvalidBaseURL", err)
	}
	if _, err := ParseBaseURL("jira", "https://example.test/"); err != nil {
		t.Errorf("ParseBaseURL(valid) error = %v, want nil", err)
	}
}

func TestNoRedirectHTTPClientReturnsRedirectResponse(t *testing.T) {
	t.Parallel()

	var followed bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed = true
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	}))
	defer server.Close()
	base, _ := url.Parse(server.URL)

	err := DoJSON(context.Background(), JSONRequest{
		Provider: "test", BaseURL: base, Endpoint: "/start", Client: NoRedirectHTTPClient(0),
	})
	var httpErr HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusFound {
		t.Fatalf("DoJSON() error = %v, want HTTPError status 302", err)
	}
	if followed {
		t.Fatal("the client followed a redirect to a host the operator did not configure")
	}
}

func TestStatusPolicyTerminalRedirects(t *testing.T) {
	t.Parallel()

	if got := (StatusPolicy{}).ClassifyStatus(http.StatusFound); got.Terminal {
		t.Errorf("default 302 = %+v, want the legacy retryable decision", got)
	}
	got := (StatusPolicy{TerminalRedirects: true}).ClassifyStatus(http.StatusFound)
	if !got.Terminal || got.Class != FailureTerminal {
		t.Errorf("TerminalRedirects 302 = %+v, want terminal", got)
	}
	if got := (StatusPolicy{TerminalRedirects: true}).ClassifyStatus(http.StatusServiceUnavailable); got.Terminal {
		t.Errorf("TerminalRedirects 503 = %+v, want retryable", got)
	}
}

func TestDoJSONMaxResponseBytesBoundaries(t *testing.T) {
	t.Parallel()

	const body = `{"v":"abcd"}`
	truncated := body[:len(body)-3]
	tests := []struct {
		name    string
		payload string
		cap     int64
		wantErr error
		wantOK  bool
	}{
		{name: "body exactly at the cap passes", payload: body, cap: int64(len(body)), wantOK: true},
		{name: "body one byte over the cap is too large", payload: body, cap: int64(len(body)) - 1, wantErr: ErrResponseTooLarge},
		{name: "MaxInt64 cap does not overflow into an empty body", payload: body, cap: math.MaxInt64, wantOK: true},
		{name: "decode error inside the cap is preserved", payload: truncated, cap: 1 << 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(tt.payload))
			}))
			defer server.Close()
			base, _ := url.Parse(server.URL)

			var out map[string]string
			err := DoJSON(context.Background(), JSONRequest{
				Provider: "test", BaseURL: base, Endpoint: "/b", Out: &out,
				Client: server.Client(), MaxResponseBytes: tt.cap,
			})
			switch {
			case tt.wantOK:
				if err != nil || out["v"] != "abcd" {
					t.Fatalf("DoJSON() = (%v, %v), want the decoded body", out, err)
				}
			case tt.wantErr != nil:
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("DoJSON() error = %v, want %v", err, tt.wantErr)
				}
			default:
				if err == nil || errors.Is(err, ErrResponseTooLarge) {
					t.Fatalf("DoJSON() error = %v, want the decode error, not ErrResponseTooLarge", err)
				}
			}
		})
	}
}
