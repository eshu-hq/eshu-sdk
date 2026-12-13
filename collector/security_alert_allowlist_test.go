// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"strings"
	"testing"
)

// secretScanningResultContract declares the secret scanning kind at schema
// version 1.0.0 so tests reach payload admission through ValidateResult.
func secretScanningResultContract() Contract {
	return Contract{ProtocolVersion: ProtocolVersionV1Alpha1, Facts: []FactDeclaration{{
		Kind:             secretScanningKind,
		SchemaVersions:   []string{"1.0.0"},
		SourceConfidence: []SourceConfidence{SourceConfidenceReported},
	}}}
}

// secretScanningResultFor builds a one-fact secret scanning result from the
// shared complete fixture.
func secretScanningResultFor(t *testing.T, payload map[string]any) Result {
	t.Helper()
	result := readFixture(t, "complete")
	fact := result.Facts[0]
	fact.Kind = secretScanningKind
	fact.SchemaVersion = "1.0.0"
	fact.Payload = payload
	result.Facts = []Fact{fact}
	return result
}

// TestValidateResultSecretScanningAdmitsDeclaredMetadata is the positive
// control for the closed root-key allowlist: every declared field passes on
// the native result and after a JSON round trip.
func TestValidateResultSecretScanningAdmitsDeclaredMetadata(t *testing.T) {
	payload := secretScanningMetadataPayload()
	for key, value := range map[string]any{
		"provider_repository_id": "github.com/example-org/example-service",
		"repository_name":        "example-org/example-service",
		"provider_alert_id":      "7",
		"provider_alert_number":  int64(7),
		"start_column":           10,
		"end_column":             50,
		"source_url":             "https://github.com/example-org/example-service/security/secret-scanning/7",
		"created_at":             "2026-12-01T10:00:00Z",
		"updated_at":             nil,
		"resolved_at":            "2026-12-03T10:00:00Z",
		"correlation_anchors":    []any{"repository:r_0123abcd"},
	} {
		payload[key] = value
	}
	validator := NewValidator(secretScanningResultContract())
	result := secretScanningResultFor(t, payload)
	for _, candidate := range []Result{result, wireResult(t, result)} {
		if _, err := validator.ValidateResult(candidate); err != nil {
			t.Fatalf("ValidateResult(declared metadata) error = %v, want nil", err)
		}
	}
}

// TestValidateResultSecretScanningClosedRootAllowlist proves a version-1
// secret scanning alert admits only its declared root keys. Free-text,
// snippet-shaped, and redaction-allowlisted keys (token_count,
// token_policy_join_keys) are all undeclared, so each fails closed before the
// context-free redaction allowlist can exempt it, and no error echoes the
// value.
func TestValidateResultSecretScanningClosedRootAllowlist(t *testing.T) {
	type rejectCase struct {
		name, key string
		value     any
	}
	var cases []rejectCase
	for _, key := range []string{
		"push_protection_bypass_request_comment",
		"push_protection_bypass_request_reviewer_comment",
		"context", "excerpt", "line_content", "body",
		"token_count", "token_policy_join_keys",
	} {
		cases = append(cases, rejectCase{"undeclared " + key, key, secretCanary})
	}
	cases = append(cases,
		rejectCase{"undeclared token_policy_join_keys list", "token_policy_join_keys", []any{secretCanary}},
		rejectCase{"undeclared nested location excerpt", "location", map[string]any{"excerpt": secretCanary}},
		rejectCase{"declared key nested object", "file_path", map[string]any{"excerpt": secretCanary}},
		rejectCase{"declared key nested string map", "file_path", map[string]string{"excerpt": secretCanary}},
		rejectCase{"declared list with nested object", "correlation_anchors", []any{map[string]any{"excerpt": secretCanary}}},
		rejectCase{"declared list with nested list", "correlation_anchors", []any{[]any{secretCanary}}},
		rejectCase{"declared list with number", "correlation_anchors", []any{7}},
	)
	validator := NewValidator(secretScanningResultContract())
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := secretScanningResultFor(t, withKey(secretScanningMetadataPayload(), tc.key, tc.value))
			for label, candidate := range map[string]Result{"native": result, "wire": wireResult(t, result)} {
				_, err := validator.ValidateResult(candidate)
				if err == nil {
					t.Fatalf("%s ValidateResult(%s) error = nil, want rejection", label, tc.key)
				}
				if !strings.Contains(err.Error(), tc.key) {
					t.Fatalf("%s ValidateResult(%s) error = %q, want the key name", label, tc.key, err)
				}
				if strings.Contains(err.Error(), secretCanary) {
					t.Fatalf("%s ValidateResult(%s) error leaked the canary value: %q", label, tc.key, err)
				}
			}
		})
	}
}

// TestSecretScanningAllowlistBindsTheVersionOneLine pins the version scope of
// the closed allowlist: it binds release and prerelease versions on the 1.x
// line, and leaves a different major to the generic walk.
func TestSecretScanningAllowlistBindsTheVersionOneLine(t *testing.T) {
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"token_count 1.0.0", secretScanningKind, "1.0.0", map[string]any{"token_count": 1}, false},
		{"token_count 1.4.2", secretScanningKind, "1.4.2", map[string]any{"token_count": 1}, false},
		{"token_count prerelease", secretScanningKind, "1.1.0-rc.1", map[string]any{"token_count": 1}, false},
		{"token_count major 2", secretScanningKind, "2.0.0", map[string]any{"token_count": 1}, true},
		{"token_count code scanning", codeScanningKind, "1.0.0", map[string]any{"token_count": 1}, true},
		{"declared typed nil map is null", secretScanningKind, "1.0.0", map[string]any{"file_path": map[string]any(nil)}, true},
		{"declared typed nil list is null", secretScanningKind, "1.0.0", map[string]any{"correlation_anchors": []any(nil)}, true},
		{"declared native string list", secretScanningKind, "1.0.0", map[string]any{"correlation_anchors": []string{"a"}}, true},
		{"declared pointer value", secretScanningKind, "1.0.0", map[string]any{"start_line": new(int64)}, true},
	})
}
