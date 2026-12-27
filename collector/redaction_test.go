// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"math"
	"testing"
)

// TestIsSensitiveKeyNameAgreesWithValidatePayloadKeys proves the exported
// IsSensitiveKeyName predicate matches the name half of the rule
// validatePayloadKeys applies, not a reimplementation that can drift from it.
// Every case here is duplicated against validatePayload so a future edit to
// the unexported walk and a future edit to the exported wrapper cannot
// silently diverge without failing this test. One deliberate divergence
// remains: value-bound allowlist keys (bool-bound env_from_secret and
// bearer_token_authentication_enabled; IMDS-mode-bound http_tokens and
// imds_http_tokens; see redactionSafeValue) are checked against their value in
// the walks while the name predicate stays key-only per its documented
// no-value-context contract, so it still reports those keys as non-sensitive.
func TestIsSensitiveKeyNameAgreesWithValidatePayloadKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		key         string
		wantRejects bool
	}{
		{name: "secret", key: "secret", wantRejects: true},
		{name: "password", key: "password", wantRejects: true},
		{name: "api_key", key: "api_key", wantRejects: true},
		{name: "api-key hyphen", key: "api-key", wantRejects: true},
		{name: "authorization", key: "authorization", wantRejects: true},
		{name: "credential", key: "credential", wantRejects: true},
		{name: "access_token substring", key: "access_token", wantRejects: true},
		{name: "case insensitive TOKEN", key: "AUTH_TOKEN", wantRejects: true},
		{name: "allowlisted token_policy_join_keys", key: "token_policy_join_keys", wantRejects: false},
		{name: "allowlisted token_ttl_seconds", key: "token_ttl_seconds", wantRejects: false},
		{name: "allowlisted token_policy_count", key: "token_policy_count", wantRejects: false},
		{name: "allowlisted token_policy_name_fingerprints", key: "token_policy_name_fingerprints", wantRejects: false},
		{name: "benign key", key: "repository_name", wantRejects: false},
		{name: "benign key scope_id", key: "scope_id", wantRejects: false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := IsSensitiveKeyName(tt.key)
			if got != tt.wantRejects {
				t.Fatalf("IsSensitiveKeyName(%q) = %v, want %v", tt.key, got, tt.wantRejects)
			}

			// Cross-check against the underlying fail-closed walk: a payload
			// whose only key is tt.key must be rejected by validatePayload iff
			// IsSensitiveKeyName says so, proving the exported predicate and the
			// internal walk cannot disagree.
			err := validatePayload(map[string]any{tt.key: "value"})
			rejectedByWalk := err != nil
			if rejectedByWalk != tt.wantRejects {
				t.Fatalf("validatePayload({%q: ...}) rejected = %v, want %v (drift between validatePayloadKeys and IsSensitiveKeyName)", tt.key, rejectedByWalk, tt.wantRejects)
			}
		})
	}
}

// TestValidateShareSafeKeysWrapsValidatePayloadKeys proves ValidateShareSafeKeys
// is a thin, behavior-preserving wrapper over the same fail-closed recursive
// walk validatePayloadKeys performs, applied to an arbitrary decoded JSON
// document rather than only a collector Fact.Payload.
func TestValidateShareSafeKeysWrapsValidatePayloadKeys(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		doc     any
		wantErr bool
	}{
		{
			name:    "clean nested document",
			doc:     map[string]any{"a": map[string]any{"scope_id": "s1", "values": []any{1, 2, 3}}},
			wantErr: false,
		},
		{
			name:    "sensitive key nested under array",
			doc:     map[string]any{"items": []any{map[string]any{"api_key": "shh"}}},
			wantErr: true,
		},
		{
			name:    "sensitive key at top level",
			doc:     map[string]any{"password": "shh"},
			wantErr: true,
		},
		{
			name:    "allowlisted key passes",
			doc:     map[string]any{"token_policy_join_keys": []any{"sha256:fingerprint"}},
			wantErr: false,
		},
		{
			name:    "non-map document",
			doc:     []any{"just", "a", "list"},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateShareSafeKeys(tt.doc)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateShareSafeKeys(%+v) error = %v, wantErr %v", tt.doc, err, tt.wantErr)
			}
		})
	}
}

// TestIsSensitiveKeyNameExemptsBearerTokenAuthenticationEnabled locks the
// key-only half of the #71 contract: the name predicate reports the new
// allowlisted flag as non-sensitive, exactly as it does for the value-bound
// env_from_secret key (which is likewise, and deliberately, absent from the
// agreement table above because the walks reject non-bool values under it
// while the name-only predicate has no value context).
func TestIsSensitiveKeyNameExemptsBearerTokenAuthenticationEnabled(t *testing.T) {
	t.Parallel()

	if IsSensitiveKeyName("bearer_token_authentication_enabled") {
		t.Fatal(`IsSensitiveKeyName("bearer_token_authentication_enabled") = true, want false (allowlisted exact name)`)
	}
}

// TestRedactionSafePayloadKeysClassificationPinned pins every key in
// redactionSafePayloadKeys to its value classification: bool-bound keys admit
// only plain Go bool or untyped nil, IMDS-mode-bound keys admit only exact
// plain Go string "required"/"optional" or untyped nil, count-bound keys admit
// only non-negative whole numeric counts or untyped nil, and value-unbound
// keys admit arbitrary strings per current behavior. The table must enumerate
// redactionSafePayloadKeys, redactionValueBoundKeys,
// redactionIMDSModeBoundKeys, and redactionCountBoundKeys in lockstep with
// zero overlap between bound maps so a key added to any collection without
// updating the others fails here instead of failing open or silently narrowing
// an existing key.
func TestRedactionSafePayloadKeysClassificationPinned(t *testing.T) {
	t.Parallel()

	type redactionValueClass int
	const (
		redactionValueUnbound redactionValueClass = iota
		redactionValueBoolOnly
		redactionValueIMDSModeOnly
		redactionValueCountOnly
	)

	classification := map[string]redactionValueClass{
		"token_policy_join_keys":              redactionValueUnbound,
		"token_count":                         redactionValueUnbound,
		"env_from_secret":                     redactionValueBoolOnly,
		"token_ttl_seconds":                   redactionValueUnbound,
		"token_policy_count":                  redactionValueUnbound,
		"token_policy_name_fingerprints":      redactionValueUnbound,
		"bearer_token_authentication_enabled": redactionValueBoolOnly,
		"http_tokens":                         redactionValueIMDSModeOnly,
		"imds_http_tokens":                    redactionValueIMDSModeOnly,
		"resource_is_secret":                  redactionValueBoolOnly,
		"secret_mount_count":                  redactionValueCountOnly,
		"dns_authorization_count":             redactionValueCountOnly,
		"dockerfile_dropped_credentials":      redactionValueCountOnly,
	}

	if len(classification) != len(redactionSafePayloadKeys) {
		t.Fatalf("classification table has %d entries, redactionSafePayloadKeys has %d: update the table with the map",
			len(classification), len(redactionSafePayloadKeys))
	}
	for key := range redactionSafePayloadKeys {
		wantClass, ok := classification[key]
		if !ok {
			t.Fatalf("redactionSafePayloadKeys key %q is missing from the classification table: pin its value-bound status", key)
		}
		if _, bound := redactionValueBoundKeys[key]; bound != (wantClass == redactionValueBoolOnly) {
			t.Fatalf("redactionValueBoundKeys membership for %q = %v, want %v: keep it in sync with the classification table",
				key, bound, wantClass == redactionValueBoolOnly)
		}
		if _, bound := redactionIMDSModeBoundKeys[key]; bound != (wantClass == redactionValueIMDSModeOnly) {
			t.Fatalf("redactionIMDSModeBoundKeys membership for %q = %v, want %v: keep it in sync with the classification table",
				key, bound, wantClass == redactionValueIMDSModeOnly)
		}
		if _, bound := redactionCountBoundKeys[key]; bound != (wantClass == redactionValueCountOnly) {
			t.Fatalf("redactionCountBoundKeys membership for %q = %v, want %v: keep it in sync with the classification table",
				key, bound, wantClass == redactionValueCountOnly)
		}
	}
	for key, wantClass := range classification {
		if _, ok := redactionSafePayloadKeys[key]; !ok {
			t.Fatalf("classification table key %q is not in redactionSafePayloadKeys: remove it or add the allowlist entry", key)
		}
		switch wantClass {
		case redactionValueBoolOnly:
			if _, ok := redactionValueBoundKeys[key]; !ok {
				t.Fatalf("classification table marks %q bool-bound but it is missing from redactionValueBoundKeys: add it or the carve-out fails open", key)
			}
		case redactionValueIMDSModeOnly:
			if _, ok := redactionIMDSModeBoundKeys[key]; !ok {
				t.Fatalf("classification table marks %q IMDS-mode-bound but it is missing from redactionIMDSModeBoundKeys: add it or the carve-out fails open", key)
			}
		case redactionValueCountOnly:
			if _, ok := redactionCountBoundKeys[key]; !ok {
				t.Fatalf("classification table marks %q count-bound but it is missing from redactionCountBoundKeys: add it or the carve-out fails open", key)
			}
		}
	}
	boundSets := []struct {
		name      string
		keys      map[string]struct{}
		wantClass redactionValueClass
	}{
		{name: "redactionValueBoundKeys", keys: redactionValueBoundKeys, wantClass: redactionValueBoolOnly},
		{name: "redactionIMDSModeBoundKeys", keys: redactionIMDSModeBoundKeys, wantClass: redactionValueIMDSModeOnly},
		{name: "redactionCountBoundKeys", keys: redactionCountBoundKeys, wantClass: redactionValueCountOnly},
	}
	for i, set := range boundSets {
		for key := range set.keys {
			if _, ok := redactionSafePayloadKeys[key]; !ok {
				t.Fatalf("%s key %q is missing from redactionSafePayloadKeys: a bound-only entry has no allowlist carve-out to bind", set.name, key)
			}
			for j, other := range boundSets {
				if i == j {
					continue
				}
				if _, overlap := other.keys[key]; overlap {
					t.Fatalf("%s key %q also appears in %s: bound sets must be disjoint", set.name, key, other.name)
				}
			}
			if wantClass, ok := classification[key]; !ok || wantClass != set.wantClass {
				t.Fatalf("%s key %q has classification (%v, %v), want %v", set.name, key, wantClass, ok, set.wantClass)
			}
		}
	}

	for key, wantClass := range classification {
		switch wantClass {
		case redactionValueBoolOnly:
			for _, value := range []any{true, false, nil} {
				if !redactionSafeValue(key, value) {
					t.Fatalf("redactionSafeValue(%q, %v) = false, want true (bool-bound keys admit plain Go bool/untyped nil)", key, value)
				}
			}
			if redactionSafeValue(key, "shhh") {
				t.Fatalf("redactionSafeValue(%q, %q) = true, want false (bool-bound keys reject strings)", key, "shhh")
			}
			if err := validatePayload(map[string]any{key: "shhh"}); err == nil {
				t.Fatalf("validatePayload({%q: %q}) error = nil, want a sensitive-key rejection", key, "shhh")
			}
			if err := ValidateShareSafeKeys(map[string]any{key: "shhh"}); err == nil {
				t.Fatalf("ValidateShareSafeKeys({%q: %q}) error = nil, want a sensitive-key rejection", key, "shhh")
			}
		case redactionValueIMDSModeOnly:
			for _, value := range []any{"required", "optional", nil} {
				if !redactionSafeValue(key, value) {
					t.Fatalf("redactionSafeValue(%q, %v) = false, want true (IMDS-mode-bound keys admit \"required\"/\"optional\"/untyped nil)", key, value)
				}
			}
			for _, bad := range []any{"shhh", "", "REQUIRED", true, 1} {
				if redactionSafeValue(key, bad) {
					t.Fatalf("redactionSafeValue(%q, %#v) = true, want false (IMDS-mode-bound keys reject non-enum values)", key, bad)
				}
				if err := validatePayload(map[string]any{key: bad}); err == nil {
					t.Fatalf("validatePayload({%q: %#v}) error = nil, want a sensitive-key rejection", key, bad)
				}
				if err := ValidateShareSafeKeys(map[string]any{key: bad}); err == nil {
					t.Fatalf("ValidateShareSafeKeys({%q: %#v}) error = nil, want a sensitive-key rejection", key, bad)
				}
			}
		case redactionValueCountOnly:
			for _, value := range []any{0, 2, float64(2), json.Number("2"), nil} {
				if !redactionSafeValue(key, value) {
					t.Fatalf("redactionSafeValue(%q, %v) = false, want true (count-bound keys admit non-negative whole counts/untyped nil)", key, value)
				}
			}
			for _, bad := range []any{"shhh", -1, 1.5, math.NaN(), math.Inf(1), true, map[string]any{}, []any{}} {
				if redactionSafeValue(key, bad) {
					t.Fatalf("redactionSafeValue(%q, %#v) = true, want false (count-bound keys reject non-count values)", key, bad)
				}
				if err := ValidateShareSafeKeys(map[string]any{key: bad}); err == nil {
					t.Fatalf("ValidateShareSafeKeys({%q: %#v}) error = nil, want a sensitive-key rejection", key, bad)
				}
			}
		case redactionValueUnbound:
			if !redactionSafeValue(key, "shhh") {
				t.Fatalf("redactionSafeValue(%q, %q) = false, want true (value-unbound keys admit strings per current behavior)", key, "shhh")
			}
			if err := validatePayload(map[string]any{key: "shhh"}); err != nil {
				t.Fatalf("validatePayload({%q: %q}) error = %v, want nil (value-unbound keys admit strings per current behavior)", key, "shhh", err)
			}
		}
	}
}

// imdsModeTestString is a named string type: it serializes like a JSON string
// but is a distinct Go type, so the value-bound carve-out must reject it
// fail-closed on native payloads.
type imdsModeTestString string

// TestIsSensitiveKeyNameExemptsIMDSHTTPTokens locks the key-only half of the
// AWS IMDSv2 http_tokens/imds_http_tokens carve-out: exact allowlisted keys
// report non-sensitive while nearby unlisted token-containing keys stay
// sensitive.
func TestIsSensitiveKeyNameExemptsIMDSHTTPTokens(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"http_tokens", "imds_http_tokens"} {
		if IsSensitiveKeyName(key) {
			t.Fatalf("IsSensitiveKeyName(%q) = true, want false (allowlisted exact name)", key)
		}
	}
	for _, key := range []string{"http_token", "imds_token", "session_tokens", "metadata_http_tokens"} {
		if !IsSensitiveKeyName(key) {
			t.Fatalf("IsSensitiveKeyName(%q) = false, want true (unlisted token-bearing key must stay sensitive)", key)
		}
	}
}

// TestIMDSHTTPTokensValueBoundCarveOut proves the exact value-bound enum
// carve-out for AWS IMDSv2 http_tokens (Terraform state aws_launch_template)
// and imds_http_tokens (AWS aws_ec2_launch_template): ValidateResult,
// ValidateShareSafeKeys, and validatePayload admit only plain Go string
// "required"/"optional" or untyped nil at top level and nested inside
// metadata_options/attributes, and reject any other string, non-string type,
// pointer, typed nil, named string, or unlisted key.
func TestIMDSHTTPTokensValueBoundCarveOut(t *testing.T) {
	t.Parallel()

	validator := NewValidator(testContract())
	resultWithPayload := func(payload map[string]any) Result {
		res := readFixture(t, "complete")
		res.Facts[0].Payload = payload
		return res
	}

	admittedValues := []struct {
		name  string
		value any
	}{
		{name: "required", value: "required"},
		{name: "optional", value: "optional"},
		{name: "untyped nil", value: nil},
	}

	for _, key := range []string{"http_tokens", "imds_http_tokens"} {
		for _, tc := range admittedValues {
			payloads := []struct {
				shape   string
				payload map[string]any
			}{
				{shape: "top-level", payload: map[string]any{key: tc.value}},
				{shape: "nested-metadata-options-map", payload: map[string]any{"metadata_options": map[string]any{key: tc.value}}},
				{shape: "nested-metadata-options-slice", payload: map[string]any{"metadata_options": []any{map[string]any{key: tc.value}}}},
				{shape: "nested-attributes", payload: map[string]any{"attributes": map[string]any{key: tc.value}}},
			}
			for _, p := range payloads {
				if err := ValidateShareSafeKeys(p.payload); err != nil {
					t.Fatalf("ValidateShareSafeKeys(%s %s=%v) error = %v, want nil", p.shape, key, tc.value, err)
				}
				if err := validatePayload(p.payload); err != nil {
					t.Fatalf("validatePayload(%s %s=%v) error = %v, want nil", p.shape, key, tc.value, err)
				}
				res := resultWithPayload(p.payload)
				for _, candidate := range []Result{res, wireResult(t, res)} {
					if _, err := validator.ValidateResult(candidate); err != nil {
						t.Fatalf("ValidateResult(%s %s=%v) error = %v, want nil", p.shape, key, tc.value, err)
					}
				}
			}
		}
	}

	// map[string]string nested shape must admit canonical enum values and reject others.
	for _, key := range []string{"http_tokens", "imds_http_tokens"} {
		for _, okVal := range []string{"required", "optional"} {
			res := resultWithPayload(map[string]any{"metadata_options": map[string]string{key: okVal}})
			if _, err := validator.ValidateResult(res); err != nil {
				t.Fatalf("ValidateResult(map[string]string %s=%q) error = %v, want nil", key, okVal, err)
			}
		}
		badRes := resultWithPayload(map[string]any{"metadata_options": map[string]string{key: "ghp_secret"}})
		if _, err := validator.ValidateResult(badRes); err == nil {
			t.Fatalf("ValidateResult(map[string]string %s=%q) error = nil, want sensitive-key rejection", key, "ghp_secret")
		}
	}

	// Non-canonical strings and non-string values must fail closed across all gates (native and wire).
	rejectedWireAndNative := []struct {
		name  string
		value any
	}{
		{name: "secret string", value: "secret-value"},
		{name: "github token", value: "ghp_secret"},
		{name: "bearer token", value: "bearer abc123"},
		{name: "empty string", value: ""},
		{name: "uppercase REQUIRED", value: "REQUIRED"},
		{name: "mixed-case Optional", value: "Optional"},
		{name: "padded required", value: " required "},
		{name: "bool true", value: true},
		{name: "bool false", value: false},
		{name: "int 1", value: 1},
		{name: "float64 1", value: float64(1)},
		{name: "json number", value: json.Number("1")},
		{name: "slice any", value: []any{"required"}},
		{name: "slice string", value: []string{"required"}},
		{name: "map", value: map[string]any{"mode": "required"}},
	}

	for _, key := range []string{"http_tokens", "imds_http_tokens"} {
		for _, tc := range rejectedWireAndNative {
			payloads := []struct {
				shape   string
				payload map[string]any
			}{
				{shape: "top-level", payload: map[string]any{key: tc.value}},
				{shape: "nested-metadata-options", payload: map[string]any{"metadata_options": map[string]any{key: tc.value}}},
				{shape: "nested-attributes", payload: map[string]any{"attributes": map[string]any{key: tc.value}}},
			}
			for _, p := range payloads {
				if err := ValidateShareSafeKeys(p.payload); err == nil {
					t.Fatalf("ValidateShareSafeKeys(%s %s %s=%#v) error = nil, want sensitive-key rejection", p.shape, key, tc.name, tc.value)
				}
				if err := validatePayload(p.payload); err == nil {
					t.Fatalf("validatePayload(%s %s %s=%#v) error = nil, want sensitive-key rejection", p.shape, key, tc.name, tc.value)
				}
				res := resultWithPayload(p.payload)
				for _, candidate := range []Result{res, wireResult(t, res)} {
					if _, err := validator.ValidateResult(candidate); err == nil {
						t.Fatalf("ValidateResult(%s %s %s=%#v) error = nil, want sensitive-key rejection", p.shape, key, tc.name, tc.value)
					}
				}
			}
		}
	}

	// Non-plain Go string types (pointers, typed nil, named string) fail closed
	// on native payloads, matching the plain-Go-type contract of bool-bound keys.
	requiredStr := "required"
	rejectedNativeOnly := []struct {
		name  string
		value any
	}{
		{name: "non-nil *string", value: &requiredStr},
		{name: "typed nil *string", value: (*string)(nil)},
		{name: "named string type", value: imdsModeTestString("required")},
	}
	for _, key := range []string{"http_tokens", "imds_http_tokens"} {
		for _, tc := range rejectedNativeOnly {
			payload := map[string]any{key: tc.value}
			if err := ValidateShareSafeKeys(payload); err == nil {
				t.Fatalf("ValidateShareSafeKeys(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
			if err := validatePayload(payload); err == nil {
				t.Fatalf("validatePayload(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
			if _, err := validator.ValidateResult(resultWithPayload(payload)); err == nil {
				t.Fatalf("ValidateResult(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
		}
	}

	// Unlisted token-bearing keys remain rejected even with "required" as value.
	for _, key := range []string{"http_token", "imds_token", "session_tokens", "metadata_http_tokens"} {
		payload := map[string]any{key: "required"}
		if err := ValidateShareSafeKeys(payload); err == nil {
			t.Fatalf("ValidateShareSafeKeys(%q=\"required\") error = nil, want sensitive-key rejection", key)
		}
		if _, err := validator.ValidateResult(resultWithPayload(payload)); err == nil {
			t.Fatalf("ValidateResult(%q=\"required\") error = nil, want sensitive-key rejection", key)
		}
	}
}
