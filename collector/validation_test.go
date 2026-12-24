// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

// TestValidatePayloadKeysRejectsSensitiveLookingKeys locks the baseline
// behavior of the sensitive-key heuristic validatePayload/validatePayloadKeys
// enforces: a payload key whose name matches sensitiveQueryPattern
// (token/secret/password/credential/api_key/authorization, case-insensitive)
// is rejected as a payload-contract violation, so a collector can never emit
// an unredacted credential-shaped field.
func TestValidatePayloadKeysRejectsSensitiveLookingKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload map[string]any
	}{
		{name: "top-level secret", payload: map[string]any{"secret": "shhh"}},
		{name: "top-level password", payload: map[string]any{"password": "shhh"}},
		{name: "top-level api_key", payload: map[string]any{"api_key": "shhh"}},
		{name: "top-level authorization", payload: map[string]any{"authorization": "Bearer x"}},
		{name: "top-level credential", payload: map[string]any{"credential": "shhh"}},
		{name: "raw access_token", payload: map[string]any{"access_token": "shhh"}},
		{name: "nested under object", payload: map[string]any{"nested": map[string]any{"secret": "shhh"}}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := validatePayload(tt.payload); err == nil {
				t.Fatalf("validatePayload(%+v) error = nil, want a sensitive-key rejection", tt.payload)
			}
		})
	}
}

// TestValidatePayloadKeysAllowsRedactionSafeJoinKeyFields proves the
// allowlist carve-out this test locks in: a field name that merely CONTAINS a
// sensitive-looking substring (e.g. "token") but is a redaction-safe join-key
// fingerprint the collector emits by design — never a raw credential — passes
// validatePayload instead of being rejected as if it were an unredacted
// secret. token_policy_join_keys (secretsiam.VaultAuthRole) is the motivating
// case: it is a slice of Vault ACL policy join-key fingerprints, not a Vault
// token. Before this allowlist existed, this payload was rejected with
// `sensitive-looking key "token_policy_join_keys" must be redacted before
// emission`, a false positive on the substring "token" that blocked a
// perfectly safe fingerprint field from ever being emitted by an in-contract
// collector.
func TestValidatePayloadKeysAllowsRedactionSafeJoinKeyFields(t *testing.T) {
	t.Parallel()

	payload := map[string]any{
		"role_join_key":                   "role-fingerprint",
		"token_policy_join_keys":          []any{"sha256:policy-fingerprint"},
		"bound_service_account_join_keys": []any{"sha256:sa-fingerprint"},
	}
	if err := validatePayload(payload); err != nil {
		t.Fatalf("validatePayload(%+v) error = %v, want nil (token_policy_join_keys is an allowlisted redaction-safe join-key field)", payload, err)
	}
}

// TestValidatePayloadKeysAllowsEnvFromSecretBool proves the allowlist
// carve-out for the kubernetes_live.pod_template containers.env_from_secret
// field: a plain Go bool recording only WHETHER container env references
// secrets — never a value — passes validatePayload instead of being rejected
// as if it were an unredacted secret. Before this allowlist existed, the
// field was rejected with `sensitive-looking key
// "containers.env_from_secret" must be redacted before emission`, a false
// positive on the substring "secret" that terminally failed every
// extracted-collector claim (eshu-hq/eshu#9327, blocking #8859). The bool
// cannot carry a credential: the in-tree baseline carries it as false on all
// 1224 pod_template facts, and the satellite adapter sets it from
// env.ValueFrom.SecretKeyRef != nil without ever reading env.Value.
func TestValidatePayloadKeysAllowsEnvFromSecretBool(t *testing.T) {
	t.Parallel()

	payload := map[string]any{
		"containers": []any{
			map[string]any{
				"name":            "api",
				"env_from_secret": false,
			},
		},
	}
	if err := validatePayload(payload); err != nil {
		t.Fatalf("validatePayload(%+v) error = %v, want nil (env_from_secret is an allowlisted redaction-safe bool)", payload, err)
	}

	// Pin the same acceptance at the gates that ship: the live fact path
	// (validateFactPayload, exercised here with the kubernetes_live
	// pod_template kind that carries this field) and the sharing surface
	// (ValidateShareSafeKeys). A future divergence between the walks would
	// fail here instead of shipping a gate that rejects honest bools.
	fact := Fact{Kind: "kubernetes_live.pod_template", SchemaVersion: "1.0.0", Payload: payload}
	if err := validateFactPayload(fact); err != nil {
		t.Fatalf("validateFactPayload(kubernetes_live.pod_template with env_from_secret=false) error = %v, want nil", err)
	}
	if err := ValidateShareSafeKeys(payload); err != nil {
		t.Fatalf("ValidateShareSafeKeys(env_from_secret=false) error = %v, want nil", err)
	}

	// The carve-out is value-bound: a credential string under the same key
	// must keep failing closed through every gate, including share-safe.
	evil := map[string]any{
		"containers": []any{
			map[string]any{
				"name":            "api",
				"env_from_secret": "shhh",
			},
		},
	}
	if err := validatePayload(evil); err == nil {
		t.Fatal("validatePayload(env_from_secret=\"shhh\") error = nil, want a sensitive-key rejection")
	}
	evilFact := Fact{Kind: "kubernetes_live.pod_template", SchemaVersion: "1.0.0", Payload: evil}
	if err := validateFactPayload(evilFact); err == nil {
		t.Fatal("validateFactPayload(env_from_secret=\"shhh\") error = nil, want a sensitive-key rejection")
	}
	if err := ValidateShareSafeKeys(evil); err == nil {
		t.Fatal("ValidateShareSafeKeys(env_from_secret=\"shhh\") error = nil, want a sensitive-key rejection")
	}
}

// TestValidatePayloadKeysAllowlistDoesNotWeakenGenericDetection proves the
// allowlist is scoped to exact field names, not a broadening of the regex
// itself: a genuinely sensitive-looking field that happens to share the
// "token" substring but is NOT one of the allowlisted join-key field names
// (for example a plain "token" or "auth_token" field) still fails closed.
func TestValidatePayloadKeysAllowlistDoesNotWeakenGenericDetection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload map[string]any
	}{
		{name: "plain token field", payload: map[string]any{"token": "shhh"}},
		{name: "auth_token field", payload: map[string]any{"auth_token": "shhh"}},
		{name: "vault_token field", payload: map[string]any{"vault_token": "shhh"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := validatePayload(tt.payload); err == nil {
				t.Fatalf("validatePayload(%+v) error = nil, want a sensitive-key rejection (allowlist must not broaden past its exact field names)", tt.payload)
			}
		})
	}
}

// TestValidatePayloadKeysAllowsBearerTokenAuthenticationEnabledBool proves the
// allowlist carve-out for the bool bearer_token_authentication_enabled flag:
// a plain Go bool recording only WHETHER bearer-token authentication is
// enabled — never a credential — passes validatePayload instead of being
// rejected on the "token" substring (eshu-hq/eshu-sdk#71; production case
// eshu-collector-aws-cloud homed a CloudWatch Logs row with this bool
// attribute and every claim carrying a log group failed the envelope
// self-check). It mirrors two exact-name precedents: env_from_secret, the
// value-bound bool/null carve-out, and #8869 token_ttl_seconds, the
// exact-name (value-unbound) precedent. Like both, it is not a generic
// _enabled suffix carve-out and not a regex weakening.
func TestValidatePayloadKeysAllowsBearerTokenAuthenticationEnabledBool(t *testing.T) {
	t.Parallel()

	for _, value := range []any{true, false, nil} {
		payload := map[string]any{"bearer_token_authentication_enabled": value}
		if err := validatePayload(payload); err != nil {
			t.Fatalf("validatePayload(bearer_token_authentication_enabled=%v) error = %v, want nil", value, err)
		}
		if err := ValidateShareSafeKeys(payload); err != nil {
			t.Fatalf("ValidateShareSafeKeys(bearer_token_authentication_enabled=%v) error = %v, want nil", value, err)
		}
		fact := Fact{Kind: "aws_cloudwatch_log_group", SchemaVersion: "1.0.0", Payload: payload}
		if err := validateFactPayload(fact); err != nil {
			t.Fatalf("validateFactPayload(bearer_token_authentication_enabled=%v) error = %v, want nil", value, err)
		}
	}

	// The carve-out is value-bound: a credential-shaped string or number
	// under the same key must keep failing closed through every gate.
	for _, value := range []any{"shhh", "Bearer abc123", 1, 0} {
		payload := map[string]any{"bearer_token_authentication_enabled": value}
		if err := validatePayload(payload); err == nil {
			t.Fatalf("validatePayload(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection", value)
		}
		if err := ValidateShareSafeKeys(payload); err == nil {
			t.Fatalf("ValidateShareSafeKeys(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection", value)
		}
		fact := Fact{Kind: "aws_cloudwatch_log_group", SchemaVersion: "1.0.0", Payload: payload}
		if err := validateFactPayload(fact); err == nil {
			t.Fatalf("validateFactPayload(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection", value)
		}
	}
}

// bearerTokenTestFlag is a named bool type: it serializes exactly like a JSON
// boolean but is a distinct Go type, so the value-bound carve-out must reject
// it fail-closed.
type bearerTokenTestFlag bool

// TestValidatePayloadKeysBearerTokenAdmitsOnlyPlainBool pins the fail-closed
// reading of the bearer_token_authentication_enabled carve-out: only a plain
// Go bool or untyped nil passes the payload gates. The production satellite
// (eshu-collector-aws-cloud internal/service/cloudwatchlogs/types.go:33)
// declares this attribute as a plain Go bool (`BearerTokenAuth bool`; the
// factschema addBoolPtr helper dereferences before storing), so the narrow
// admission covers the real emitter without widening to serialized-scalar
// admission: *bool (even non-nil), a typed nil *bool, and a named bool type
// all keep failing closed through every gate, mirroring env_from_secret.
func TestValidatePayloadKeysBearerTokenAdmitsOnlyPlainBool(t *testing.T) {
	t.Parallel()

	truePtr := true
	rejected := []struct {
		name  string
		value any
	}{
		{name: "non-nil *bool", value: &truePtr},
		{name: "typed nil *bool", value: (*bool)(nil)},
		{name: "named bool type", value: bearerTokenTestFlag(true)},
	}
	for _, tt := range rejected {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			payload := map[string]any{"bearer_token_authentication_enabled": tt.value}
			if err := validatePayload(payload); err == nil {
				t.Fatalf("validatePayload(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection (value-bound keys admit only plain Go bool or untyped nil)", tt.value)
			}
			if err := ValidateShareSafeKeys(payload); err == nil {
				t.Fatalf("ValidateShareSafeKeys(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection (value-bound keys admit only plain Go bool or untyped nil)", tt.value)
			}
			fact := Fact{Kind: "aws_cloudwatch_log_group", SchemaVersion: "1.0.0", Payload: payload}
			if err := validateFactPayload(fact); err == nil {
				t.Fatalf("validateFactPayload(bearer_token_authentication_enabled=%v) error = nil, want a sensitive-key rejection (value-bound keys admit only plain Go bool or untyped nil)", tt.value)
			}
		})
	}

	for _, value := range []any{true, false, nil} {
		payload := map[string]any{"bearer_token_authentication_enabled": value}
		if err := validatePayload(payload); err != nil {
			t.Fatalf("validatePayload(bearer_token_authentication_enabled=%v) error = %v, want nil (plain Go bool/untyped nil admit)", value, err)
		}
		if err := ValidateShareSafeKeys(payload); err != nil {
			t.Fatalf("ValidateShareSafeKeys(bearer_token_authentication_enabled=%v) error = %v, want nil (plain Go bool/untyped nil admit)", value, err)
		}
		fact := Fact{Kind: "aws_cloudwatch_log_group", SchemaVersion: "1.0.0", Payload: payload}
		if err := validateFactPayload(fact); err != nil {
			t.Fatalf("validateFactPayload(bearer_token_authentication_enabled=%v) error = %v, want nil (plain Go bool/untyped nil admit)", value, err)
		}
	}
}

// TestValidatePayloadKeysBearerTokenAllowlistStaysNarrow proves the new
// entry does not widen into a generic _enabled suffix carve-out: unlisted
// protected variants — the bare bearer_token key, plain token, and an
// unrelated secret-suffixed _enabled flag — still fail closed.
func TestValidatePayloadKeysBearerTokenAllowlistStaysNarrow(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"bearer_token", "access_token", "token", "my_secret_enabled"} {
		payload := map[string]any{key: "shhh"}
		if err := validatePayload(payload); err == nil {
			t.Fatalf("validatePayload(%q) error = nil, want a sensitive-key rejection", key)
		}
		if err := ValidateShareSafeKeys(payload); err == nil {
			t.Fatalf("ValidateShareSafeKeys(%q) error = nil, want a sensitive-key rejection", key)
		}
	}
}

// TestOpaqueHasAuthorityMatchesUrlredactMirror pins the table the
// collector/urlredact copy of opaqueHasAuthority asserts. urlredact imports
// this package, so it cannot be called from here; the two copies must change
// together, and this table fails when only one of them moves.
func TestOpaqueHasAuthorityMatchesUrlredactMirror(t *testing.T) {
	t.Parallel()

	for opaque, want := range map[string]bool{
		"":         false,
		"abc":      false,
		"a/b@c":    false,
		"a@b/c":    true,
		"a@b":      true,
		"pass@h:1": true,
	} {
		if got := opaqueHasAuthority(opaque); got != want {
			t.Errorf("opaqueHasAuthority(%q) = %v, want %v", opaque, got, want)
		}
	}
}

// TestUriParseReasonMatchesUrlredactMirror pins the reason table the
// collector/urlredact.ParseErrorReason copy asserts, including the fail-closed
// generic reason for a message this table does not know. No case may carry
// the offending input back out.
func TestUriParseReasonMatchesUrlredactMirror(t *testing.T) {
	t.Parallel()

	if got := uriParseReason(url.EscapeError("%zz")); got != "invalid URL escape" {
		t.Errorf("EscapeError reason = %q", got)
	}
	if got := uriParseReason(url.InvalidHostError("bad host!")); got != "invalid character in host name" {
		t.Errorf("InvalidHostError reason = %q", got)
	}
	for _, msg := range []string{
		"missing protocol scheme",
		"empty url",
		"invalid URI for request",
		"first path segment in URL cannot contain colon",
		"net/url: invalid control character in URL",
		"net/url: invalid userinfo",
		"invalid IP-literal",
		"missing ']' in host",
	} {
		if got := uriParseReason(errors.New(msg)); got != msg {
			t.Errorf("static message %q mapped to %q", msg, got)
		}
	}
	if got := uriParseReason(errors.New(`invalid port ":SECRET" after host`)); got != "invalid port after host" {
		t.Errorf("port reason = %q", got)
	}
	if got := uriParseReason(errors.New("invalid host: SECRET netip detail")); got != "invalid host" {
		t.Errorf("host reason = %q", got)
	}
	got := uriParseReason(errors.New("some future SECRET message"))
	if got != "malformed URL" || strings.Contains(got, "SECRET") {
		t.Errorf("unknown message reason = %q, want the fail-closed generic reason", got)
	}
}
