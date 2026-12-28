// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package urlredact_test

import (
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
