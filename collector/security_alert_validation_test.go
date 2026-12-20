// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"strings"
	"testing"
)

const (
	secretScanningKind = "security_alert.secret_scanning_alert"
	codeScanningKind   = "security_alert.code_scanning_alert"
	// secretCanary is a synthetic credential-shaped string, not a real secret.
	secretCanary = "ghp_CANARY0000000000000000000000000000"
)

// secretScanningMetadataPayload is a metadata-only payload shaped like the
// factschema securityalert/v1.SecretScanningAlert contract.
func secretScanningMetadataPayload() map[string]any {
	return map[string]any{
		"repository_id":                 "repository:r_0123abcd",
		"secret_type":                   "github_personal_access_token",
		"secret_type_display_name":      "GitHub Personal Access Token",
		"provider":                      "github_secret_scanning",
		"provider_state":                "resolved",
		"validity":                      "inactive",
		"resolution":                    "revoked",
		"push_protection_bypassed":      false,
		"publicly_leaked":               false,
		"multi_repo":                    false,
		"location_type":                 "commit",
		"commit_sha":                    "0123456789abcdef0123456789abcdef01234567",
		"file_path":                     "config/settings.yaml",
		"start_line":                    3,
		"end_line":                      3,
		"source_freshness":              "active",
		"collection_coverage_state":     "complete",
		"collection_truncated":          false,
		"collection_pages_fetched":      1,
		"collection_state_filter":       "all",
		"collection_incomplete_reasons": []string{},
		"correlation_anchors":           []string{"repository:r_0123abcd"},
		"collector_instance_id":         "collector-security-alerts-1",
	}
}

func withKey(payload map[string]any, key string, value any) map[string]any {
	payload[key] = value
	return payload
}

func TestSecretScanningAlertDetectorFieldsAdmitted(t *testing.T) {
	var nilName *string
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"full metadata payload 1.0.0", secretScanningKind, "1.0.0", secretScanningMetadataPayload(), true},
		{"full metadata payload 1.2.3", secretScanningKind, "1.2.3", secretScanningMetadataPayload(), true},
		{"secret_type only", secretScanningKind, "1.0.0", map[string]any{"secret_type": "aws_access_key_id"}, true},
		{"secret_type null", secretScanningKind, "1.0.0", map[string]any{"secret_type": nil}, true},
		{"secret_type typed nil pointer", secretScanningKind, "1.0.0", map[string]any{"secret_type": nilName}, true},
		{"secret_type named string", secretScanningKind, "1.0.0", map[string]any{"secret_type": liveNameAlias("aws_access_key_id")}, true},
		{"display name null", secretScanningKind, "1.0.0", map[string]any{"secret_type_display_name": nil}, true},
	})
}

func TestSecretScanningAlertDetectorFieldsFailClosed(t *testing.T) {
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"secret_type number", secretScanningKind, "1.0.0", map[string]any{"secret_type": 7}, false},
		{"secret_type object", secretScanningKind, "1.0.0", map[string]any{"secret_type": map[string]any{"value": "x"}}, false},
		{"secret_type list", secretScanningKind, "1.0.0", map[string]any{"secret_type": []string{"x"}}, false},
		{"display name bool", secretScanningKind, "1.0.0", map[string]any{"secret_type_display_name": true}, false},
		{"collection_incomplete_reasons nested object", secretScanningKind, "1.0.0", withKey(secretScanningMetadataPayload(), "collection_incomplete_reasons", []any{map[string]any{"reason": "x"}}), false},
		{"collection_coverage_state object", secretScanningKind, "1.0.0", withKey(secretScanningMetadataPayload(), "collection_coverage_state", map[string]any{"state": "complete"}), false},
		{"secret_type schema major 2", secretScanningKind, "2.0.0", map[string]any{"secret_type": "aws_access_key_id"}, false},
		{"secret_type prerelease", secretScanningKind, "1.0.0-rc.1", map[string]any{"secret_type": "aws_access_key_id"}, false},
		{"secret_type malformed schema", secretScanningKind, "v1", map[string]any{"secret_type": "aws_access_key_id"}, false},
		{"secret_type on code scanning kind", codeScanningKind, "1.0.0", map[string]any{"secret_type": "aws_access_key_id"}, false},
		{"secret_type on repository alert kind", "security_alert.repository_alert", "1.0.0", map[string]any{"secret_type": "x"}, false},
		{"secret_type nested", secretScanningKind, "1.0.0", map[string]any{"location": map[string]any{"secret_type": "x"}}, false},
		{"secret_type inside list", secretScanningKind, "1.0.0", map[string]any{"locations": []any{map[string]any{"secret_type": "x"}}}, false},
	})
}

// TestSecretScanningAlertRawSecretCanary proves a secret scanning fact cannot
// carry the raw secret or a snippet of it under any key a collector might
// forward from the provider, at the root or nested, for any schema version.
func TestSecretScanningAlertRawSecretCanary(t *testing.T) {
	rawKeys := []string{
		"secret", "secret_value", "raw_secret", "secret_snippet", "token",
		"match", "matched_secret", "snippet", "value", "raw", "plaintext",
		"resolution_comment",
	}
	var cases []liveAdmissionCase
	for _, key := range rawKeys {
		cases = append(cases,
			liveAdmissionCase{"root " + key, secretScanningKind, "1.0.0", withKey(secretScanningMetadataPayload(), key, secretCanary), false},
			liveAdmissionCase{"root " + key + " major 2", secretScanningKind, "2.0.0", map[string]any{key: secretCanary}, false},
			liveAdmissionCase{"nested " + key, secretScanningKind, "1.0.0", map[string]any{"location": map[string]any{key: secretCanary}}, false},
			liveAdmissionCase{"string map " + key, secretScanningKind, "1.0.0", map[string]any{"location": map[string]string{key: secretCanary}}, false},
			liveAdmissionCase{"list " + key, secretScanningKind, "1.0.0", map[string]any{"locations": []any{map[string]any{key: secretCanary}}}, false},
		)
	}
	runLiveAdmissionCases(t, cases)
}

func TestSecretScanningAlertRejectionDoesNotEchoCanary(t *testing.T) {
	for _, key := range []string{"secret", "snippet", "match", "secret_type"} {
		value := any(secretCanary)
		if key == "secret_type" {
			value = map[string]any{"v": secretCanary}
		}
		fact := Fact{Kind: secretScanningKind, SchemaVersion: "1.0.0", Payload: map[string]any{key: value}}
		err := validateFactPayload(fact)
		if err == nil {
			t.Fatalf("%s: canary payload admitted", key)
		}
		if strings.Contains(err.Error(), secretCanary) {
			t.Fatalf("%s: error leaked the canary value: %v", key, err)
		}
	}
}

// TestSecretScanningRawKeyDenyIsKindExact keeps the raw-value key deny list
// scoped to the secret scanning kind, so other kinds keep their existing
// admission behavior.
func TestSecretScanningRawKeyDenyIsKindExact(t *testing.T) {
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"code scanning match", codeScanningKind, "1.0.0", map[string]any{"match": "rule-match"}, true},
		{"code scanning value", codeScanningKind, "1.0.0", map[string]any{"value": 1}, true},
	})
}

// TestSecretScanningDeclaredKeysAvoidRawKeyPattern pins that no field of the
// metadata contract trips the raw-value deny pattern.
func TestSecretScanningDeclaredKeysAvoidRawKeyPattern(t *testing.T) {
	for key := range secretScanningMetadataPayload() {
		if secretScanningRawValueKeyPattern.MatchString(key) {
			t.Fatalf("declared key %q matches the raw-value deny pattern", key)
		}
	}
	for _, key := range []string{"provider_repository_id", "repository_name", "provider_alert_id", "provider_alert_number", "start_column", "end_column", "source_url", "created_at", "updated_at", "resolved_at"} {
		if secretScanningRawValueKeyPattern.MatchString(key) {
			t.Fatalf("declared key %q matches the raw-value deny pattern", key)
		}
	}
}
