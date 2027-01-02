// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"errors"
	"fmt"
	"maps"
	"net/textproto"
	"regexp"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/transport"
)

// ErrInvalid wraps every structural, reference, or bound violation Validate
// reports.
var ErrInvalid = errors.New("invalid collector pack")

var (
	semverRE     = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	nameRE       = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)
	envNameRE    = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,63}$`)
	headerNameRE = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+.^_|~-]{1,64}$`)
	pathPrefixRE = regexp.MustCompile(`^(/[A-Za-z0-9._~-]+)*$`)
	pathRE       = regexp.MustCompile(`^/[A-Za-z0-9._~:@/{}-]*$`)
	// reservedHeaders may never be set from default_headers: they carry
	// credentials, cookies, or request framing the engine owns.
	reservedHeaders = []string{
		"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "Host",
		"Content-Length", "Content-Type", "Transfer-Encoding", "Connection",
	}
)

// Validate checks the pack against the collector-pack/v1 contract: metadata,
// required limits inside their hard caps, the SSRF host allowlist, non-secret
// headers, environment-variable-only auth, endpoint references, templates,
// pagination, fan-out depth, mappings against factschema, and the closed
// transform and predicate sets. It validates the normalized form, so callers
// need not call Normalized first. Error text never echoes auth or header
// values.
func (p Pack) Validate() error {
	v := &validator{p: p.Normalized()}
	if err := v.run(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return nil
}

type validator struct {
	p         Pack
	endpoints map[string]Endpoint
	caches    map[string]bool
}

func (v *validator) run() error {
	if v.p.APIVersion != APIVersion {
		return fmt.Errorf("api_version must be %q, got %q", APIVersion, v.p.APIVersion)
	}
	for _, step := range []func() error{
		v.metadata, v.limits, v.connection, v.auth, v.endpointsAll, v.mappingsAll,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (v *validator) metadata() error {
	m := v.p.Metadata
	if !nameRE.MatchString(m.Name) {
		return fmt.Errorf("metadata.name %q must match %s", m.Name, nameRE)
	}
	if !semverRE.MatchString(m.Version) {
		return fmt.Errorf("metadata.version %q must be MAJOR.MINOR.PATCH", m.Version)
	}
	if !nameRE.MatchString(m.SourceSystem) {
		return fmt.Errorf("metadata.source_system %q must match %s", m.SourceSystem, nameRE)
	}
	if !nameRE.MatchString(m.CollectorKind) {
		return fmt.Errorf("metadata.collector_kind %q must match %s", m.CollectorKind, nameRE)
	}
	if len(m.Description) > HardMaxTextLength || len(m.Owner) > HardMaxTextLength {
		return fmt.Errorf("metadata text exceeds %d bytes", HardMaxTextLength)
	}
	return nil
}

func checkRange[T int | int64](name string, got, lo, hi T) error {
	if got < lo || got > hi {
		return fmt.Errorf("limits.%s %d must be in [%d, %d]", name, got, lo, hi)
	}
	return nil
}

func (v *validator) limits() error {
	l := v.p.Limits
	return errors.Join(
		checkRange("max_pages", l.MaxPages, 1, HardMaxPages),
		checkRange("max_facts", l.MaxFacts, 1, HardMaxFacts),
		checkRange("max_response_bytes", l.MaxResponseBytes, HardMinResponseBytes, HardMaxResponseBytes),
		checkRange("max_retry_after_seconds", l.MaxRetryAfterSeconds, 1, HardMaxRetryAfterSeconds),
		checkRange("max_fanout_concurrency", l.MaxFanoutConcurrency, 1, HardMaxFanoutConcurrency),
		checkRange("max_endpoints", l.MaxEndpoints, 1, HardMaxEndpoints),
	)
}

func (v *validator) connection() error {
	c := v.p.Connection
	if len(c.AllowedHosts) == 0 {
		return errors.New("connection.allowed_hosts must not be empty")
	}
	if _, err := transport.NewSSRFPolicy(c.AllowedHosts); err != nil {
		return fmt.Errorf("connection.allowed_hosts: %w", err)
	}
	if !pathPrefixRE.MatchString(c.PathPrefix) || strings.Contains(c.PathPrefix, "..") {
		return fmt.Errorf("connection.path_prefix %q must be an absolute path without traversal", c.PathPrefix)
	}
	if len(c.DefaultHeaders) > HardMaxHeaders {
		return fmt.Errorf("connection.default_headers exceeds %d entries", HardMaxHeaders)
	}
	seen := make(map[string]struct{}, len(c.DefaultHeaders))
	for _, name := range slices.Sorted(maps.Keys(c.DefaultHeaders)) {
		value := c.DefaultHeaders[name]
		if err := checkHeaderName("connection.default_headers", name); err != nil {
			return err
		}
		canonical := textproto.CanonicalMIMEHeaderKey(name)
		if _, dup := seen[canonical]; dup {
			return fmt.Errorf("connection.default_headers %q duplicates another header name", name)
		}
		seen[canonical] = struct{}{}
		if collector.IsSensitiveKeyName(name) || isReservedHeader(name) || v.isAuthHeader(name) {
			return fmt.Errorf("connection.default_headers %q is a credential or reserved header", name)
		}
		if len(value) > HardMaxTextLength || strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("connection.default_headers %q value is too long or multi-line", name)
		}
	}
	return nil
}

func checkHeaderName(where, name string) error {
	if !headerNameRE.MatchString(name) {
		return fmt.Errorf("%s header name %q is not a valid HTTP token", where, name)
	}
	return nil
}

func isReservedHeader(name string) bool {
	canonical := textproto.CanonicalMIMEHeaderKey(name)
	return slices.Contains(reservedHeaders, canonical)
}

func (v *validator) isAuthHeader(name string) bool {
	a := v.p.Auth
	return v.collidesWithCredentialHeader(name) || a.TenantHeader != nil && strings.EqualFold(a.TenantHeader.HeaderName, name)
}

// collidesWithCredentialHeader reports whether name case-insensitively matches
// auth.header_name or an auth.headers key, the headers that carry secrets.
func (v *validator) collidesWithCredentialHeader(name string) bool {
	a := v.p.Auth
	if a.HeaderName != "" && strings.EqualFold(a.HeaderName, name) {
		return true
	}
	for h := range a.Headers {
		if strings.EqualFold(h, name) {
			return true
		}
	}
	return false
}

// checkEnvName never echoes the value: a literal secret pasted into an env
// field must not reach logs through the validation error.
func checkEnvName(field, value string) error {
	if !envNameRE.MatchString(value) {
		return fmt.Errorf("%s must name an environment variable matching %s", field, envNameRE)
	}
	return nil
}

func (v *validator) auth() error {
	a := v.p.Auth
	if !a.Type.Valid() {
		return fmt.Errorf("auth.type %q is not one of none, bearer, basic, header, headers", a.Type)
	}
	used := []struct {
		field string
		set   bool
	}{
		{"secret_env", a.SecretEnv != ""},
		{"username_env", a.UsernameEnv != ""},
		{"password_env", a.PasswordEnv != ""},
		{"header_name", a.HeaderName != ""},
		{"prefix", a.Prefix != ""},
		{"headers", len(a.Headers) > 0},
	}
	var allowed []string
	switch a.Type {
	case AuthNone:
	case AuthBearer:
		allowed = []string{"secret_env"}
	case AuthBasic:
		allowed = []string{"username_env", "password_env"}
	case AuthHeader:
		allowed = []string{"secret_env", "header_name", "prefix"}
	case AuthHeaders:
		allowed = []string{"headers"}
	}
	for _, u := range used {
		if u.set && !slices.Contains(allowed, u.field) {
			return fmt.Errorf("auth.%s is not allowed for auth.type %s", u.field, a.Type)
		}
		if !u.set && slices.Contains(allowed, u.field) && u.field != "prefix" {
			return fmt.Errorf("auth.%s is required for auth.type %s", u.field, a.Type)
		}
	}
	for _, env := range []struct{ field, value string }{
		{"secret_env", a.SecretEnv}, {"username_env", a.UsernameEnv}, {"password_env", a.PasswordEnv},
	} {
		if env.value != "" {
			if err := checkEnvName("auth."+env.field, env.value); err != nil {
				return err
			}
		}
	}
	if err := v.authHeaders(); err != nil {
		return err
	}
	return v.tenantHeader()
}

func (v *validator) authHeaders() error {
	a := v.p.Auth
	if a.HeaderName != "" {
		if err := checkHeaderName("auth.header_name", a.HeaderName); err != nil {
			return err
		}
	}
	if len(a.Prefix) > 64 || strings.ContainsAny(a.Prefix, "\r\n") {
		return errors.New("auth.prefix must be at most 64 bytes on one line")
	}
	if len(a.Headers) > HardMaxHeaders {
		return fmt.Errorf("auth.headers exceeds %d entries", HardMaxHeaders)
	}
	seen := make(map[string]struct{}, len(a.Headers))
	for _, name := range slices.Sorted(maps.Keys(a.Headers)) {
		env := a.Headers[name]
		if err := checkHeaderName("auth.headers", name); err != nil {
			return err
		}
		canonical := textproto.CanonicalMIMEHeaderKey(name)
		if _, dup := seen[canonical]; dup {
			return fmt.Errorf("auth.headers %q duplicates another header name", name)
		}
		seen[canonical] = struct{}{}
		if err := checkEnvName("auth.headers["+name+"]", env); err != nil {
			return err
		}
	}
	return nil
}

func (v *validator) tenantHeader() error {
	th := v.p.Auth.TenantHeader
	if th == nil {
		return nil
	}
	if err := checkHeaderName("auth.tenant_header", th.HeaderName); err != nil {
		return err
	}
	if isReservedHeader(th.HeaderName) || collector.IsSensitiveKeyName(th.HeaderName) {
		return fmt.Errorf("auth.tenant_header %q is a credential or reserved header", th.HeaderName)
	}
	if v.collidesWithCredentialHeader(th.HeaderName) {
		return fmt.Errorf("auth.tenant_header %q collides with an auth header", th.HeaderName)
	}
	if (th.ConfigKey == "") == (th.Env == "") {
		return errors.New("auth.tenant_header needs exactly one of config_key or env")
	}
	if th.ConfigKey != "" && !identPattern.MatchString(th.ConfigKey) {
		return fmt.Errorf("auth.tenant_header.config_key %q must match %s", th.ConfigKey, identPattern)
	}
	if th.Env != "" {
		return checkEnvName("auth.tenant_header.env", th.Env)
	}
	return nil
}
