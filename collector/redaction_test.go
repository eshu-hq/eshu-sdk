// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import "testing"

// TestIsSensitiveKeyNameAgreesWithValidatePayloadKeys proves the exported
// IsSensitiveKeyName predicate matches the name half of the rule
// validatePayloadKeys applies, not a reimplementation that can drift from it.
// Every case here is duplicated against validatePayload so a future edit to
// the unexported walk and a future edit to the exported wrapper cannot
// silently diverge without failing this test. One deliberate divergence
// remains: env_from_secret is value-bound in the walks (plain Go bool/untyped
// nil admitted, other types rejected; see redactionSafeValue) while the name
// predicate
// stays key-only per its documented no-value-context contract, so it still
// reports that key as non-sensitive.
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
// redactionSafePayloadKeys to its value classification: value-bound keys
// admit only plain Go bool or untyped nil (a string under the same key stays
// rejected), while value-unbound keys admit strings per current behavior.
// The table must enumerate the map exactly — a key added to either collection
// without updating the other fails here instead of failing open (a new bool
// entry added only to redactionSafePayloadKeys would admit a credential
// string) or silently narrowing an existing key. A final loop walks the
// bound map itself, so a key added only to redactionValueBoundKeys (present
// in neither the table nor redactionSafePayloadKeys) fails here too.
func TestRedactionSafePayloadKeysClassificationPinned(t *testing.T) {
	t.Parallel()

	// valueBound reports whether the key's carve-out is value-bound
	// (bool/null only) as opposed to admitting any value.
	classification := map[string]bool{
		"token_policy_join_keys":              false,
		"token_count":                         false,
		"env_from_secret":                     true,
		"token_ttl_seconds":                   false,
		"token_policy_count":                  false,
		"token_policy_name_fingerprints":      false,
		"bearer_token_authentication_enabled": true,
	}

	if len(classification) != len(redactionSafePayloadKeys) {
		t.Fatalf("classification table has %d entries, redactionSafePayloadKeys has %d: update the table with the map",
			len(classification), len(redactionSafePayloadKeys))
	}
	for key := range redactionSafePayloadKeys {
		wantBound, ok := classification[key]
		if !ok {
			t.Fatalf("redactionSafePayloadKeys key %q is missing from the classification table: pin its value-bound status", key)
		}
		if _, bound := redactionValueBoundKeys[key]; bound != wantBound {
			t.Fatalf("redactionValueBoundKeys membership for %q = %v, want %v: keep it in sync with the classification table", key, bound, wantBound)
		}
	}
	for key, wantBound := range classification {
		if _, ok := redactionSafePayloadKeys[key]; !ok {
			t.Fatalf("classification table key %q is not in redactionSafePayloadKeys: remove it or add the allowlist entry", key)
		}
		if wantBound {
			if _, ok := redactionValueBoundKeys[key]; !ok {
				t.Fatalf("classification table marks %q value-bound but it is missing from redactionValueBoundKeys: add it or the carve-out fails open", key)
			}
		}
	}
	for key := range redactionValueBoundKeys {
		if _, ok := redactionSafePayloadKeys[key]; !ok {
			t.Fatalf("redactionValueBoundKeys key %q is missing from redactionSafePayloadKeys: a bound-only entry has no allowlist carve-out to bind", key)
		}
		if _, ok := classification[key]; !ok {
			t.Fatalf("redactionValueBoundKeys key %q is missing from the classification table: pin its value-bound status", key)
		}
	}

	for key, wantBound := range classification {
		if wantBound {
			for _, value := range []any{true, false, nil} {
				if !redactionSafeValue(key, value) {
					t.Fatalf("redactionSafeValue(%q, %v) = false, want true (value-bound keys admit plain Go bool/untyped nil)", key, value)
				}
			}
			if redactionSafeValue(key, "shhh") {
				t.Fatalf("redactionSafeValue(%q, %q) = true, want false (value-bound keys reject strings)", key, "shhh")
			}
			if err := validatePayload(map[string]any{key: "shhh"}); err == nil {
				t.Fatalf("validatePayload({%q: %q}) error = nil, want a sensitive-key rejection", key, "shhh")
			}
			if err := ValidateShareSafeKeys(map[string]any{key: "shhh"}); err == nil {
				t.Fatalf("ValidateShareSafeKeys({%q: %q}) error = nil, want a sensitive-key rejection", key, "shhh")
			}
			continue
		}
		if !redactionSafeValue(key, "shhh") {
			t.Fatalf("redactionSafeValue(%q, %q) = false, want true (value-unbound keys admit strings per current behavior)", key, "shhh")
		}
		if err := validatePayload(map[string]any{key: "shhh"}); err != nil {
			t.Fatalf("validatePayload({%q: %q}) error = %v, want nil (value-unbound keys admit strings per current behavior)", key, "shhh", err)
		}
	}
}
