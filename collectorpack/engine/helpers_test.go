// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

const (
	testSecret  = "ESHU_CANARY_SECRET_EXAMPLE_TOKEN_9f8a7b6c"
	testBaseURL = "https://api.example.com/base"
)

var testNow = time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

// reply is one canned response. A non-nil err is returned from Do.
type reply struct {
	status int
	header http.Header
	body   string
	err    error
}

func ok(body string) reply { return reply{status: 200, body: body} }

// fakeDoer serves replies keyed by "METHOD request-URI[ body]". Each key's
// replies are consumed in order; the last one repeats.
type fakeDoer struct {
	mu       sync.Mutex
	routes   map[string][]reply
	requests []*http.Request
	bodies   []string
}

func newDoer(routes map[string][]reply) *fakeDoer {
	return &fakeDoer{routes: routes}
}

func (f *fakeDoer) Do(req *http.Request) (*http.Response, error) {
	key := req.Method + " " + req.URL.RequestURI()
	var body string
	if req.Body != nil {
		data, _ := io.ReadAll(req.Body)
		body = string(data)
		if body != "" {
			key += " " + body
		}
	}
	f.mu.Lock()
	f.requests = append(f.requests, req)
	f.bodies = append(f.bodies, body)
	replies := f.routes[key]
	if len(replies) > 1 {
		f.routes[key] = replies[1:]
	}
	f.mu.Unlock()
	if len(replies) == 0 {
		return &http.Response{StatusCode: 418, Body: io.NopCloser(strings.NewReader("no route " + key)), Header: http.Header{}}, nil
	}
	r := replies[0]
	if r.err != nil {
		return nil, r.err
	}
	header := r.header
	if header == nil {
		header = http.Header{}
	}
	return &http.Response{StatusCode: r.status, Header: header, Body: io.NopCloser(strings.NewReader(r.body)), Request: req}, nil
}

func (f *fakeDoer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.requests)
}

func envMap(m map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, found := m[name]
		return v, found
	}
}

// basePack is a minimal valid pack: one GET endpoint mapped to
// observability.source_instance with bearer auth.
func basePack() collectorpack.Pack {
	return collectorpack.Pack{
		APIVersion: collectorpack.APIVersion,
		Metadata:   collectorpack.Metadata{Name: "test", Version: "1.0.0", SourceSystem: "example", CollectorKind: "http_pack"},
		Connection: collectorpack.Connection{AllowedHosts: []string{"api.example.com"}},
		Auth:       collectorpack.Auth{Type: collectorpack.AuthBearer, SecretEnv: "EXAMPLE_TOKEN"},
		Limits: collectorpack.Limits{
			MaxPages: 5, MaxFacts: 100, MaxResponseBytes: 4096, MaxRetryAfterSeconds: 5,
			MaxFanoutConcurrency: 2, MaxEndpoints: 4,
		},
		Endpoints: []collectorpack.Endpoint{{ID: "items", Path: "/items", ItemsPath: "items"}},
		Mappings: []collectorpack.Mapping{{
			ID: "item", Endpoint: "items", Kind: "observability.source_instance",
			Identity: collectorpack.IdentitySpec{Mode: collectorpack.IdentityTemplate, Parts: []collectorpack.FieldSpec{{Literal: "src:"}, {Path: "id"}}},
			Fields: map[string]collectorpack.FieldSpec{
				"source_instance_id": {Path: "id"},
				"name":               {Path: "name", OmitEmpty: true},
			},
		}},
	}
}

// sleeps records retry delays without waiting.
type sleeps struct {
	mu     sync.Mutex
	delays []time.Duration
}

func (s *sleeps) sleep(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.delays = append(s.delays, d)
	return ctx.Err()
}

func baseOpts(p collectorpack.Pack, doer *fakeDoer) RunOptions {
	u, _ := url.Parse(testBaseURL)
	s := &sleeps{}
	return RunOptions{
		Pack: p, BaseURL: u, HTTPClient: doer,
		EnvLookup: envMap(map[string]string{"EXAMPLE_TOKEN": testSecret}),
		ScopeID:   "scope-1", GenerationID: "gen-1", Now: testNow, Sleep: s.sleep,
	}
}

func mustRun(t *testing.T, opts RunOptions) RunResult {
	t.Helper()
	result, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return result
}

func runErr(t *testing.T, opts RunOptions, want error) {
	t.Helper()
	_ = runFail(t, opts, want)
}

// runFail is runErr for callers that inspect the returned error text.
func runFail(t *testing.T, opts RunOptions, want error) error {
	t.Helper()
	result, err := Run(context.Background(), opts)
	if !errors.Is(err, want) {
		t.Fatalf("Run() error = %v, want errors.Is %v", err, want)
	}
	if len(result.Facts) != 0 || len(result.Warnings) != 0 {
		t.Fatalf("Run() returned a non-empty result with an error: %+v", result)
	}
	return err
}

func payloadIDs(result RunResult) []string {
	var ids []string
	for _, f := range result.Facts {
		s, _ := f.Payload["source_instance_id"].(string)
		ids = append(ids, s)
	}
	return ids
}

func hasWarning(result RunResult, kind collectorpack.WarningKind) bool {
	for _, w := range result.Warnings {
		if w.Kind == kind {
			return true
		}
	}
	return false
}
