// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewSafeHTTPClientIgnoresDefaultTransportDialTLSContext(t *testing.T) {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatal("http.DefaultTransport is not *http.Transport")
	}
	orig := base.DialTLSContext
	var invoked atomic.Bool
	base.DialTLSContext = func(context.Context, string, string) (net.Conn, error) {
		invoked.Store(true)
		return nil, errors.New("default DialTLSContext must not be used")
	}
	t.Cleanup(func() {
		base.DialTLSContext = orig
	})

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewSafeHTTPClient(SafeClientOptions{
		AllowedHosts: []string{"api.example.com"},
		Timeout:      time.Second,
		TLS:          &TLSOptions{InsecureSkipVerify: true},
	})
	if err != nil {
		t.Fatalf("NewSafeHTTPClient() error = %v", err)
	}
	rt, ok := client.Transport.(ssrfRoundTripper)
	if !ok {
		t.Fatalf("Transport type = %T, want ssrfRoundTripper", client.Transport)
	}
	inner, ok := rt.base.(*http.Transport)
	if !ok {
		t.Fatalf("inner transport type = %T, want *http.Transport", rt.base)
	}
	if inner.DialTLSContext != nil {
		t.Fatal("safe transport inherited a global DialTLSContext hook")
	}

	dialClient := &http.Client{Transport: inner, Timeout: time.Second}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	if _, err := dialClient.Do(req); err == nil {
		t.Fatal("Do(loopback TLS server) error = nil, want dial rejection")
	}
	if invoked.Load() {
		t.Fatal("NewSafeHTTPClient invoked http.DefaultTransport.DialTLSContext")
	}
}

func TestDoJSONClassifiesSafeDialControlLoopbackAsTerminalSSRF(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewSafeHTTPClient(SafeClientOptions{
		AllowedHosts: []string{"api.example.com"},
		Timeout:      time.Second,
		TLS:          &TLSOptions{InsecureSkipVerify: true},
	})
	if err != nil {
		t.Fatalf("NewSafeHTTPClient() error = %v", err)
	}
	rt, ok := client.Transport.(ssrfRoundTripper)
	if !ok {
		t.Fatalf("Transport type = %T, want ssrfRoundTripper", client.Transport)
	}

	baseURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	var out map[string]any
	err = DoJSON(context.Background(), JSONRequest{
		Provider: "test",
		BaseURL:  baseURL,
		Endpoint: "/",
		Client:   &http.Client{Transport: rt.base, Timeout: time.Second},
		Out:      &out,
	})
	if !errors.Is(err, ErrSSRFBlocked) || !errors.Is(err, ErrBlockedIP) {
		t.Fatalf("DoJSON(loopback via SafeDialControl) error = %v, want ErrSSRFBlocked and ErrBlockedIP", err)
	}
	failure := ClassifyProviderFailure("test", err, StatusPolicy{}, FailureRetryable)
	if !failure.TerminalFailure() {
		t.Fatalf("ClassifyProviderFailure() = %+v, want terminal SSRF failure", failure)
	}
	if IsTransientTransportError(context.Background(), err) {
		t.Fatal("IsTransientTransportError(loopback SSRF) = true, want false")
	}
}

type idleCloseRecorder struct {
	closed atomic.Bool
}

func (r *idleCloseRecorder) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
}

func (r *idleCloseRecorder) CloseIdleConnections() {
	r.closed.Store(true)
}

func TestSSRFRoundTripperCloseIdleConnections(t *testing.T) {
	t.Parallel()

	recorder := &idleCloseRecorder{}
	rt := ssrfRoundTripper{base: recorder}
	rt.CloseIdleConnections()
	if !recorder.closed.Load() {
		t.Fatal("CloseIdleConnections() did not forward to the inner transport")
	}

	ssrfRoundTripper{base: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("unused")
	})}.CloseIdleConnections()
}
