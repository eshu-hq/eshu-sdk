// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"bytes"
	"encoding/json"
	"testing"
)

const (
	liveKindPodTemplate    = "kubernetes_live.pod_template"
	liveKindIngress        = "kubernetes_live.ingress"
	liveKindGatewayRoute   = "kubernetes_live.gateway_route"
	liveKindSecretMetadata = "kubernetes_live.secret_metadata"
	liveKindExternalSecret = "kubernetes_live.external_secret"
)

type liveNameAlias string

// liveAdmissionCase is one validateFactPayload expectation. Every case runs
// against the native Go payload and against the same payload after a JSON
// round trip (json.Number, []any, map[string]any), because collectors emit the
// first and hosts validate the second.
type liveAdmissionCase struct {
	name, kind, schema string
	payload            map[string]any
	wantSafe           bool
}

func runLiveAdmissionCases(t *testing.T, tests []liveAdmissionCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fact := Fact{Kind: tt.kind, SchemaVersion: tt.schema, Payload: tt.payload}
			if err := validateFactPayload(fact); (err == nil) != tt.wantSafe {
				t.Fatalf("native admission error = %v, want safe %t", err, tt.wantSafe)
			}
			raw, err := json.Marshal(tt.payload)
			if err != nil {
				if tt.wantSafe {
					t.Fatalf("safe value did not serialize: %v", err)
				}
				return
			}
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			var wire map[string]any
			if err := decoder.Decode(&wire); err != nil {
				t.Fatal(err)
			}
			fact.Payload = wire
			if err := validateFactPayload(fact); (err == nil) != tt.wantSafe {
				t.Fatalf("wire admission error = %v, want safe %t", err, tt.wantSafe)
			}
		})
	}
}

func TestKubernetesLiveSecretReferenceFieldsAdmitted(t *testing.T) {
	var nilList []string
	var nilName *string
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"pod_template refs 1.3.0", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []string{"db", "tls"}}, true},
		{"pod_template refs 1.4.0 any slice", liveKindPodTemplate, "1.4.0", map[string]any{"secret_refs": []any{"db"}}, true},
		{"pod_template refs 1.0.0", liveKindPodTemplate, "1.0.0", map[string]any{"secret_refs": []string{"db"}}, true},
		{"pod_template refs nil", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": nil}, true},
		{"pod_template refs typed nil slice", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": nilList}, true},
		{"pod_template refs empty", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []string{}}, true},
		{"pod_template refs named string elements", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []liveNameAlias{"db"}}, true},
		{"pod_template refs beside env_from_secret", liveKindPodTemplate, "1.3.0", map[string]any{
			"secret_refs": []string{"db"},
			"containers":  []any{map[string]any{"name": "api", "env_from_secret": true}},
		}, true},
		{"ingress tls names", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": []string{"edge-tls"}}, true},
		{"ingress tls names any slice", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": []any{"edge-tls"}}, true},
		{"ingress tls names nil", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": nil}, true},
		{"gateway_route tls names", liveKindGatewayRoute, "1.0.0", map[string]any{"tls_secret_names": []string{"gw-tls"}}, true},
		{"gateway_route tls names 1.2.0 nil slice", liveKindGatewayRoute, "1.2.0", map[string]any{"tls_secret_names": nilList}, true},
		{"secret_metadata type opaque", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": "Opaque"}, true},
		{"secret_metadata type tls", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": "kubernetes.io/tls"}, true},
		{"secret_metadata type nil", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nil}, true},
		{"secret_metadata type typed nil pointer", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": nilName}, true},
		{"secret_metadata type named string", liveKindSecretMetadata, "1.1.0", map[string]any{"secret_type": liveNameAlias("Opaque")}, true},
		{"external_secret target name", liveKindExternalSecret, "1.0.0", map[string]any{"target_secret_name": "app-secret"}, true},
		{"external_secret target name nil", liveKindExternalSecret, "1.0.0", map[string]any{"target_secret_name": nil}, true},
		{"external_secret remote_refs any", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"key": "prod/db", "secret_key": "password-field"}},
		}, true},
		{"external_secret remote_refs map slice", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []map[string]any{{"key": "prod/db", "secret_key": "username"}, {"key": "prod/api"}},
		}, true},
		{"external_secret remote_refs string maps", liveKindExternalSecret, "1.2.0", map[string]any{
			"remote_refs": []map[string]string{{"key": "prod/db", "secret_key": "username"}},
		}, true},
		{"external_secret remote_refs nil secret_key", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"key": "prod/db", "secret_key": nil}},
		}, true},
		{"external_secret remote_refs nil", liveKindExternalSecret, "1.0.0", map[string]any{"remote_refs": nil}, true},
		{"external_secret remote_refs empty", liveKindExternalSecret, "1.0.0", map[string]any{"remote_refs": []any{}}, true},
		{"external_secret target and refs together", liveKindExternalSecret, "1.0.0", map[string]any{
			"target_secret_name": "app-secret",
			"remote_refs":        []any{map[string]any{"key": "prod/db", "secret_key": "username"}},
		}, true},
	})
}

func TestKubernetesLiveSecretReferenceFieldsFailClosed(t *testing.T) {
	runLiveAdmissionCases(t, []liveAdmissionCase{
		// Wrong fact kind: the carve-out is per (kind, key).
		{"aws_resource secret_type", "aws_resource", "1.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"aws_resource secret_refs", "aws_resource", "1.0.0", map[string]any{"secret_refs": []string{"db"}}, false},
		{"aws_resource tls_secret_names", "aws_resource", "1.0.0", map[string]any{"tls_secret_names": []string{"t"}}, false},
		{"aws_resource target_secret_name", "aws_resource", "1.0.0", map[string]any{"target_secret_name": "x"}, false},
		{"aws_resource remote_refs secret_key", "aws_resource", "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k"}},
		}, false},
		{"ingress secret_refs", liveKindIngress, "1.0.0", map[string]any{"secret_refs": []string{"db"}}, false},
		{"pod_template tls_secret_names", liveKindPodTemplate, "1.3.0", map[string]any{"tls_secret_names": []string{"t"}}, false},
		{"gateway_route secret_type", liveKindGatewayRoute, "1.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"secret_metadata target_secret_name", liveKindSecretMetadata, "1.0.0", map[string]any{"target_secret_name": "x"}, false},
		{"external_secret secret_type", liveKindExternalSecret, "1.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"secret_metadata remote_refs secret_key", liveKindSecretMetadata, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k"}},
		}, false},
		// Wrong path.
		{"external_secret secret_key at root", liveKindExternalSecret, "1.0.0", map[string]any{"secret_key": "k"}, false},
		{"external_secret secret_key under labels", liveKindExternalSecret, "1.0.0", map[string]any{
			"labels": map[string]any{"secret_key": "k"},
		}, false},
		{"external_secret secret_key under other array", liveKindExternalSecret, "1.0.0", map[string]any{
			"data": []any{map[string]any{"secret_key": "k"}},
		}, false},
		{"external_secret secret_key one level deeper", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"meta": map[string]any{"secret_key": "k"}}},
		}, false},
		{"external_secret remote_refs object not array", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": map[string]any{"secret_key": "k"},
		}, false},
		{"external_secret remote_refs nested array", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{[]any{map[string]any{"secret_key": "k"}}},
		}, false},
		{"pod_template secret_refs under labels", liveKindPodTemplate, "1.3.0", map[string]any{
			"labels": map[string]any{"secret_refs": []string{"db"}},
		}, false},
		{"pod_template secret_refs under container", liveKindPodTemplate, "1.3.0", map[string]any{
			"containers": []any{map[string]any{"secret_refs": []string{"db"}}},
		}, false},
		{"ingress tls_secret_names nested", liveKindIngress, "1.0.0", map[string]any{
			"spec": map[string]any{"tls_secret_names": []string{"t"}},
		}, false},
		{"secret_metadata secret_type nested", liveKindSecretMetadata, "1.0.0", map[string]any{
			"spec": map[string]any{"secret_type": "Opaque"},
		}, false},
		{"wrong case", liveKindSecretMetadata, "1.0.0", map[string]any{"Secret_Type": "Opaque"}, false},
		// Wrong value type.
		{"secret_refs object", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": map[string]any{"a": "b"}}, false},
		{"secret_refs string", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": "db"}, false},
		{"secret_refs number", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": 3}, false},
		{"secret_refs bool", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": true}, false},
		{"secret_refs object element", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []any{map[string]any{"password": "p"}}}, false},
		{"secret_refs number element", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []any{1}}, false},
		{"secret_refs nil element", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []any{nil}}, false},
		{"secret_refs nested array element", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": []any{[]any{"db"}}}, false},
		{"secret_refs custom marshaler object", liveKindPodTemplate, "1.3.0", map[string]any{"secret_refs": postureJSON(`{"password":"raw"}`)}, false},
		{"tls names string", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": "edge-tls"}, false},
		{"tls names object", liveKindGatewayRoute, "1.0.0", map[string]any{"tls_secret_names": map[string]any{}}, false},
		{"tls names number element", liveKindIngress, "1.0.0", map[string]any{"tls_secret_names": []any{1.5}}, false},
		{"secret_type object", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": map[string]any{"v": "x"}}, false},
		{"secret_type number", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": 7}, false},
		{"secret_type bool", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": true}, false},
		{"secret_type string slice", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": []string{"Opaque"}}, false},
		{"secret_type string map", liveKindSecretMetadata, "1.0.0", map[string]any{"secret_type": map[string]string{"a": "b"}}, false},
		{"target_secret_name object", liveKindExternalSecret, "1.0.0", map[string]any{"target_secret_name": map[string]any{"a": "b"}}, false},
		{"target_secret_name slice", liveKindExternalSecret, "1.0.0", map[string]any{"target_secret_name": []string{"a"}}, false},
		{"secret_key object", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": map[string]any{"v": "x"}}},
		}, false},
		{"secret_key number", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []map[string]any{{"secret_key": 1}},
		}, false},
		{"secret_key bool", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": false}},
		}, false},
		{"secret_key array", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": []any{"k"}}},
		}, false},
		// Other sensitive-looking keys inside remote_refs[] stay rejected,
		// even beside a valid secret_key.
		{"remote_refs password", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k", "password": "p"}},
		}, false},
		{"remote_refs secret_value", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []map[string]any{{"secret_key": "k", "secret_value": "v"}},
		}, false},
		{"remote_refs token", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []map[string]string{{"token": "t"}},
		}, false},
		{"remote_refs api_key", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"key": "x"}, map[string]any{"api_key": "a"}},
		}, false},
		{"remote_refs secret", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret": "s"}},
		}, false},
		{"remote_refs nested credential", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k", "meta": map[string]any{"credential": "c"}}},
		}, false},
		{"remote_refs custom marshaler hides password", liveKindExternalSecret, "1.0.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k", "extra": postureJSON(`{"password":"raw"}`)}},
		}, false},
		// Schema major must be exactly 1.
		{"major 2 refs", liveKindPodTemplate, "2.0.0", map[string]any{"secret_refs": []string{"db"}}, false},
		{"major 2 secret_type", liveKindSecretMetadata, "2.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"major 2 remote_refs", liveKindExternalSecret, "2.1.0", map[string]any{
			"remote_refs": []any{map[string]any{"secret_key": "k"}},
		}, false},
		{"major 0", liveKindIngress, "0.9.0", map[string]any{"tls_secret_names": []string{"t"}}, false},
		{"non-semver", liveKindIngress, "v1", map[string]any{"tls_secret_names": []string{"t"}}, false},
		{"two part semver", liveKindIngress, "1.0", map[string]any{"tls_secret_names": []string{"t"}}, false},
		{"empty schema", liveKindSecretMetadata, "", map[string]any{"secret_type": "Opaque"}, false},
		{"prerelease schema", liveKindSecretMetadata, "1.0.0-rc1", map[string]any{"secret_type": "Opaque"}, false},
		{"leading zero major", liveKindSecretMetadata, "01.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"major 10", liveKindSecretMetadata, "10.0.0", map[string]any{"secret_type": "Opaque"}, false},
		{"suffixed schema", liveKindSecretMetadata, "1.0.0 ", map[string]any{"secret_type": "Opaque"}, false},
	})
}

// TestKubernetesLiveCarveOutKeepsGenericRedactionStrict proves the new fields
// stay out of the context-free allowlist: share-safe walks and the exported
// name predicate keep rejecting all five names, and existing carve-outs still
// work on the same kinds.
func TestKubernetesLiveCarveOutKeepsGenericRedactionStrict(t *testing.T) {
	for _, key := range []string{"secret_refs", "tls_secret_names", "secret_type", "target_secret_name", "secret_key", "credential_secret_name"} {
		if _, listed := redactionSafePayloadKeys[key]; listed {
			t.Fatalf("%q must not be in the context-free redactionSafePayloadKeys", key)
		}
		if !IsSensitiveKeyName(key) {
			t.Fatalf("IsSensitiveKeyName(%q) = false, want true", key)
		}
		for _, value := range []any{"v", []string{"v"}, nil} {
			if ValidateShareSafeKeys(map[string]any{key: value}) == nil {
				t.Fatalf("ValidateShareSafeKeys accepted %q = %#v", key, value)
			}
			if validatePayload(map[string]any{key: value}) == nil {
				t.Fatalf("validatePayload accepted %q = %#v", key, value)
			}
		}
		if ValidateShareSafeKeys(map[string]any{"remote_refs": []any{map[string]any{key: "v"}}}) == nil {
			t.Fatalf("ValidateShareSafeKeys accepted nested %q", key)
		}
	}
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"env_from_secret still bool-bound", liveKindPodTemplate, "1.3.0", map[string]any{
			"secret_refs": []string{"db"},
			"containers":  []any{map[string]any{"env_from_secret": "shhh"}},
		}, false},
		{"unrelated secret key still rejected", liveKindSecretMetadata, "1.0.0", map[string]any{
			"secret_type": "Opaque", "secret_data": "x",
		}, false},
		{"password still rejected beside secret_type", liveKindSecretMetadata, "1.0.0", map[string]any{
			"secret_type": "Opaque", "password": "x",
		}, false},
	})
}

func TestKubernetesLivePlatformResourceCredentialSecretNameCarveOut(t *testing.T) {
	const kindPlatformResource = "kubernetes_live.platform_resource"
	runLiveAdmissionCases(t, []liveAdmissionCase{
		{"admits string credential_secret_name", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"provider_ref_name": "aws-default", "credential_secret_name": "aws-creds"},
		}, true},
		{"admits nil credential_secret_name", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": nil},
		}, true},
		{"admits nil crossplane summary", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": nil,
		}, true},
		{"admits string map crossplane summary", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]string{"credential_secret_name": "aws-creds"},
		}, true},
		{"rejects non-string credential_secret_name map", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": map[string]any{"raw": "secret"}},
		}, false},
		{"rejects non-string credential_secret_name slice", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": []string{"a"}},
		}, false},
		{"rejects non-string credential_secret_name int", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": 42},
		}, false},
		{"rejects sibling sensitive key inside crossplane", kindPlatformResource, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": "aws-creds", "secret_data": "leaked"},
		}, false},
		{"rejects credential_secret_name at root", kindPlatformResource, "1.0.0", map[string]any{
			"credential_secret_name": "aws-creds",
		}, false},
		{"rejects credential_secret_name on wrong kind", liveKindExternalSecret, "1.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": "aws-creds"},
		}, false},
		{"rejects credential_secret_name on major 2", kindPlatformResource, "2.0.0", map[string]any{
			"crossplane": map[string]any{"credential_secret_name": "aws-creds"},
		}, false},
		{"rejects credential_secret_name inside argocd block", kindPlatformResource, "1.0.0", map[string]any{
			"argocd": map[string]any{"credential_secret_name": "aws-creds"},
		}, false},
	})
}
