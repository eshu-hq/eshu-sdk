// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func TestRunEmitsCanonicalFacts(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{
		"GET /base/items": {ok(`{"items":[{"id":"b","name":"Bee"},{"name":"no id"},{"id":"a","name":""},{"id":"b","name":"Bee"}]}`)},
	})
	result := mustRun(t, baseOpts(basePack(), doer))
	if got, want := payloadIDs(result), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("fact ids = %v, want %v", got, want)
	}
	first := result.Facts[0]
	if first.StableFactKey != "src:a" || first.FactKind != "observability.source_instance" ||
		first.SchemaVersion != "1.0.0" || first.SourceConfidence != "reported" ||
		first.ScopeID != "scope-1" || first.GenerationID != "gen-1" ||
		first.CollectorKind != "http_pack" || !first.ObservedAt.Equal(testNow) {
		t.Fatalf("envelope = %+v", first)
	}
	if _, present := first.Payload["name"]; present {
		t.Fatal("omit_empty name must be dropped when empty")
	}
	want := Stats{RequestsExecuted: 1, PagesFetched: 1, ItemsExtracted: 4, FactsEmitted: 2, FactsSuppressed: 2}
	if result.Stats != want {
		t.Fatalf("stats = %+v, want %+v", result.Stats, want)
	}
	req := doer.requests[0]
	if req.Header.Get("Authorization") != "Bearer "+testSecret || req.Header.Get("User-Agent") != userAgent {
		t.Fatalf("request headers = %v", req.Header)
	}
}

func TestRunIsDeterministic(t *testing.T) {
	t.Parallel()
	body := `{"items":[{"id":"z"},{"id":"m"},{"id":"a","name":"x"}]}`
	var outputs []string
	for range 3 {
		doer := newDoer(map[string][]reply{"GET /base/items": {ok(body)}})
		data, err := json.Marshal(mustRun(t, baseOpts(basePack(), doer)))
		if err != nil {
			t.Fatal(err)
		}
		outputs = append(outputs, string(data))
	}
	if outputs[0] != outputs[1] || outputs[1] != outputs[2] {
		t.Fatalf("outputs differ:\n%s\n%s", outputs[0], outputs[1])
	}
}

func TestRunOptionsFailClosedBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	mutate := map[string]struct {
		edit func(*RunOptions)
		want error
	}{
		"nil base":       {func(o *RunOptions) { o.BaseURL = nil }, ErrInvalidOptions},
		"nil client":     {func(o *RunOptions) { o.HTTPClient = nil }, ErrInvalidOptions},
		"host":           {func(o *RunOptions) { o.BaseURL, _ = url.Parse("https://evil.example.net") }, ErrInvalidOptions},
		"scheme":         {func(o *RunOptions) { o.BaseURL, _ = url.Parse("http://api.example.com") }, ErrInvalidOptions},
		"query":          {func(o *RunOptions) { o.BaseURL, _ = url.Parse("https://api.example.com/?a=b") }, ErrInvalidOptions},
		"invalid pack":   {func(o *RunOptions) { o.Pack.APIVersion = "v0" }, collectorpack.ErrInvalid},
		"nil env lookup": {func(o *RunOptions) { o.EnvLookup = nil }, ErrMissingSecret},
		"empty secret":   {func(o *RunOptions) { o.EnvLookup = envMap(map[string]string{"EXAMPLE_TOKEN": ""}) }, ErrMissingSecret},
		"bad config":     {func(o *RunOptions) { o.Config = map[string]any{"x": struct{}{}} }, ErrInvalidOptions},
	}
	for name, tc := range mutate {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doer := newDoer(nil)
			opts := baseOpts(basePack(), doer)
			tc.edit(&opts)
			runErr(t, opts, tc.want)
			if doer.count() != 0 {
				t.Fatalf("%d requests sent before validation failed", doer.count())
			}
		})
	}
}

func TestRunInjectsEveryAuthMode(t *testing.T) {
	t.Parallel()
	env := map[string]string{"USER_NAME": "svc-user", "USER_PASS": "pass-word-123", "TOKEN_A": "token-a-value", "TENANT_ENV": "tenant-9"}
	cases := map[string]struct {
		auth   collectorpack.Auth
		config map[string]any
		want   map[string]string
	}{
		"none":  {collectorpack.Auth{Type: collectorpack.AuthNone}, nil, map[string]string{"Authorization": ""}},
		"basic": {collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "USER_NAME", PasswordEnv: "USER_PASS"}, nil, map[string]string{"Authorization": "Basic c3ZjLXVzZXI6cGFzcy13b3JkLTEyMw=="}},
		"header": {
			collectorpack.Auth{Type: collectorpack.AuthHeader, HeaderName: "X-Api-Key-Id", SecretEnv: "TOKEN_A", Prefix: "Token token="},
			nil,
			map[string]string{"X-Api-Key-Id": "Token token=token-a-value"},
		},
		"headers": {
			collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: map[string]string{"X-App-Id": "TOKEN_A", "X-Org-Id": "USER_NAME"}},
			nil,
			map[string]string{"X-App-Id": "token-a-value", "X-Org-Id": "svc-user"},
		},
		"tenant config": {
			collectorpack.Auth{Type: collectorpack.AuthNone, TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Scope-OrgID", ConfigKey: "tenant", Required: true}},
			map[string]any{"tenant": "org-1"},
			map[string]string{"X-Scope-OrgID": "org-1"},
		},
		"tenant env": {
			collectorpack.Auth{Type: collectorpack.AuthNone, TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Scope-OrgID", Env: "TENANT_ENV"}},
			nil,
			map[string]string{"X-Scope-OrgID": "tenant-9"},
		},
		"tenant optional missing": {
			collectorpack.Auth{Type: collectorpack.AuthNone, TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Scope-OrgID", ConfigKey: "tenant"}},
			nil,
			map[string]string{"X-Scope-OrgID": ""},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Auth = tc.auth
			doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[]}`)}})
			opts := baseOpts(p, doer)
			opts.EnvLookup = envMap(env)
			opts.Config = tc.config
			mustRun(t, opts)
			for header, want := range tc.want {
				if got := doer.requests[0].Header.Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
		})
	}
}

func TestRunMissingCredentialsFailClosed(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		auth collectorpack.Auth
		want error
	}{
		"basic user": {collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "NOPE_USER", PasswordEnv: "EXAMPLE_TOKEN"}, ErrMissingSecret},
		"basic pass": {collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "EXAMPLE_TOKEN", PasswordEnv: "NOPE_PASS"}, ErrMissingSecret},
		"header":     {collectorpack.Auth{Type: collectorpack.AuthHeader, HeaderName: "X-Key-Id", SecretEnv: "NOPE_KEY"}, ErrMissingSecret},
		"headers":    {collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: map[string]string{"X-App-Id": "NOPE_KEY"}}, ErrMissingSecret},
		"tenant env": {collectorpack.Auth{Type: collectorpack.AuthNone, TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "NOPE_ORG", Required: true}}, ErrMissingSecret},
		"tenant config": {
			collectorpack.Auth{Type: collectorpack.AuthNone, TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", ConfigKey: "org", Required: true}},
			ErrMissingConfig,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Auth = tc.auth
			doer := newDoer(nil)
			runErr(t, baseOpts(p, doer), tc.want)
			if doer.count() != 0 {
				t.Fatal("request sent without credentials")
			}
		})
	}
}

func TestRunFailsClosedOnSecretLeak(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","name":"` + testSecret + `"}]}`)}})
	err := runFail(t, baseOpts(basePack(), doer), ErrSecretLeak)
	if strings.Contains(err.Error(), testSecret) {
		t.Fatal("leak error echoes the secret")
	}
	// The same response with an unrelated value is emitted.
	doer = newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","name":"harmless"}]}`)}})
	mustRun(t, baseOpts(basePack(), doer))
}

func TestRunRedactsSecretsInErrors(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Mappings[0].Fields["labels"] = collectorpack.FieldSpec{Path: "labels"}
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","labels":{"` + testSecret + `":1}}]}`)}})
	err := runFail(t, baseOpts(p, doer), ErrInvalidPayload)
	if strings.Contains(err.Error(), testSecret) || !errors.Is(err, ErrSecretLeak) {
		t.Fatalf("error = %v, want redacted and marked as a leak", err)
	}
}

func TestRunRejectsUnsafeOrOffSchemaPayloads(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"sensitive nested key": `{"items":[{"id":"a","labels":{"password":"x"}}]}`,
		"schema type":          `{"items":[{"id":"a","name":7}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Mappings[0].Fields["labels"] = collectorpack.FieldSpec{Path: "labels", OmitEmpty: true}
			doer := newDoer(map[string][]reply{"GET /base/items": {ok(body)}})
			runErr(t, baseOpts(p, doer), ErrInvalidPayload)
		})
	}
}

func TestRunEnforcesMaxFacts(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Limits.MaxFacts = 2
	body := `{"items":[{"id":"a"},{"id":"b"}]}`
	mustRun(t, baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(body)}})))
	body = `{"items":[{"id":"a"},{"id":"b"},{"id":"c"}]}`
	runErr(t, baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(body)}})), ErrMaxFactsExceeded)
}

func TestToCollectorFactsLinksSourceRef(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a"}]}`)}})
	result := mustRun(t, baseOpts(basePack(), doer))
	facts := ToCollectorFacts(result.Facts, "example")
	if len(facts) != 1 {
		t.Fatalf("facts = %d", len(facts))
	}
	f := facts[0]
	if f.StableKey != "src:a" || f.SourceRef.FactKey != f.StableKey || f.SourceRef.SourceSystem != "example" ||
		f.SourceRef.ScopeID != "scope-1" || f.SourceConfidence != collector.SourceConfidenceReported {
		t.Fatalf("fact = %+v", f)
	}
	if err := collector.ValidateFactPayload(f); err != nil {
		t.Fatalf("ValidateFactPayload() = %v", err)
	}
}

// shortSecret is shorter than any length floor a leak scan might apply.
const shortSecret = "short7x"

func TestRunFailsClosedOnShortSecretLeak(t *testing.T) {
	t.Parallel()
	withShort := func(p collectorpack.Pack, doer *fakeDoer) RunOptions {
		opts := baseOpts(p, doer)
		opts.EnvLookup = envMap(map[string]string{"EXAMPLE_TOKEN": shortSecret})
		return opts
	}
	degraded := basePack()
	degraded.Endpoints[0].ID = shortSecret
	degraded.Endpoints[0].Degrade = []collectorpack.DegradeRule{{Status: 503, Warning: collectorpack.WarningUnsupported}}
	degraded.Mappings[0].Endpoint = shortSecret
	cursor := basePack()
	cursor.Endpoints[0].ScopeCursor = &collectorpack.ScopeCursorSpec{Field: "ts", Strategy: collectorpack.CursorLastValue}
	labeled := basePack()
	labeled.Mappings[0].Fields["labels"] = collectorpack.FieldSpec{Path: "labels"}
	cases := map[string]struct {
		pack collectorpack.Pack
		body reply
	}{
		"payload": {basePack(), ok(`{"items":[{"id":"a","name":"` + shortSecret + `"}]}`)},
		"warning": {degraded, reply{status: 503}},
		"cursor":  {cursor, ok(`{"items":[{"id":"a","ts":"` + shortSecret + `"}]}`)},
		"error":   {labeled, ok(`{"items":[{"id":"a","labels":{"password_` + shortSecret + `":1}}]}`)},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doer := newDoer(map[string][]reply{"GET /base/items": {tc.body}})
			err := runFail(t, withShort(tc.pack, doer), ErrSecretLeak)
			if strings.Contains(err.Error(), shortSecret) {
				t.Fatalf("error echoes the short secret: %v", err)
			}
		})
	}
	doer := newDoer(map[string][]reply{"GET /base/items": {ok(`{"items":[{"id":"a","name":"harmless"}]}`)}})
	mustRun(t, withShort(basePack(), doer))
}

func TestRunFailsClosedOnTenantEnvLeak(t *testing.T) {
	t.Parallel()
	const tenant = "tenant-org-42"
	p := basePack()
	p.Auth.TenantHeader = &collectorpack.TenantHeader{HeaderName: "X-Scope-OrgID", Env: "TENANT_ENV"}
	opts := func(body string) RunOptions {
		o := baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(body)}}))
		o.EnvLookup = envMap(map[string]string{"EXAMPLE_TOKEN": testSecret, "TENANT_ENV": tenant})
		return o
	}
	err := runFail(t, opts(`{"items":[{"id":"a","name":"`+tenant+`"}]}`), ErrSecretLeak)
	if strings.Contains(err.Error(), tenant) {
		t.Fatal("leak error echoes the tenant value")
	}
	mustRun(t, opts(`{"items":[{"id":"a","name":"harmless"}]}`))
}
