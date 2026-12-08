// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"testing"
)

// The cases in this file pin native-vs-wire parity for kubernetes_live
// reference fields: a native Go payload and the same payload after a JSON
// round trip must receive the same verdict. They reuse runLiveAdmissionCases,
// which checks both forms.

// TestKubernetesLiveTypedNilContainersMatchWire covers typed-nil containers.
// json.Marshal writes each of them as null, so the wire form of every one is an
// admitted null; the native walk must not reject them as the wrong shape.
func TestKubernetesLiveTypedNilContainersMatchWire(t *testing.T) {
	var nilMap map[string]any
	var nilStringMap map[string]string
	var nilAnySlice []any
	var nilStringSlice []string
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"secret_refs typed nil map any", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": nilMap}, true},
		{"secret_refs typed nil map string", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": nilStringMap}, true},
		{"secret_refs typed nil any slice", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": nilAnySlice}, true},
		{"tls names typed nil map", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": nilMap}, true},
		{"secret_type typed nil string slice", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nilStringSlice}, true},
		{"secret_type typed nil any slice", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nilAnySlice}, true},
		{"secret_type typed nil map any", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nilMap}, true},
		{"secret_type typed nil map string", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nilStringMap}, true},
		{"target_secret_name typed nil map", liveKindExternalSecret, "1.0.0", map[string]any{"target_secret_name": nilMap}, true},
		{"secret_key typed nil map", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"key": "prod/db", "secret_key": nilMap}},
		}, true},
		// Non-nil empty containers marshal to [] or {}, which are the wrong
		// shape on the wire, so they stay rejected.
		{"secret_type empty map", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": map[string]any{}}, false},
		{"secret_type empty string slice", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": []string{}}, false},
		{"secret_refs empty map", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": map[string]any{}}, false},
	})
}

// TestKubernetesLiveTypedNilVerdictIsOrderIndependent pairs a typed-nil
// container with a sibling key that forces the canonical wire walk. Map
// iteration order is random, so before the fix the native verdict depended on
// whether the typed-nil key or the sibling was visited first.
func TestKubernetesLiveTypedNilVerdictIsOrderIndependent(t *testing.T) {
	var nilMap map[string]any
	var nilStringSlice []string
	tests := []struct {
		name, kind, schema string
		payload            map[string]any
	}{
		{"secret_refs", liveKindPodTemplate, "1.3.0", map[string]any{
			"secret_refs": nilMap, "extra": postureJSON(`"x"`),
		}},
		{"secret_type map", liveKindSecretMetadata, "1.0.0", map[string]any{
			"secret_type": nilMap, "extra": postureJSON(`"x"`),
		}},
		{"secret_type slice", liveKindSecretMetadata, "1.0.0", map[string]any{
			"secret_type": nilStringSlice, "extra": postureJSON(`"x"`),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fact := Fact{Kind: tt.kind, SchemaVersion: tt.schema, Payload: tt.payload}
			for i := 0; i < 200; i++ {
				if err := validateFactPayload(fact); err != nil {
					t.Fatalf("iteration %d: validateFactPayload error = %v, want nil", i, err)
				}
			}
		})
	}
}

// TestKubernetesLiveRemoteRefsStringMapElementsMatchWire covers
// []any{map[string]string{...}}: the element type is native only, and its wire
// form is an ordinary object, so secret_key must be admitted and every other
// sensitive-looking key rejected exactly as for the other element types.
func TestKubernetesLiveRemoteRefsStringMapElementsMatchWire(t *testing.T) {
	var nilStringMap map[string]string
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"any slice string map admitted", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]string{"remote_key": "prod/db", "secret_key": "username"}},
		}, true},
		{"any slice string map and any map mixed", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{
				map[string]string{"remote_key": "prod/db", "secret_key": "username"},
				map[string]any{"remote_key": "prod/api", "secret_key": "token-field"},
			},
		}, true},
		{"any slice typed nil string map", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{nilStringMap},
		}, true},
		{"any slice string map token rejected", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]string{"secret_key": "k", "token": "t"}},
		}, false},
		{"any slice string map password alone rejected", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]string{"password": "p"}},
		}, false},
		{"string map slice token rejected", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []map[string]string{{"secret_key": "k", "token": "t"}},
		}, false},
	})
}
