// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package urlredact_test

import (
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector/urlredact"
)

func TestSanitizeURL(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "   ", want: ""},
		{name: "unparseable fails closed", in: "https://[::1", want: ""},
		{name: "opaque userinfo fails closed", in: "svc:SECRET@host.internal:5432/path", want: ""},
		{name: "purl preserved", in: "pkg:npm/lodash@4.17.21", want: "pkg:npm/lodash@4.17.21"},
		{name: "opaque purl strips fragment credentials", in: "pkg:npm/lodash@4.17.21#access_token=secret", want: "pkg:npm/lodash@4.17.21"},
		{name: "opaque urn strips fragment", in: "urn:example:item#secret=abc", want: "urn:example:item"},
		{name: "schemeless path strips fragment", in: "relative/path#token=xyz", want: "relative/path"},
		{name: "fragment only becomes empty", in: "#access_token=secret", want: ""},
		{
			name: "strips userinfo and sensitive query keys",
			in:   "https://user:pass@registry.example.com/v2/repo/manifests/latest?page=2&access_token=tok&X-Amz-Signature=abc&sig=123",
			want: "https://registry.example.com/v2/repo/manifests/latest?page=2",
		},
		{
			name: "strips fragment credentials with query",
			in:   "https://example.com/repo?x=1#access_token=secret",
			want: "https://example.com/repo?x=1",
		},
		{
			name: "strips fragment credentials alone",
			in:   "https://example.com/repo#access_token=secret",
			want: "https://example.com/repo",
		},
		{
			name: "strips opaque fragment",
			in:   "https://example.com/repo#section",
			want: "https://example.com/repo",
		},
		{
			name: "clean url unchanged",
			in:   "https://registry.example.com/v2/repo/tags/list?n=50",
			want: "https://registry.example.com/v2/repo/tags/list?n=50",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := urlredact.SanitizeURL(tc.in); got != tc.want {
				t.Fatalf("SanitizeURL(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// OCI registry and signed-URL flows move credentials in query parameters
// under a handful of conventional names. SanitizeURL must drop every one of
// them, one by one, while leaving unrelated parameters intact.
func TestSanitizeURLDropsOCISensitiveQueryKeys(t *testing.T) {
	t.Parallel()

	keys := []string{
		"access_token", "api_key", "apikey", "auth", "authorization", "jwt",
		"key", "password", "passwd", "secret", "sig", "signature", "token",
		"x-amz-credential", "x-amz-security-token", "x-amz-signature",
	}
	if len(keys) != 16 {
		t.Fatalf("OCI sensitive key list has %d entries, want 16", len(keys))
	}
	for _, key := range keys {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			in := "https://registry.example.com/v2/repo/manifests/latest?digest=sha256:abc&" + key + "=SECRET-VALUE"
			want := "https://registry.example.com/v2/repo/manifests/latest?digest=sha256%3Aabc"
			got := urlredact.SanitizeURL(in)
			if got != want {
				t.Fatalf("SanitizeURL(%q) = %q, want %q", in, got, want)
			}
			if strings.Contains(got, "SECRET-VALUE") || strings.Contains(got, key+"=") {
				t.Fatalf("SanitizeURL kept credential parameter %q: %q", key, got)
			}
		})
	}

	t.Run("all keys together", func(t *testing.T) {
		t.Parallel()
		var in strings.Builder
		in.WriteString("https://registry.example.com/v2/repo/tags/list?n=10")
		for _, key := range keys {
			in.WriteString("&" + key + "=SECRET-VALUE")
		}
		got := urlredact.SanitizeURL(in.String())
		want := "https://registry.example.com/v2/repo/tags/list?n=10"
		if got != want {
			t.Fatalf("SanitizeURL(all keys) = %q, want %q", got, want)
		}
	})

	t.Run("fragment only stripping", func(t *testing.T) {
		t.Parallel()
		for in, want := range map[string]string{
			"https://registry.example.com/v2/repo#access_token=SECRET": "https://registry.example.com/v2/repo",
			"https://registry.example.com/v2/repo#section":             "https://registry.example.com/v2/repo",
			"#token=SECRET": "",
		} {
			if got := urlredact.SanitizeURL(in); got != want {
				t.Fatalf("SanitizeURL(%q) = %q, want %q", in, got, want)
			}
		}
	})

	t.Run("userinfo redaction", func(t *testing.T) {
		t.Parallel()
		for in, want := range map[string]string{
			"https://user:SECRET@registry.example.com/v2/repo":      "https://registry.example.com/v2/repo",
			"https://SECRET@registry.example.com/v2/repo?token=abc": "https://registry.example.com/v2/repo",
		} {
			got := urlredact.SanitizeURL(in)
			if got != want {
				t.Fatalf("SanitizeURL(%q) = %q, want %q", in, got, want)
			}
			if strings.Contains(got, "SECRET") {
				t.Fatalf("SanitizeURL kept userinfo credential: %q", got)
			}
		}
	})
}
