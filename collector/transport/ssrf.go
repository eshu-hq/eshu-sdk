// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package transport

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Sentinel errors for the SSRF guard. Scheme, host, and destination-IP
// rejections wrap both ErrSSRFBlocked and the specific sentinel. Credential
// rejections wrap ErrSSRFBlocked. Errors never quote raw URLs, credentials,
// or query strings.
var (
	ErrSSRFBlocked        = errors.New("request blocked by SSRF policy")
	ErrInsecureScheme     = errors.New("base_url scheme must be https")
	ErrHostNotAllowed     = errors.New("host is not in allowed_hosts")
	ErrBlockedIP          = errors.New("destination IP address is blocked")
	ErrInvalidAllowedHost = errors.New("invalid allowed host")
)

var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/128"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("::ffff:0:0:0/96"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:2::/48"),
	netip.MustParsePrefix("2001:10::/28"),
	netip.MustParsePrefix("2001:20::/28"),
	netip.MustParsePrefix("2001:30::/28"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("5f00::/16"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fe80::/10"),
	netip.MustParsePrefix("fec0::/10"),
	netip.MustParsePrefix("ff00::/8"),
}

// SSRFPolicy holds a validated, immutable lowercase DNS hostname allowlist.
type SSRFPolicy struct {
	hosts []string
	set   map[string]struct{}
}

// SafeClientOptions configures NewSafeHTTPClient.
type SafeClientOptions struct {
	AllowedHosts []string
	Timeout      time.Duration
	TLS          *TLSOptions
}

type ssrfRoundTripper struct {
	base   http.RoundTripper
	policy SSRFPolicy
}

// NewSSRFPolicy validates and normalizes allowedHosts into an exact DNS
// allowlist. Raw IP literals, wildcards, localhost, and non-hostname syntax
// are rejected with ErrInvalidAllowedHost.
func NewSSRFPolicy(allowedHosts []string) (SSRFPolicy, error) {
	if len(allowedHosts) == 0 {
		return SSRFPolicy{}, fmt.Errorf("%w: allowed_hosts is empty", ErrInvalidAllowedHost)
	}
	seen := make(map[string]struct{}, len(allowedHosts))
	hosts := make([]string, 0, len(allowedHosts))
	for _, raw := range allowedHosts {
		host, err := normalizeAllowedHost(raw)
		if err != nil {
			return SSRFPolicy{}, err
		}
		if _, ok := seen[host]; ok {
			continue
		}
		seen[host] = struct{}{}
		hosts = append(hosts, host)
	}
	sort.Strings(hosts)
	return SSRFPolicy{hosts: hosts, set: seen}, nil
}

// AllowedHosts returns a defensive copy of the sorted, normalized allowlist.
func (p SSRFPolicy) AllowedHosts() []string {
	out := make([]string, len(p.hosts))
	copy(out, p.hosts)
	return out
}

// AllowsHost reports whether host is an exact member of the allowlist after
// case folding and stripping one trailing dot.
func (p SSRFPolicy) AllowsHost(host string) bool {
	normalized := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if normalized == "" || p.set == nil {
		return false
	}
	_, ok := p.set[normalized]
	return ok
}

// ParseBaseURL parses raw as an HTTPS base URL whose hostname is permitted by
// p, with no userinfo and an optional port in 1..65535. Errors never quote raw.
func (p SSRFPolicy) ParseBaseURL(provider, raw string) (*url.URL, error) {
	provider = strings.TrimSpace(provider)
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil {
		return nil, fmt.Errorf("parse %s base_url: %w", provider, ErrInvalidBaseURL)
	}
	if base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("%s base_url must include scheme and host", provider)
	}
	if !strings.EqualFold(base.Scheme, "https") {
		return nil, fmt.Errorf("%s %w: %w", provider, ErrSSRFBlocked, ErrInsecureScheme)
	}
	if base.User != nil {
		return nil, fmt.Errorf("%s %w: base_url must not include credentials", provider, ErrSSRFBlocked)
	}
	if !validOptionalPort(base) {
		return nil, fmt.Errorf("%s base_url has an invalid port", provider)
	}
	host := base.Hostname()
	if host == "" || isIPLiteral(host) || !p.AllowsHost(host) {
		return nil, fmt.Errorf("%s %w: %w", provider, ErrSSRFBlocked, ErrHostNotAllowed)
	}
	return base, nil
}

// ParseSafeBaseURL validates allowedHosts and then parses raw against that policy.
func ParseSafeBaseURL(provider, raw string, allowedHosts []string) (*url.URL, error) {
	policy, err := NewSSRFPolicy(allowedHosts)
	if err != nil {
		return nil, err
	}
	return policy.ParseBaseURL(provider, raw)
}

// IsBlockedIP reports whether addr is invalid, zoned, or in a non-public range.
// IPv4-mapped IPv6 addresses are unmapped first so they are judged as IPv4.
func IsBlockedIP(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Zone() != "" {
		return true
	}
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return true
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

// ValidateDialAddr parses address as host:port and rejects non-IP or blocked
// destinations with ErrSSRFBlocked and ErrBlockedIP.
func ValidateDialAddr(_, address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrBlockedIP)
	}
	addr, err := netip.ParseAddr(host)
	if err != nil || IsBlockedIP(addr) {
		return fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrBlockedIP)
	}
	return nil
}

// SafeDialControl is a net.Dialer.Control hook that enforces ValidateDialAddr
// on the resolved socket address before connect.
func SafeDialControl(network, address string, _ syscall.RawConn) error {
	return ValidateDialAddr(network, address)
}

// NewSafeHTTPClient returns an HTTPS client that refuses redirects, ignores
// ambient proxies, re-checks the allowlist on every request, and blocks
// private or reserved destinations after DNS resolution. Pair it with
// StatusPolicy.TerminalRedirects so a refused 3xx is a terminal failure.
func NewSafeHTTPClient(opts SafeClientOptions) (*http.Client, error) {
	policy, err := NewSSRFPolicy(opts.AllowedHosts)
	if err != nil {
		return nil, err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second, Control: SafeDialControl}
	base := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	if opts.TLS != nil {
		tlsConfig, _, tlsErr := buildTLSConfig(*opts.TLS)
		if tlsErr != nil {
			return nil, tlsErr
		}
		base.TLSClientConfig = tlsConfig
	}
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: ssrfRoundTripper{base: base, policy: policy},
	}, nil
}

func (t ssrfRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if req == nil || req.URL == nil {
		return nil, fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrHostNotAllowed)
	}
	if !strings.EqualFold(req.URL.Scheme, "https") {
		return nil, fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrInsecureScheme)
	}
	if req.URL.User != nil {
		return nil, fmt.Errorf("%w: request must not include credentials", ErrSSRFBlocked)
	}
	if !t.policy.AllowsHost(req.URL.Hostname()) {
		return nil, fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrHostNotAllowed)
	}
	if strings.TrimSpace(req.Host) != "" {
		host := req.Host
		if split, _, err := net.SplitHostPort(req.Host); err == nil {
			host = split
		}
		if !t.policy.AllowsHost(host) {
			return nil, fmt.Errorf("%w: %w", ErrSSRFBlocked, ErrHostNotAllowed)
		}
	}
	return t.base.RoundTrip(req)
}

func (t ssrfRoundTripper) CloseIdleConnections() {
	if closer, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

func normalizeAllowedHost(raw string) (string, error) {
	host := strings.TrimSpace(raw)
	if host == "" {
		return "", fmt.Errorf("%w: allowed host is empty", ErrInvalidAllowedHost)
	}
	if strings.ContainsAny(host, "*/?#@[]:") || strings.Contains(host, "://") {
		return "", fmt.Errorf("%w: allowed host must be a DNS hostname", ErrInvalidAllowedHost)
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" || isIPLiteral(host) || host == "localhost" || strings.HasSuffix(host, ".localhost") || !validDNSHostname(host) {
		return "", fmt.Errorf("%w: allowed host must be a DNS hostname", ErrInvalidAllowedHost)
	}
	return host, nil
}

func validDNSHostname(host string) bool {
	if len(host) == 0 || len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !validDNSLabel(label) {
			return false
		}
	}
	return true
}

func validDNSLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		switch {
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-' && i != 0 && i != len(label)-1:
		default:
			return false
		}
	}
	return true
}

func isIPLiteral(host string) bool {
	candidate := strings.TrimSpace(host)
	if strings.HasPrefix(candidate, "[") && strings.HasSuffix(candidate, "]") && len(candidate) >= 2 {
		candidate = candidate[1 : len(candidate)-1]
	}
	if addr, err := netip.ParseAddr(candidate); err == nil && addr.IsValid() {
		return true
	}
	if net.ParseIP(candidate) != nil {
		return true
	}
	if isHexIntegerLiteral(candidate) || isDecimalDigits(candidate) {
		return true
	}
	if strings.Contains(candidate, ".") {
		for _, label := range strings.Split(candidate, ".") {
			if label == "" || !isIPv4Label(label) {
				return false
			}
		}
		return true
	}
	return false
}

func isHexIntegerLiteral(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if !strings.HasPrefix(lower, "0x") || len(lower) <= 2 {
		return false
	}
	_, err := strconv.ParseUint(lower[2:], 16, 64)
	return err == nil || errors.Is(err, strconv.ErrRange)
}

func isDecimalDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func isIPv4Label(label string) bool {
	lower := strings.ToLower(label)
	if strings.HasPrefix(lower, "0x") {
		_, err := strconv.ParseUint(lower[2:], 16, 32)
		return err == nil && len(lower) > 2
	}
	return isDecimalDigits(label)
}

func validOptionalPort(base *url.URL) bool {
	port := base.Port()
	if port == "" {
		return true
	}
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535
}
