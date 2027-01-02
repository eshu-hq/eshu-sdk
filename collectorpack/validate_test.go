// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

type mutation struct {
	name   string
	mutate func(p *collectorpack.Pack)
	want   string
}

func runMutations(t *testing.T, cases []mutation) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := decodeFull(t)
			tc.mutate(&p)
			err := p.Validate()
			if !errors.Is(err, collectorpack.ErrInvalid) {
				t.Fatalf("Validate() = %v, want ErrInvalid", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() = %v, want mention of %q", err, tc.want)
			}
		})
	}
}

func TestValidateAcceptsFullPack(t *testing.T) {
	t.Parallel()
	if err := decodeFull(t).Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
}

func TestValidateRejectsMetadataLimitsAndConnection(t *testing.T) {
	t.Parallel()
	runMutations(t, []mutation{
		{"api version", func(p *collectorpack.Pack) { p.APIVersion = "collector-pack/v2" }, "api_version"},
		{"name", func(p *collectorpack.Pack) { p.Metadata.Name = "Bad Name" }, "metadata.name"},
		{"version", func(p *collectorpack.Pack) { p.Metadata.Version = "v1" }, "metadata.version"},
		{"source system", func(p *collectorpack.Pack) { p.Metadata.SourceSystem = "" }, "source_system"},
		{"collector kind", func(p *collectorpack.Pack) { p.Metadata.CollectorKind = "X" }, "collector_kind"},
		{"long description", func(p *collectorpack.Pack) { p.Metadata.Description = strings.Repeat("x", 513) }, "metadata text"},
		{"zero max_pages", func(p *collectorpack.Pack) { p.Limits.MaxPages = 0 }, "max_pages"},
		{"raised max_facts", func(p *collectorpack.Pack) { p.Limits.MaxFacts = collectorpack.HardMaxFacts + 1 }, "max_facts"},
		{"tiny max_response_bytes", func(p *collectorpack.Pack) { p.Limits.MaxResponseBytes = 10 }, "max_response_bytes"},
		{"raised retry after", func(p *collectorpack.Pack) { p.Limits.MaxRetryAfterSeconds = 301 }, "max_retry_after_seconds"},
		{"raised concurrency", func(p *collectorpack.Pack) { p.Limits.MaxFanoutConcurrency = 17 }, "max_fanout_concurrency"},
		{"too few endpoints allowed", func(p *collectorpack.Pack) { p.Limits.MaxEndpoints = 2 }, "limits.max_endpoints"},
		{"no hosts", func(p *collectorpack.Pack) { p.Connection.AllowedHosts = nil }, "allowed_hosts"},
		{"ip literal host", func(p *collectorpack.Pack) { p.Connection.AllowedHosts = []string{"169.254.169.254"} }, "allowed_hosts"},
		{"traversal prefix", func(p *collectorpack.Pack) { p.Connection.PathPrefix = "/api/../admin" }, "path_prefix"},
		{"authorization default header", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"Authorization": "x"}
		}, "credential or reserved"},
		{"token-shaped default header", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"X-Session-Token": "x"}
		}, "credential or reserved"},
		{"auth header as default header", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"x-api-token": "x"}
		}, "credential or reserved"},
		{"bad default header name", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"Bad Header": "x"}
		}, "valid HTTP token"},
		{"multiline default header", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"Accept": "a\r\nX-Evil: 1"}
		}, "multi-line"},
		{"too many default headers", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{}
			for _, c := range "abcdefghij" {
				p.Connection.DefaultHeaders["X-"+string(c)] = "v"
			}
		}, "default_headers exceeds"},
		{"duplicate default headers case", func(p *collectorpack.Pack) {
			p.Connection.DefaultHeaders = map[string]string{"Accept": "application/json", "accept": "text/plain"}
		}, "duplicate"},
	})
}

func TestValidateAuthRejectsLiteralSecretsWithoutEchoingThem(t *testing.T) {
	t.Parallel()
	const secret = "u+p3rS3cretValue/xyz=="
	p := decodeFull(t)
	p.Auth.SecretEnv = secret
	err := p.Validate()
	if !errors.Is(err, collectorpack.ErrInvalid) || !strings.Contains(err.Error(), "auth.secret_env") {
		t.Fatalf("Validate() = %v, want auth.secret_env rejection", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatal("validation error echoed the literal secret")
	}
	p = decodeFull(t)
	p.Auth = collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: map[string]string{"X-Key": secret}}
	if err := p.Validate(); err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("Validate() = %v, want rejection without echo", err)
	}
}

func TestValidateAuthModes(t *testing.T) {
	t.Parallel()
	valid := []collectorpack.Auth{
		{Type: collectorpack.AuthNone},
		{Type: collectorpack.AuthBearer, SecretEnv: "API_TOKEN"},
		{Type: collectorpack.AuthBasic, UsernameEnv: "API_USER", PasswordEnv: "API_PASS"},
		{Type: collectorpack.AuthHeader, HeaderName: "X-Key", SecretEnv: "API_KEY"},
		{Type: collectorpack.AuthHeaders, Headers: map[string]string{"DD-API-KEY": "DD_API_KEY", "DD-APPLICATION-KEY": "DD_APP_KEY"}},
		{Type: collectorpack.AuthBearer, SecretEnv: "API_TOKEN", TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "ORG_ID", Required: true}},
		{Type: collectorpack.AuthHeader, HeaderName: "X-Key", SecretEnv: "API_KEY", TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "ORG_ID"}},
	}
	for i, auth := range valid {
		p := decodeFull(t)
		p.Auth = auth
		if err := p.Validate(); err != nil {
			t.Errorf("valid auth %d: Validate() = %v", i, err)
		}
	}
	runMutations(t, []mutation{
		{"unknown type", func(p *collectorpack.Pack) { p.Auth.Type = "oauth" }, "auth.type"},
		{"bearer without env", func(p *collectorpack.Pack) { p.Auth = collectorpack.Auth{Type: collectorpack.AuthBearer} }, "auth.secret_env is required"},
		{"none with env", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthNone, SecretEnv: "X_Y"}
		}, "not allowed"},
		{"basic with header", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "A_B", PasswordEnv: "C_D", HeaderName: "X"}
		}, "header_name is not allowed"},
		{"lowercase env", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "user", PasswordEnv: "C_D"}
		}, "auth.username_env"},
		{"bad auth header name", func(p *collectorpack.Pack) { p.Auth.HeaderName = "X Key" }, "valid HTTP token"},
		{"multiline prefix", func(p *collectorpack.Pack) { p.Auth.Prefix = "Token\n" }, "auth.prefix"},
		{"bad headers header", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: map[string]string{"X Key": "A_B"}}
		}, "valid HTTP token"},
		{"too many headers", func(p *collectorpack.Pack) {
			h := map[string]string{}
			for _, c := range "abcdefghij" {
				h["X-"+string(c)] = "A_B"
			}
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: h}
		}, "auth.headers exceeds"},
		{"duplicate auth headers case", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{Type: collectorpack.AuthHeaders, Headers: map[string]string{
				"DD-API-KEY": "DD_API_KEY", "dd-api-key": "DD_APP_KEY",
			}}
		}, "duplicate"},
		{"tenant both sources", func(p *collectorpack.Pack) { p.Auth.TenantHeader.Env = "ORG_ID" }, "exactly one of config_key or env"},
		{"tenant reserved", func(p *collectorpack.Pack) { p.Auth.TenantHeader.HeaderName = "Cookie" }, "credential or reserved"},
		{"tenant bad name", func(p *collectorpack.Pack) { p.Auth.TenantHeader.HeaderName = "" }, "valid HTTP token"},
		{"tenant bad config", func(p *collectorpack.Pack) { p.Auth.TenantHeader.ConfigKey = "Tenant" }, "config_key"},
		{"tenant bad env", func(p *collectorpack.Pack) {
			p.Auth.TenantHeader = &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "org"}
		}, "tenant_header.env"},
		{"tenant collides with auth header_name", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{
				Type: collectorpack.AuthHeader, HeaderName: "X-Org", SecretEnv: "API_KEY",
				TenantHeader: &collectorpack.TenantHeader{HeaderName: "x-org", Env: "ORG_ID"},
			}
		}, "collides with an auth header"},
		{"tenant collides with auth headers key", func(p *collectorpack.Pack) {
			p.Auth = collectorpack.Auth{
				Type: collectorpack.AuthHeaders, Headers: map[string]string{"DD-API-KEY": "DD_API_KEY", "X-Org": "DD_ORG"},
				TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-ORG", Env: "ORG_ID"},
			}
		}, "collides with an auth header"},
	})
}

func TestTemplateHelpers(t *testing.T) {
	t.Parallel()
	got, err := collectorpack.ExpandTemplate("a={{ cursor }}&b={{window.end_unix}}", func(expr string) (string, error) {
		return "<" + expr + ">", nil
	})
	if err != nil || got != "a=<cursor>&b=<window.end_unix>" {
		t.Fatalf("ExpandTemplate = %q, %v", got, err)
	}
	for _, bad := range []string{"a{{b", "a}}", "{{x}} }}"} {
		if _, err := collectorpack.ExpandTemplate(bad, func(string) (string, error) { return "", nil }); err == nil {
			t.Errorf("ExpandTemplate(%q) = nil error", bad)
		}
	}
	boom := errors.New("boom")
	if _, err := collectorpack.ExpandTemplate("{{x}}", func(string) (string, error) { return "", boom }); !errors.Is(err, boom) {
		t.Fatalf("resolver error not propagated: %v", err)
	}
	path, err := collectorpack.ExpandPath("/s/{id}/x/{id}", func(p string) (string, error) { return p + "1", nil })
	if err != nil || path != "/s/id1/x/id1" {
		t.Fatalf("ExpandPath = %q, %v", path, err)
	}
	for _, bad := range []string{"/s/{ID}", "/s/{id}/{", "/a}/{id}"} {
		if _, err := collectorpack.ExpandPath(bad, func(string) (string, error) { return "v", nil }); err == nil {
			t.Errorf("ExpandPath(%q) = nil error", bad)
		}
	}
	if _, err := collectorpack.ExpandPath("/s/{id}", func(string) (string, error) { return "", boom }); !errors.Is(err, boom) {
		t.Fatal("ExpandPath must propagate value errors")
	}
	for id, want := range map[string]bool{
		"PABC123": true, "a.b_c-d": true, "": false, "../etc": false, "a/b": false, "..": false,
		".hidden": false, strings.Repeat("a", 64): true, strings.Repeat("a", 65): false,
	} {
		if got := collectorpack.ValidPathID(id); got != want {
			t.Errorf("ValidPathID(%q) = %t, want %t", id, got, want)
		}
	}
	for path, want := range map[string]bool{
		"a": true, "a.0.b": true, "": false, "a..b": false, "a b": false,
		strings.Repeat("a.", 12) + "a": false,
	} {
		if got := collectorpack.ValidFieldPath(path); got != want {
			t.Errorf("ValidFieldPath(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestEnumsAreClosed(t *testing.T) {
	t.Parallel()
	if len(collectorpack.TransformOps()) != 19 || len(collectorpack.PredicateOps()) != 10 {
		t.Fatal("closed operator sets changed size")
	}
	if !collectorpack.WarningDeadlineCutoff.Valid() || collectorpack.WarningDeadlineCutoff.Degradable() {
		t.Fatal("engine warnings are valid but never degradable")
	}
	if collectorpack.WarningKind("oops").Valid() || collectorpack.TransformOp("regex").Valid() {
		t.Fatal("unknown enum values must be invalid")
	}
	if len(collectorpack.WarningKinds()) != 10 || len(collectorpack.DegradeWarnings()) != 5 {
		t.Fatal("warning sets changed size")
	}
}
