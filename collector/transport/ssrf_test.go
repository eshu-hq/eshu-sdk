// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestIsBlockedIPCoversReservedAndPublicRanges(t *testing.T) {
	t.Parallel()

	blocked := []string{
		"127.0.0.1", "127.255.255.255", "10.0.0.1", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "0.0.0.0", "0.1.2.3", "224.0.0.1",
		"240.0.0.1", "255.255.255.255",
		"::1", "::", "fc00::1", "fd12:3456:789a::1", "fe80::1", "ff02::1",
		"100::1", "64:ff9b::1", "64:ff9b:1::1",
		"::ffff:127.0.0.1", "::ffff:169.254.169.254", "::ffff:10.0.0.1", "::ffff:100.64.0.1",
		"fe80::1%en0",
		"198.18.0.1", "198.19.255.255", "192.0.0.1", "192.0.0.255", "192.88.99.1",
		"fec0::1", "fec0:ffff::1", "::2", "::192.0.2.1", "2002::1", "2002:c000:0201::1",
		"2001::1", "2001:0:4136:e378:8000:63bf:3fff:fdd2",
		"::ffff:0:127.0.0.1", "::ffff:0:169.254.169.254",
		"2001:2::1", "2001:10::1", "2001:20::1", "2001:30::1", "5f00::1",
	}
	for _, raw := range blocked {
		addr := netip.MustParseAddr(raw)
		if !IsBlockedIP(addr) {
			t.Errorf("IsBlockedIP(%s) = false, want true", raw)
		}
	}

	if !IsBlockedIP(netip.Addr{}) {
		t.Error("IsBlockedIP(invalid) = false, want true")
	}

	public := []string{
		"93.184.216.34", "203.0.113.10", "198.51.100.5", "192.0.2.1",
		"2606:2800:220:1:248:1893:25c8:1946", "2001:db8::1",
	}
	for _, raw := range public {
		if IsBlockedIP(netip.MustParseAddr(raw)) {
			t.Errorf("IsBlockedIP(%s) = true, want false for a public or documentation address", raw)
		}
	}
}

func TestValidateDialAddrAndSafeDialControl(t *testing.T) {
	t.Parallel()

	blocked := []string{
		"127.0.0.1:443", "[::1]:443", "[::ffff:127.0.0.1]:443",
		"100.64.0.1:80", "169.254.1.1:443", "10.1.2.3:443",
		"192.168.0.1:443", "224.0.0.1:443", "0.0.0.0:443",
		"255.255.255.255:443", "[fe80::1%en0]:443",
	}
	for _, addr := range blocked {
		if err := ValidateDialAddr("tcp", addr); !errors.Is(err, ErrSSRFBlocked) || !errors.Is(err, ErrBlockedIP) {
			t.Errorf("ValidateDialAddr(%q) = %v, want ErrSSRFBlocked and ErrBlockedIP", addr, err)
		}
		if err := SafeDialControl("tcp", addr, nil); !errors.Is(err, ErrSSRFBlocked) || !errors.Is(err, ErrBlockedIP) {
			t.Errorf("SafeDialControl(%q) = %v, want ErrSSRFBlocked and ErrBlockedIP", addr, err)
		}
	}

	for _, addr := range []string{"93.184.216.34:443", "203.0.113.10:443", "[2606:2800:220:1:248:1893:25c8:1946]:443"} {
		if err := ValidateDialAddr("tcp", addr); err != nil {
			t.Errorf("ValidateDialAddr(%q) = %v, want nil", addr, err)
		}
		if err := SafeDialControl("tcp", addr, syscall.RawConn(nil)); err != nil {
			t.Errorf("SafeDialControl(%q) = %v, want nil", addr, err)
		}
	}

	for _, addr := range []string{"not-an-address", "example.test:443", "127.0.0.1", ""} {
		if err := ValidateDialAddr("tcp", addr); !errors.Is(err, ErrSSRFBlocked) {
			t.Errorf("ValidateDialAddr(%q) = %v, want ErrSSRFBlocked", addr, err)
		}
	}
}

func TestNewSSRFPolicyRejectsUnsafeHosts(t *testing.T) {
	t.Parallel()

	invalid := [][]string{
		nil,
		{},
		{""},
		{"   "},
		{"*"},
		{"*.example.com"},
		{"https://api.example.com"},
		{"api.example.com:443"},
		{"api.example.com/v1"},
		{"127.0.0.1"},
		{"93.184.216.34"},
		{"[::1]"},
		{"::1"},
		{"2130706433"},
		{"0x7f000001"},
		{"0x7f.0.0.1"},
		{"localhost"},
		{"sub.localhost"},
		{"LOCALHOST"},
		{"api.example.com?x=1"},
		{"user@api.example.com"},
		{"-bad.example.com"},
		{"bad-.example.com"},
		{strings.Repeat("a", 254)},
	}
	for _, hosts := range invalid {
		_, err := NewSSRFPolicy(hosts)
		if !errors.Is(err, ErrInvalidAllowedHost) {
			t.Errorf("NewSSRFPolicy(%q) error = %v, want ErrInvalidAllowedHost", hosts, err)
		}
	}

	policy, err := NewSSRFPolicy([]string{"API.Example.COM.", "api.example.com", "cdn.example.com"})
	if err != nil {
		t.Fatalf("NewSSRFPolicy(valid) error = %v", err)
	}
	got := policy.AllowedHosts()
	if len(got) != 2 || got[0] != "api.example.com" || got[1] != "cdn.example.com" {
		t.Fatalf("AllowedHosts() = %q, want sorted unique lowercase hosts", got)
	}
	got[0] = "mutated.example.com"
	if policy.AllowedHosts()[0] != "api.example.com" {
		t.Fatal("AllowedHosts() did not return a defensive copy")
	}
	if !policy.AllowsHost("API.EXAMPLE.COM.") || policy.AllowsHost("evil.example.com") {
		t.Fatal("AllowsHost() did not apply case-insensitive exact membership")
	}

	hexPolicy, err := NewSSRFPolicy([]string{"0xpolygon.technology", "0x.example.com"})
	if err != nil {
		t.Fatalf("NewSSRFPolicy(0x DNS names) error = %v", err)
	}
	if !hexPolicy.AllowsHost("0xpolygon.technology") || !hexPolicy.AllowsHost("0x.example.com") {
		t.Fatal("NewSSRFPolicy rejected a DNS hostname that only starts with 0x")
	}
}

func TestParseSafeBaseURLRejectsUnsafeInputWithoutEcho(t *testing.T) {
	t.Parallel()

	hosts := []string{"api.example.com"}
	cases := []string{
		"http://api.example.com/SECRET",
		"file://api.example.com/SECRET",
		"https://user:SECRET@api.example.com/v1?token=SECRET",
		"https://evil.example.com/SECRET",
		"https://127.0.0.1/SECRET",
		"https://api.example.com:0/SECRET",
		"https://api.example.com:65536/SECRET",
		"https://api.example.com:notaport/SECRET?token=SECRET",
	}
	for _, raw := range cases {
		_, err := ParseSafeBaseURL("pack", raw, hosts)
		if err == nil {
			t.Fatalf("ParseSafeBaseURL(%q) error = nil, want rejection", raw)
		}
		if strings.Contains(err.Error(), "SECRET") || strings.Contains(err.Error(), "notaport") || strings.Contains(err.Error(), raw) {
			t.Errorf("ParseSafeBaseURL error %q echoes the input", err)
		}
	}

	if _, err := ParseSafeBaseURL("pack", "http://api.example.com", hosts); !errors.Is(err, ErrInsecureScheme) || !errors.Is(err, ErrSSRFBlocked) {
		t.Errorf("http scheme error = %v, want ErrSSRFBlocked and ErrInsecureScheme", err)
	}
	if _, err := ParseSafeBaseURL("pack", "https://evil.example.com", hosts); !errors.Is(err, ErrHostNotAllowed) || !errors.Is(err, ErrSSRFBlocked) {
		t.Errorf("disallowed host error = %v, want ErrSSRFBlocked and ErrHostNotAllowed", err)
	}
	if _, err := ParseSafeBaseURL("pack", "https://user:SECRET@api.example.com/v1", hosts); !errors.Is(err, ErrSSRFBlocked) {
		t.Errorf("credential-bearing URL error = %v, want ErrSSRFBlocked", err)
	}
	if _, err := ParseSafeBaseURL("pack", "https://api.example.com", nil); !errors.Is(err, ErrInvalidAllowedHost) {
		t.Errorf("empty allowlist error = %v, want ErrInvalidAllowedHost", err)
	}

	got, err := ParseSafeBaseURL("pack", "https://API.EXAMPLE.COM:8443/v1/", hosts)
	if err != nil {
		t.Fatalf("ParseSafeBaseURL(valid) error = %v", err)
	}
	if got.Hostname() != "api.example.com" && got.Hostname() != "API.EXAMPLE.COM" {
		t.Fatalf("parsed host = %q", got.Hostname())
	}
	if got.Port() != "8443" {
		t.Fatalf("parsed port = %q, want 8443", got.Port())
	}

	policy, err := NewSSRFPolicy(hosts)
	if err != nil {
		t.Fatalf("NewSSRFPolicy() error = %v", err)
	}
	if _, err := policy.ParseBaseURL("pack", "https://api.example.com"); err != nil {
		t.Fatalf("policy.ParseBaseURL(valid) error = %v", err)
	}
}

func TestNewSafeHTTPClientEnforcesPerRequestPolicy(t *testing.T) {
	t.Parallel()

	client, err := NewSafeHTTPClient(SafeClientOptions{AllowedHosts: []string{"api.example.com"}, Timeout: time.Second})
	if err != nil {
		t.Fatalf("NewSafeHTTPClient() error = %v", err)
	}
	if client.CheckRedirect == nil {
		t.Fatal("CheckRedirect is nil, want ErrUseLastResponse")
	}
	if err := client.CheckRedirect(&http.Request{}, nil); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("CheckRedirect() = %v, want ErrUseLastResponse", err)
	}

	rt, ok := client.Transport.(ssrfRoundTripper)
	if !ok {
		t.Fatalf("Transport type = %T, want ssrfRoundTripper", client.Transport)
	}
	base, ok := rt.base.(*http.Transport)
	if !ok {
		t.Fatalf("inner transport type = %T, want *http.Transport", rt.base)
	}
	if base.Proxy != nil {
		t.Fatal("Transport.Proxy is set, want nil so ambient proxy env cannot bypass the guard")
	}

	mustBlock := func(req *http.Request, sentinel error) {
		t.Helper()
		_, err := client.Transport.RoundTrip(req)
		if !errors.Is(err, ErrSSRFBlocked) || (sentinel != nil && !errors.Is(err, sentinel)) {
			t.Fatalf("RoundTrip(%s %s Host=%q) error = %v, want SSRF block", req.URL.Scheme, req.URL.Host, req.Host, err)
		}
		if strings.Contains(err.Error(), "SECRET") {
			t.Fatalf("RoundTrip error %q echoes a secret", err)
		}
	}

	httpReq, _ := http.NewRequest(http.MethodGet, "http://api.example.com/SECRET", nil)
	mustBlock(httpReq, ErrInsecureScheme)

	userReq, _ := http.NewRequest(http.MethodGet, "https://user:SECRET@api.example.com/v1", nil)
	mustBlock(userReq, ErrSSRFBlocked)

	deniedReq, _ := http.NewRequest(http.MethodGet, "https://evil.example.com/SECRET", nil)
	mustBlock(deniedReq, ErrHostNotAllowed)

	overrideReq, _ := http.NewRequest(http.MethodGet, "https://api.example.com/v1", nil)
	overrideReq.Host = "evil.example.com"
	mustBlock(overrideReq, ErrHostNotAllowed)

	overridePortReq, _ := http.NewRequest(http.MethodGet, "https://api.example.com/v1", nil)
	overridePortReq.Host = "evil.example.com:443"
	mustBlock(overridePortReq, ErrHostNotAllowed)

	allowedReq, _ := http.NewRequest(http.MethodGet, "https://api.example.com/v1", nil)
	allowedReq.Host = "api.example.com:443"
	stub := ssrfRoundTripper{base: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
	}), policy: rt.policy}
	resp, err := stub.RoundTrip(allowedReq)
	if err != nil {
		t.Fatalf("RoundTrip(allowed host) error = %v, want the stub response", err)
	}
	_ = resp.Body.Close()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestNewSafeHTTPClientBlocksLoopbackDialAndRejectsTLSConflict(t *testing.T) {
	t.Parallel()

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewSafeHTTPClient(SafeClientOptions{
		AllowedHosts: []string{"api.example.com"},
		TLS:          &TLSOptions{InsecureSkipVerify: true},
	})
	if err != nil {
		t.Fatalf("NewSafeHTTPClient() error = %v", err)
	}
	rt := client.Transport.(ssrfRoundTripper)
	base := rt.base.(*http.Transport)
	_, dialErr := base.DialContext(context.Background(), "tcp", server.Listener.Addr().String())
	if !errors.Is(dialErr, ErrSSRFBlocked) || !errors.Is(dialErr, ErrBlockedIP) {
		t.Fatalf("DialContext(loopback) error = %v, want ErrSSRFBlocked and ErrBlockedIP", dialErr)
	}

	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	if _, err := client.Do(req); !errors.Is(err, ErrSSRFBlocked) || !errors.Is(err, ErrHostNotAllowed) {
		t.Fatalf("Do(loopback TLS server) error = %v, want ErrSSRFBlocked and ErrHostNotAllowed", err)
	}

	_, err = NewSafeHTTPClient(SafeClientOptions{
		AllowedHosts: []string{"api.example.com"},
		TLS:          &TLSOptions{CACertPEM: []byte("unused"), InsecureSkipVerify: true},
	})
	if err == nil {
		t.Fatal("NewSafeHTTPClient(CA+SkipVerify) error = nil, want rejection")
	}

	if _, err := NewSafeHTTPClient(SafeClientOptions{}); !errors.Is(err, ErrInvalidAllowedHost) {
		t.Fatalf("NewSafeHTTPClient(empty hosts) error = %v, want ErrInvalidAllowedHost", err)
	}
}

func TestNewSafeHTTPClientRefusesRedirects(t *testing.T) {
	t.Parallel()

	client, err := NewSafeHTTPClient(SafeClientOptions{AllowedHosts: []string{"api.example.com"}})
	if err != nil {
		t.Fatalf("NewSafeHTTPClient() error = %v", err)
	}
	via := []*http.Request{{}}
	if err := client.CheckRedirect(&http.Request{}, via); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("CheckRedirect() = %v, want ErrUseLastResponse so a 3xx is the final response", err)
	}
}
