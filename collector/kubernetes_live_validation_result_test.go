// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"testing"
)

// liveResultContract declares the five kubernetes_live kinds that carry a
// Secret reference field, so ValidateResult reaches the payload walk.
func liveResultContract() Contract {
	kinds := []string{liveKindPodTemplate, liveKindIngress, liveKindGatewayRoute, liveKindSecretMetadata, liveKindExternalSecret}
	facts := make([]FactDeclaration, 0, len(kinds))
	for _, kind := range kinds {
		facts = append(facts, FactDeclaration{
			Kind:             kind,
			SchemaVersions:   []string{"1.3.0"},
			SourceConfidence: []SourceConfidence{SourceConfidenceReported},
		})
	}
	return Contract{ProtocolVersion: ProtocolVersionV1Alpha1, Facts: facts}
}

// liveResultFor builds a one-fact result for kind and payload from the shared
// complete fixture, then repoints the fact at the kubernetes_live kind.
func liveResultFor(t *testing.T, kind string, payload map[string]any) Result {
	t.Helper()
	result := readFixture(t, "complete")
	fact := result.Facts[0]
	fact.Kind = kind
	fact.SchemaVersion = "1.3.0"
	fact.Payload = payload
	result.Facts = []Fact{fact}
	return result
}

type liveRemoteRefStruct struct{ RemoteKey, SecretKey string }

type liveTaggedRemoteRefStruct struct {
	RemoteKey string `json:"remote_key"`
	SecretKey string `json:"secret_key"`
}

// TestValidateResultAdmitsKubernetesLiveSecretReferences runs all five fields
// through the public ValidateResult entry point, on the native result and on
// the same result after a JSON round trip, so the carve-out is proved at the
// API a host calls and not only at validateFactPayload.
func TestValidateResultAdmitsKubernetesLiveSecretReferences(t *testing.T) {
	tests := []struct {
		name, kind string
		payload    map[string]any
		wantSafe   bool
	}{
		{"pod_template secret_refs", liveKindPodTemplate, map[string]any{"secret_refs": []string{"db"}}, true},
		{"ingress tls_secret_names", liveKindIngress, map[string]any{"tls_secret_names": []string{"edge-tls"}}, true},
		{"gateway_route tls_secret_names", liveKindGatewayRoute, map[string]any{"tls_secret_names": []any{"gw-tls"}}, true},
		{"secret_metadata secret_type", liveKindSecretMetadata, map[string]any{"secret_type": "Opaque"}, true},
		{"external_secret target_secret_name", liveKindExternalSecret, map[string]any{"target_secret_name": "app-secret"}, true},
		{"external_secret remote_refs secret_key", liveKindExternalSecret, map[string]any{
			"remote_refs": []any{map[string]any{"remote_key": "prod/db", "secret_key": "username"}},
		}, true},
		{"external_secret remote_refs string map in any slice", liveKindExternalSecret, map[string]any{
			"remote_refs": []any{map[string]string{"remote_key": "prod/db", "secret_key": "username"}},
		}, true},
		// Tagged struct elements marshal to the same wire object as a map.
		{"external_secret remote_refs tagged struct slice", liveKindExternalSecret, map[string]any{
			"remote_refs": []liveTaggedRemoteRefStruct{{RemoteKey: "prod/db", SecretKey: "username"}},
		}, true},
		{"external_secret remote_refs custom marshaler secret_key", liveKindExternalSecret, map[string]any{
			"remote_refs": postureJSON(`[{"remote_key":"prod/db","secret_key":"username"}]`),
		}, true},
		// An untagged struct marshals SecretKey as "SecretKey", which is not the
		// carved-out name and matches the sensitive-key pattern.
		{"external_secret remote_refs untagged struct slice", liveKindExternalSecret, map[string]any{
			"remote_refs": []liveRemoteRefStruct{{RemoteKey: "prod/db", SecretKey: "username"}},
		}, false},
		// A custom marshaler can hide any key from the native walk; the wire
		// form must still be checked.
		{"external_secret remote_refs custom marshaler password", liveKindExternalSecret, map[string]any{
			"remote_refs": postureJSON(`[{"remote_key":"prod/db","secret_key":"username","password":"raw"}]`),
		}, false},
		{"external_secret remote_refs custom marshaler nested credential", liveKindExternalSecret, map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k", "extra": postureJSON(`{"credential":"raw"}`)}},
		}, false},
		{"external_secret remote_refs string map token", liveKindExternalSecret, map[string]any{
			"remote_refs": []any{map[string]string{"secret_key": "k", "token": "t"}},
		}, false},
		{"pod_template secret_refs object", liveKindPodTemplate, map[string]any{"secret_refs": map[string]any{"a": "b"}}, false},
		{"secret_metadata secret_type with password", liveKindSecretMetadata, map[string]any{"secret_type": "Opaque", "password": "x"}, false},
	}
	validator := NewValidator(liveResultContract())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := liveResultFor(t, tt.kind, tt.payload)
			if _, err := validator.ValidateResult(result); (err == nil) != tt.wantSafe {
				t.Fatalf("native ValidateResult error = %v, want safe %t", err, tt.wantSafe)
			}
			if _, err := validator.ValidateResult(wireResult(t, result)); (err == nil) != tt.wantSafe {
				t.Fatalf("wire ValidateResult error = %v, want safe %t", err, tt.wantSafe)
			}
		})
	}
}
