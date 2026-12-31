// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance_test

import (
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/conformance"
)

func TestRecordProducerFixtureRejectsLoopbackAndUnspecifiedURLs(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		url  string
	}{
		{"ipv4 loopback", "http://127.0.0.1:41234/rest/json/cves/2.0"},
		{"ipv4 loopback /8", "http://127.9.9.9/api"},
		{"localhost", "http://localhost:8080/feed.json"},
		{"localhost subdomain", "https://api.localhost/v1"},
		{"ipv6 loopback", "http://[::1]:9/epss"},
		{"ipv4 unspecified", "http://0.0.0.0:7/epss"},
		{"ipv6 unspecified", "http://[::]:8080/epss"},
		{"ipv4-mapped ipv6 loopback", "http://[::ffff:127.0.0.1]:8080/epss"},
		{"bracketed markdown loopback", "[http://127.0.0.1:8080/x]"},
		{"malformed http url", "http://127.0.0.1:badport/api"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
			res.Facts[0].Payload["note"] = "fetched from " + tc.url + "."
			if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
				t.Fatalf("RecordProducerFixture accepted %q, want loopback/malformed rejection", tc.url)
			}
		})
	}
}

func TestRecordProducerFixtureRejectsSensitiveKeysAndHandlesAzureTagException(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)

	for _, key := range []string{"api_key", "password", "nested_secret"} {
		t.Run("rejects "+key, func(t *testing.T) {
			t.Parallel()
			res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
			res.Facts[0].Payload[key] = "not-allowed"
			if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
				t.Fatalf("RecordProducerFixture accepted sensitive key %q, want rejection", key)
			}
		})
	}

	t.Run("allows safe value-bound keys and rejects unsafe values under them", func(t *testing.T) {
		t.Parallel()
		res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
		res.Facts[0].Payload["env_from_secret"] = false
		res.Facts[0].Payload["secret_mount_count"] = 2
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err != nil {
			t.Fatalf("safe allowlisted keys failed: %v", err)
		}

		res.Facts[0].Payload["env_from_secret"] = "leaked-value"
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("unsafe string under env_from_secret succeeded, want rejection")
		}
	})

	t.Run("handles azure_tag_observation v1.0.0 HMAC markers safely", func(t *testing.T) {
		t.Parallel()
		validMarker := "redacted:hmac-sha256:" + strings.Repeat("a", 64)
		res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
		res.Facts[0].Kind = "azure_tag_observation"
		res.Facts[0].SchemaVersion = "1.0.0"
		res.Facts[0].Payload = map[string]any{
			"tag_value_fingerprints": map[string]any{
				"api_key": validMarker,
			},
		}
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err != nil {
			t.Fatalf("valid azure_tag_observation failed: %v", err)
		}

		// Plaintext tag value under tag_value_fingerprints must fail closed.
		res.Facts[0].Payload["tag_value_fingerprints"] = map[string]any{
			"api_key": "redacted:hmac-sha256:" + strings.Repeat("Z", 64),
		}
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("azure_tag_observation with uppercase non-hex marker succeeded, want rejection")
		}

		res.Facts[0].Payload["tag_value_fingerprints"] = "not-a-map"
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("azure_tag_observation with non-map tag_value_fingerprints succeeded, want rejection")
		}

		// Sensitive key outside tag_value_fingerprints still fails closed.
		res.Facts[0].Payload = map[string]any{
			"tag_value_fingerprints": map[string]any{"api_key": validMarker},
			"password":               "leaked",
		}
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("azure_tag_observation with extra sensitive key succeeded, want rejection")
		}
	})
}

func TestRecordProducerFixtureRejectsCredentialsAndSecretIndicators(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		value  string
		secret string
	}{
		{"credential url user:pass", "https://alice:supersecretpass@example.test/api", "supersecretpass"},
		{"credential url user-only", "https://onlytoken@example.test/api", "onlytoken"},
		{"pem private key", "-----BEGIN RSA PRIVATE KEY-----\nMIIE...", "MIIE"},
		{"aws access key", "key AKIAIOSFODNN7EXAMPLE leaked", "AKIAIOSFODNN7EXAMPLE"},
		{"github classic pat", "tok ghp_1234567890abcdefghij123456", "ghp_1234567890abcdefghij123456"},
		{"github fine-grained pat", "tok github_pat_1234567890abcdefghij123456", "github_pat_1234567890abcdefghij123456"},
		{"gitlab pat", "tok glpat-1234567890abcdefghij", "glpat-1234567890abcdefghij"},
		{"non-redacted bearer", "Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.payload.sig", "eyJhbGciOiJIUzI1NiJ9"},
		{"angle-bracketed non-redacted bearer", "Bearer <my-live-token-123>", "my-live-token-123"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
			res.Facts[0].Payload["note"] = tc.value
			_, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{})
			if err == nil {
				t.Fatalf("RecordProducerFixture accepted %s, want rejection", tc.name)
			}
			if strings.Contains(err.Error(), tc.secret) {
				t.Fatalf("error message echoed secret %q: %v", tc.secret, err)
			}
		})
	}

	t.Run("rejects raw secret inside claim.fencing_token", func(t *testing.T) {
		t.Parallel()
		res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
		res.Claim.FencingToken = "ghp_1234567890abcdefghij123456"
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("raw secret in claim.fencing_token succeeded, want rejection")
		}
	})

	t.Run("accepts explicitly redacted Bearer placeholders", func(t *testing.T) {
		t.Parallel()
		for _, placeholder := range []string{
			"Bearer <redacted>",
			"Bearer [REDACTED]",
			"Bearer REDACTED",
			"Bearer ***",
			"Bearer redacted:hmac-sha256:0123456789abcdef",
		} {
			res := producerFixtureResult(observed, "gen-1", "https://api.example.test/v1")
			res.Facts[0].Payload["note"] = placeholder
			if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err != nil {
				t.Fatalf("redacted bearer %q failed: %v", placeholder, err)
			}
		}
	})
}

func TestRecordProducerFixtureEnforcePlaceholderHosts(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)

	for _, allowedURL := range []string{
		"https://example.test/v1",
		"https://api.example.test/v1",
		"https://example.com/v1",
		"https://sub.example.org/v1",
		"https://example.net/v1",
		"component://scorecard/snapshot/1",
	} {
		t.Run("allows "+allowedURL, func(t *testing.T) {
			t.Parallel()
			res := producerFixtureResult(observed, "gen-1", allowedURL)
			if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{
				EnforcePlaceholderHosts: true,
			}); err != nil {
				t.Fatalf("EnforcePlaceholderHosts rejected %q: %v", allowedURL, err)
			}
		})
	}

	for _, disallowedURL := range []string{
		"https://api.github.com/repos/org/repo",
		"https://notexample.test/v1",
		"https://example.test.evil.invalid/v1",
	} {
		t.Run("rejects "+disallowedURL, func(t *testing.T) {
			t.Parallel()
			res := producerFixtureResult(observed, "gen-1", disallowedURL)
			if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{
				EnforcePlaceholderHosts: true,
			}); err == nil {
				t.Fatalf("EnforcePlaceholderHosts accepted %q, want rejection", disallowedURL)
			}
		})
	}

	t.Run("AllowedURLHosts permits listed host and rejects unlisted hosts", func(t *testing.T) {
		t.Parallel()
		opts := conformance.ProducerFixtureOptions{
			AllowedURLHosts: []string{"API.GitHub.com."},
		}
		okRes := producerFixtureResult(observed, "gen-1", "https://api.github.com/repos/org/repo")
		if _, err := conformance.RecordProducerFixture(okRes, opts); err != nil {
			t.Fatalf("allowlisted host failed: %v", err)
		}

		badRes := producerFixtureResult(observed, "gen-1", "https://other.live.invalid/v1")
		if _, err := conformance.RecordProducerFixture(badRes, opts); err == nil {
			t.Fatal("unlisted live host succeeded when AllowedURLHosts set, want rejection")
		}
	})

	t.Run("missing scope_id falls back to bare canonical-generation prefix", func(t *testing.T) {
		t.Parallel()
		res := collector.Result{
			ProtocolVersion: collector.ProtocolVersionV1Alpha1,
			State:           collector.ResultComplete,
			Facts: []collector.Fact{{
				Kind:      producerTestKind,
				StableKey: "k1",
				Payload:   map[string]any{"score": 1, "target_url": "https://example.test/v1"},
			}},
		}
		artifact, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{})
		if err != nil {
			t.Fatalf("RecordProducerFixture() error = %v", err)
		}
		if !strings.Contains(string(artifact.CanonicalJSON), `"generation_id": "canonical-generation"`) {
			t.Fatalf("expected bare canonical-generation fallback:\n%s", artifact.CanonicalJSON)
		}
	})
}

func TestRecordProducerFixtureSecretScanningDetectorFields(t *testing.T) {
	t.Parallel()

	observed := time.Date(2026, time.June, 9, 15, 0, 0, 0, time.UTC)

	t.Run("admits version 1 secret_type and secret_type_display_name metadata", func(t *testing.T) {
		t.Parallel()
		res := producerFixtureResult(observed, "gen-1", "https://api.example.test/repos/org/repo/secret-scanning/alerts/1")
		res.Facts[0].Kind = "security_alert.secret_scanning_alert"
		res.Facts[0].SchemaVersion = "1.0.0"
		res.Facts[0].Payload = map[string]any{
			"provider":                 "github",
			"provider_alert_id":        "1",
			"provider_state":           "open",
			"repository_id":            "repo-1",
			"repository_name":          "org/repo",
			"secret_type":              "github_personal_access_token",
			"secret_type_display_name": "GitHub Personal Access Token",
		}
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{
			EnforcePlaceholderHosts: true,
		}); err != nil {
			t.Fatalf("RecordProducerFixture(secret_scanning_alert) error = %v, want nil", err)
		}
	})

	t.Run("rejects raw secret value key on secret_scanning_alert", func(t *testing.T) {
		t.Parallel()
		res := producerFixtureResult(observed, "gen-1", "https://api.example.test/repos/org/repo/secret-scanning/alerts/1")
		res.Facts[0].Kind = "security_alert.secret_scanning_alert"
		res.Facts[0].SchemaVersion = "1.0.0"
		res.Facts[0].Payload = map[string]any{
			"provider":    "github",
			"secret_type": "github_personal_access_token",
			"snippet":     "leaked-value",
		}
		if _, err := conformance.RecordProducerFixture(res, conformance.ProducerFixtureOptions{}); err == nil {
			t.Fatal("RecordProducerFixture(secret_scanning_alert with snippet) error = nil, want rejection")
		}
	})
}
