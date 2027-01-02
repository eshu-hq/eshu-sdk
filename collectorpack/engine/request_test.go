// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func TestDegradeWinsBeforeRetry(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 3
	p.Endpoints[0].Degrade = []collectorpack.DegradeRule{{Status: 503, Warning: collectorpack.WarningUnsupported}}
	doer := newDoer(map[string][]reply{"GET /base/items": {{status: 503}}})
	result := mustRun(t, baseOpts(p, doer))
	if doer.count() != 1 {
		t.Fatalf("degraded status retried: %d requests", doer.count())
	}
	want := []Warning{{EndpointID: "items", Kind: collectorpack.WarningUnsupported, StatusCode: 503, Detail: "degraded status"}}
	if !reflect.DeepEqual(result.Warnings, want) || len(result.Facts) != 0 || result.Stats.WarningsCount != 1 {
		t.Fatalf("result = %+v", result)
	}
}

func TestRetriesRetryableStatusWithClampedRetryAfter(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 2
	doer := newDoer(map[string][]reply{"GET /base/items": {
		{status: 429, header: http.Header{"Retry-After": {"3600"}}},
		{status: 500},
		ok(`{"items":[{"id":"a"}]}`),
	}})
	opts := baseOpts(p, doer)
	rec := &sleeps{}
	opts.Sleep = rec.sleep
	result := mustRun(t, opts)
	if len(result.Facts) != 1 || result.Stats.RequestsExecuted != 3 {
		t.Fatalf("result = %+v", result)
	}
	if want := []time.Duration{5 * time.Second, 2 * time.Second}; !reflect.DeepEqual(rec.delays, want) {
		t.Fatalf("delays = %v, want %v", rec.delays, want)
	}
}

func TestRetryExhaustionReturnsHTTPError(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 1
	doer := newDoer(map[string][]reply{"GET /base/items": {{status: 502}}})
	_, err := Run(t.Context(), baseOpts(p, doer))
	var httpErr transport.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != 502 || doer.count() != 2 {
		t.Fatalf("error = %v after %d requests, want HTTPError 502 after 2", err, doer.count())
	}
}

func TestNonRetryableStatusFailsWithoutRetry(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 3
	doer := newDoer(map[string][]reply{"GET /base/items": {{status: 401}}})
	_, err := Run(t.Context(), baseOpts(p, doer))
	var httpErr transport.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != 401 || httpErr.Operation != "items" {
		t.Fatalf("error = %v, want HTTPError 401", err)
	}
	if doer.count() != 1 {
		t.Fatalf("requests = %d, want 1", doer.count())
	}
}

func TestRetriesTransientTransportErrors(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 1
	doer := newDoer(map[string][]reply{"GET /base/items": {{err: io.ErrUnexpectedEOF}, ok(`{"items":[{"id":"a"}]}`)}})
	if result := mustRun(t, baseOpts(p, doer)); len(result.Facts) != 1 {
		t.Fatalf("facts = %d", len(result.Facts))
	}
	doer = newDoer(map[string][]reply{"GET /base/items": {{err: errors.New("permanent")}}})
	if _, err := Run(t.Context(), baseOpts(p, doer)); err == nil || doer.count() != 1 {
		t.Fatalf("permanent error = %v after %d requests", err, doer.count())
	}
}

func TestSleepCancellationStopsRetries(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].MaxRetries = 2
	for name, r := range map[string]reply{"status": {status: 503}, "transport": {err: io.ErrUnexpectedEOF}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			opts := baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {r}}))
			stop := errors.New("stop")
			opts.Sleep = func(context.Context, time.Duration) error { return stop }
			if _, err := Run(t.Context(), opts); !errors.Is(err, stop) {
				t.Fatalf("error = %v, want sleep error", err)
			}
		})
	}
}

func TestResponseTooLargeFailsClosed(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Limits.MaxResponseBytes = 1024
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"` + strings.Repeat("x", 1100) + `"}]}`)}})
	runErr(t, baseOpts(p, doer), transport.ErrResponseTooLarge)
}

func TestEnvelopeChecksFailClosed(t *testing.T) {
	t.Parallel()
	env := &collectorpack.EnvelopeSpec{StatusField: "status", SuccessValue: "success", ErrorField: "errors"}
	cases := map[string]struct {
		body string
		want error
	}{
		"success":      {`{"status":"success","items":[{"id":"a"}],"errors":[]}`, nil},
		"wrong status": {`{"status":"error","items":[]}`, ErrEnvelopeError},
		"no status":    {`{"items":[]}`, ErrEnvelopeError},
		"errors set":   {`{"status":"success","items":[],"errors":[{"message":"boom"}]}`, ErrEnvelopeError},
		"bad json":     {`{"items":`, ErrInvalidResponse},
		"trailing":     {`{"status":"success"} {}`, ErrInvalidResponse},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Endpoints[0].Envelope = env
			doer := newDoer(map[string][]reply{"GET /base/items": {ok(tc.body)}})
			if tc.want == nil {
				mustRun(t, baseOpts(p, doer))
				return
			}
			runErr(t, baseOpts(p, doer), tc.want)
		})
	}
}

func TestQueryTemplatesAndRepeatedParams(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].Query = []collectorpack.QueryParam{
		{Name: "include[]", Values: []string{"teams", "owners"}},
		{Name: "since", Value: "{{window.start_rfc3339}}"},
		{Name: "until", Value: "{{window.end_rfc3339}}"},
		{Name: "start", Value: "{{window.start_unix_nano}}"},
		{Name: "end", Value: "{{window.end_unix}}"},
		{Name: "end_ns", Value: "{{window.end_unix_nano}}"},
		{Name: "s", Value: "{{window.start_unix}}"},
		{Name: "after", Value: "{{cursor}}"},
		{Name: "region", Value: "{{config.region}}"},
		{Name: "static", Value: "a b"},
	}
	start := testNow.Add(-time.Hour)
	doer := newDoer(nil)
	opts := baseOpts(p, doer)
	opts.WindowStart = start
	opts.ScopeCursor = "c1"
	opts.Config = map[string]any{"region": "us-1"}
	if _, err := Run(t.Context(), opts); err == nil {
		t.Fatal("expected unrouted request to fail")
	}
	got := doer.requests[0].URL.RawQuery
	want := "include%5B%5D=teams&include%5B%5D=owners&since=2026-03-04T04%3A06%3A07Z&until=2026-03-04T05%3A06%3A07Z" +
		"&start=1772597167000000000&end=1772600767&end_ns=1772600767000000000&s=1772597167&after=c1&region=us-1&static=a+b"
	if got != want {
		t.Fatalf("query =\n%s\nwant\n%s", got, want)
	}
	// An absent window start and cursor are omitted, not sent empty.
	doer = newDoer(nil)
	opts = baseOpts(p, doer)
	opts.Config = map[string]any{"region": "us-1"}
	_, _ = Run(t.Context(), opts)
	if q := doer.requests[0].URL.Query(); q.Has("since") || q.Has("after") || q.Has("start") || !q.Has("until") {
		t.Fatalf("query = %v", q)
	}
	// A missing config key fails before any request.
	doer = newDoer(nil)
	runErr(t, baseOpts(p, doer), ErrMissingConfig)
	if doer.count() != 0 {
		t.Fatal("request sent with missing config")
	}
}

func TestPostBodyTemplateAndYAML(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints[0].Method = collectorpack.MethodPost
	p.Endpoints[0].Format = collectorpack.FormatYAML
	p.Endpoints[0].Body = map[string]any{"query": "q", "filter": map[string]any{"from": "{{window.end_unix}}", "tags": []any{"{{config.env}}", 3}}}
	body := `{"filter":{"from":"1772600767","tags":["prod",3]},"query":"q"}`
	doer := newDoer(map[string][]reply{"POST /base/items " + body: {ok("items:\n  - id: a\n    name: Alpha\n")}})
	opts := baseOpts(p, doer)
	opts.Config = map[string]any{"env": "prod"}
	result := mustRun(t, opts)
	if len(result.Facts) != 1 || result.Facts[0].Payload["name"] != "Alpha" {
		t.Fatalf("result = %+v", result)
	}
	if ct := doer.requests[0].Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
	runErr(t, baseOpts(p, newDoer(nil)), ErrMissingConfig)
}

func TestDefaultHeadersAreSent(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Connection.DefaultHeaders = map[string]string{"Accept": "application/vnd.example+json", "User-Agent": "custom"}
	p.Connection.PathPrefix = "/v2"
	doer := newDoer(map[string][]reply{"GET /base/v2/items": {ok(`{"items":[]}`)}})
	mustRun(t, baseOpts(p, doer))
	h := doer.requests[0].Header
	if h.Get("Accept") != "application/vnd.example+json" || h.Get("User-Agent") != "custom" {
		t.Fatalf("headers = %v", h)
	}
}

// trackedBody counts bytes read and records Close.
type trackedBody struct {
	r      io.Reader
	read   int
	closed bool
}

func (b *trackedBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	b.read += n
	return n, err
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

type doerFunc func(*http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestResponseBodiesDrainBeforeClose(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		status int
		size   int
		want   error
	}{
		"oversized success": {200, 2021, transport.ErrResponseTooLarge},
		"large error":       {401, 71680, nil},
		"large degraded":    {503, 71680, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Limits.MaxResponseBytes = 1024
			p.Endpoints[0].Degrade = []collectorpack.DegradeRule{{Status: 503, Warning: collectorpack.WarningUnsupported}}
			body := &trackedBody{r: strings.NewReader(strings.Repeat("x", tc.size))}
			opts := baseOpts(p, nil)
			opts.HTTPClient = doerFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tc.status, Header: http.Header{}, Body: body, Request: req}, nil
			})
			_, err := Run(t.Context(), opts)
			switch {
			case tc.want != nil && !errors.Is(err, tc.want):
				t.Fatalf("error = %v, want %v", err, tc.want)
			case tc.status == 401 && err == nil:
				t.Fatal("401 must fail")
			case tc.status == 503 && err != nil:
				t.Fatalf("degraded status failed: %v", err)
			}
			if body.read != tc.size || !body.closed {
				t.Fatalf("read %d of %d bytes, closed = %v", body.read, tc.size, body.closed)
			}
		})
	}
}
