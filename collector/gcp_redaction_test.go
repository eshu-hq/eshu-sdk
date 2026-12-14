// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"math"
	"testing"
)

type (
	gcpTestBool  bool
	gcpTestCount int
)

func gcpTestContract() Contract {
	return Contract{
		ProtocolVersion: ProtocolVersionV1Alpha1,
		Facts: []FactDeclaration{
			{
				Kind:             "gcp_iam_permission_policy",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []SourceConfidence{SourceConfidenceReported},
			},
			{
				Kind:             "gcp_cloud_resource",
				SchemaVersions:   []string{"1.0.0"},
				SourceConfidence: []SourceConfidence{SourceConfidenceReported},
			},
		},
	}
}

func gcpResultWithFacts(t *testing.T, facts ...Fact) Result {
	t.Helper()
	res := readFixture(t, "complete")
	template := res.Facts[0]
	res.Facts = make([]Fact, 0, len(facts))
	for _, f := range facts {
		f.SchemaVersion = "1.0.0"
		f.SourceConfidence = SourceConfidenceReported
		f.ObservedAt = template.ObservedAt
		f.SourceRef = template.SourceRef
		f.SourceRef.FactKey = f.StableKey
		res.Facts = append(res.Facts, f)
	}
	return res
}

// TestIsSensitiveKeyNameExemptsGCPMetadataKeys locks the key-only half of the
// GCP metadata-only carve-outs (eshu-hq/eshu#12265): exact allowlisted names
// report non-sensitive while nearby unlisted keys stay sensitive.
func TestIsSensitiveKeyNameExemptsGCPMetadataKeys(t *testing.T) {
	t.Parallel()

	for _, key := range []string{"resource_is_secret", "secret_mount_count", "dns_authorization_count"} {
		if IsSensitiveKeyName(key) {
			t.Fatalf("IsSensitiveKeyName(%q) = true, want false (allowlisted exact name)", key)
		}
	}
	for _, key := range []string{
		"secret_value",
		"secret_mount",
		"secret_mounts",
		"dns_authorization",
		"dns_authorization_token",
		"resource_secret",
		"is_secret",
	} {
		if !IsSensitiveKeyName(key) {
			t.Fatalf("IsSensitiveKeyName(%q) = false, want true (unlisted key must stay sensitive)", key)
		}
	}
}

// TestResourceIsSecretBoolBoundCarveOut proves resource_is_secret is
// value-bound to plain Go bool or untyped nil across all validation gates.
func TestResourceIsSecretBoolBoundCarveOut(t *testing.T) {
	t.Parallel()

	validator := NewValidator(gcpTestContract())

	for _, value := range []any{true, false, nil} {
		payload := map[string]any{"resource_is_secret": value}
		if err := validatePayload(payload); err != nil {
			t.Fatalf("validatePayload(resource_is_secret=%v) error = %v, want nil", value, err)
		}
		if err := ValidateShareSafeKeys(payload); err != nil {
			t.Fatalf("ValidateShareSafeKeys(resource_is_secret=%v) error = %v, want nil", value, err)
		}
		fact := Fact{Kind: "gcp_iam_permission_policy", StableKey: "gcp:policy:1", Payload: payload}
		res := gcpResultWithFacts(t, fact)
		for _, candidate := range []Result{res, wireResult(t, res)} {
			if _, err := validator.ValidateResult(candidate); err != nil {
				t.Fatalf("ValidateResult(resource_is_secret=%v) error = %v, want nil", value, err)
			}
		}
	}

	rejectedWireAndNative := []struct {
		name  string
		value any
	}{
		{name: "secret string", value: "my-secret"},
		{name: "string true", value: "true"},
		{name: "empty string", value: ""},
		{name: "int 1", value: 1},
		{name: "int 0", value: 0},
		{name: "float64 1", value: float64(1)},
		{name: "json.Number 1", value: json.Number("1")},
		{name: "map", value: map[string]any{"flag": true}},
		{name: "slice", value: []any{true}},
	}
	for _, tc := range rejectedWireAndNative {
		payload := map[string]any{"resource_is_secret": tc.value}
		if err := validatePayload(payload); err == nil {
			t.Fatalf("validatePayload(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
		}
		if err := ValidateShareSafeKeys(payload); err == nil {
			t.Fatalf("ValidateShareSafeKeys(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
		}
		fact := Fact{Kind: "gcp_iam_permission_policy", StableKey: "gcp:policy:1", Payload: payload}
		res := gcpResultWithFacts(t, fact)
		for _, candidate := range []Result{res, wireResult(t, res)} {
			if _, err := validator.ValidateResult(candidate); err == nil {
				t.Fatalf("ValidateResult(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
			}
		}
	}

	trueVal := true
	for _, tc := range []struct {
		name  string
		value any
	}{
		{name: "non-nil *bool", value: &trueVal},
		{name: "typed nil *bool", value: (*bool)(nil)},
		{name: "named bool type", value: gcpTestBool(true)},
	} {
		payload := map[string]any{"resource_is_secret": tc.value}
		if err := validatePayload(payload); err == nil {
			t.Fatalf("validatePayload(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
		}
		if err := ValidateShareSafeKeys(payload); err == nil {
			t.Fatalf("ValidateShareSafeKeys(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
		}
		fact := Fact{Kind: "gcp_iam_permission_policy", StableKey: "gcp:policy:1", Payload: payload}
		if _, err := validator.ValidateResult(gcpResultWithFacts(t, fact)); err == nil {
			t.Fatalf("ValidateResult(resource_is_secret=%s) error = nil, want sensitive-key rejection", tc.name)
		}
	}
}

// TestGCPCountBoundCarveOut proves secret_mount_count and
// dns_authorization_count are value-bound to non-negative whole numeric counts
// or untyped nil across all validation gates.
func TestGCPCountBoundCarveOut(t *testing.T) {
	t.Parallel()

	validator := NewValidator(gcpTestContract())
	countKeys := []string{"secret_mount_count", "dns_authorization_count"}

	admittedValues := []struct {
		name  string
		value any
	}{
		{name: "int 0", value: 0},
		{name: "int 2", value: 2},
		{name: "int8 1", value: int8(1)},
		{name: "int16 1", value: int16(1)},
		{name: "int32 1", value: int32(1)},
		{name: "int64 2", value: int64(2)},
		{name: "uint 0", value: uint(0)},
		{name: "uint8 1", value: uint8(1)},
		{name: "uint16 1", value: uint16(1)},
		{name: "uint32 1", value: uint32(1)},
		{name: "uint64 2", value: uint64(2)},
		{name: "float32 2", value: float32(2)},
		{name: "float64 0", value: float64(0)},
		{name: "float64 2", value: float64(2)},
		{name: "json.Number 0", value: json.Number("0")},
		{name: "json.Number 2", value: json.Number("2")},
		{name: "untyped nil", value: nil},
	}

	for _, key := range countKeys {
		for _, tc := range admittedValues {
			payloads := []struct {
				shape   string
				payload map[string]any
			}{
				{shape: "top-level", payload: map[string]any{key: tc.value}},
				{shape: "nested-attributes", payload: map[string]any{"attributes": map[string]any{key: tc.value}}},
			}
			for _, p := range payloads {
				if err := validatePayload(p.payload); err != nil {
					t.Fatalf("validatePayload(%s %s %s) error = %v, want nil", p.shape, key, tc.name, err)
				}
				if err := ValidateShareSafeKeys(p.payload); err != nil {
					t.Fatalf("ValidateShareSafeKeys(%s %s %s) error = %v, want nil", p.shape, key, tc.name, err)
				}
				fact := Fact{Kind: "gcp_cloud_resource", StableKey: "gcp:resource:1", Payload: p.payload}
				res := gcpResultWithFacts(t, fact)
				for _, candidate := range []Result{res, wireResult(t, res)} {
					if _, err := validator.ValidateResult(candidate); err != nil {
						t.Fatalf("ValidateResult(%s %s %s) error = %v, want nil", p.shape, key, tc.name, err)
					}
				}
			}
		}
	}

	rejectedWireAndNative := []struct {
		name  string
		value any
	}{
		{name: "secret string", value: "secret-val"},
		{name: "numeric string", value: "2"},
		{name: "empty string", value: ""},
		{name: "negative int", value: -1},
		{name: "negative int64", value: int64(-1)},
		{name: "negative float64", value: float64(-1)},
		{name: "negative float32", value: float32(-1)},
		{name: "fractional float64", value: 1.5},
		{name: "fractional float32", value: float32(1.5)},
		{name: "json.Number negative", value: json.Number("-1")},
		{name: "json.Number fractional", value: json.Number("1.5")},
		{name: "bool true", value: true},
		{name: "bool false", value: false},
		{name: "map", value: map[string]any{"count": 1}},
		{name: "slice", value: []any{1}},
	}
	for _, key := range countKeys {
		for _, tc := range rejectedWireAndNative {
			payload := map[string]any{"attributes": map[string]any{key: tc.value}}
			if err := validatePayload(payload); err == nil {
				t.Fatalf("validatePayload(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
			if err := ValidateShareSafeKeys(payload); err == nil {
				t.Fatalf("ValidateShareSafeKeys(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
			fact := Fact{Kind: "gcp_cloud_resource", StableKey: "gcp:resource:1", Payload: payload}
			res := gcpResultWithFacts(t, fact)
			for _, candidate := range []Result{res, wireResult(t, res)} {
				if _, err := validator.ValidateResult(candidate); err == nil {
					t.Fatalf("ValidateResult(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
				}
			}
		}
	}

	// Non-JSON-serializable or native-only invalid values must also fail closed.
	two := 2
	rejectedNonWire := []struct {
		name  string
		value any
	}{
		{name: "float64 NaN", value: math.NaN()},
		{name: "float64 +Inf", value: math.Inf(1)},
		{name: "float64 -Inf", value: math.Inf(-1)},
		{name: "float32 NaN", value: float32(math.NaN())},
		{name: "float32 +Inf", value: float32(math.Inf(1))},
		{name: "float32 -Inf", value: float32(math.Inf(-1))},
		{name: "json.Number leading zero", value: json.Number("01")},
		{name: "json.Number exponent", value: json.Number("1e2")},
		{name: "json.Number non-numeric", value: json.Number("secret")},
		{name: "non-nil *int", value: &two},
		{name: "typed nil *int", value: (*int)(nil)},
		{name: "named int type", value: gcpTestCount(2)},
	}
	for _, key := range countKeys {
		for _, tc := range rejectedNonWire {
			if redactionSafeValue(key, tc.value) {
				t.Fatalf("redactionSafeValue(%q, %s) = true, want false", key, tc.name)
			}
			payload := map[string]any{"attributes": map[string]any{key: tc.value}}
			if err := ValidateShareSafeKeys(payload); err == nil {
				t.Fatalf("ValidateShareSafeKeys(%s %s) error = nil, want sensitive-key rejection", key, tc.name)
			}
			if err := validatePayload(payload); err == nil {
				t.Fatalf("validatePayload(%s %s) error = nil, want rejection", key, tc.name)
			}
		}
	}
}

// TestGCPValidatorResultAllowsMetadataFieldsAndRejectsRealSecrets exercises
// full Validator.ValidateResult on a multi-family GCP result carrying
// gcp_iam_permission_policy.resource_is_secret and gcp_cloud_resource
// attributes secret_mount_count + dns_authorization_count, while proving real
// secret keys and wrong-typed values still fail closed.
func TestGCPValidatorResultAllowsMetadataFieldsAndRejectsRealSecrets(t *testing.T) {
	t.Parallel()

	validator := NewValidator(gcpTestContract())

	policyFact := Fact{
		Kind:      "gcp_iam_permission_policy",
		StableKey: "gcp:iam:project-1:secret-1",
		Payload: map[string]any{
			"project_id":         "project-1",
			"resource_name":      "projects/project-1/secrets/app-config",
			"resource_is_secret": true,
		},
	}
	resourceFact := Fact{
		Kind:      "gcp_cloud_resource",
		StableKey: "gcp:run:project-1:us-central1:api",
		Payload: map[string]any{
			"project_id": "project-1",
			"attributes": map[string]any{
				"secret_mount_count":      2,
				"dns_authorization_count": 1,
			},
		},
	}

	valid := gcpResultWithFacts(t, policyFact, resourceFact)
	for _, candidate := range []Result{valid, wireResult(t, valid)} {
		report, err := validator.ValidateResult(candidate)
		if err != nil {
			t.Fatalf("ValidateResult(valid GCP multi-family result) error = %v, want nil", err)
		}
		if report.FactCount != 2 {
			t.Fatalf("ValidateResult FactCount = %d, want 2", report.FactCount)
		}
	}

	for _, badKey := range []string{"secret_value", "api_key", "token"} {
		badResource := Fact{
			Kind:      "gcp_cloud_resource",
			StableKey: "gcp:run:project-1:us-central1:api",
			Payload: map[string]any{
				"project_id": "project-1",
				"attributes": map[string]any{
					"secret_mount_count":      2,
					"dns_authorization_count": 1,
					badKey:                    "shhh",
				},
			},
		}
		badRes := gcpResultWithFacts(t, policyFact, badResource)
		if _, err := validator.ValidateResult(badRes); err == nil {
			t.Fatalf("ValidateResult(with %q) error = nil, want sensitive-key rejection", badKey)
		}
	}

	badPolicy := Fact{
		Kind:      "gcp_iam_permission_policy",
		StableKey: "gcp:iam:project-1:secret-1",
		Payload: map[string]any{
			"project_id":         "project-1",
			"resource_is_secret": "my-secret",
		},
	}
	if _, err := validator.ValidateResult(gcpResultWithFacts(t, badPolicy, resourceFact)); err == nil {
		t.Fatal("ValidateResult(string resource_is_secret) error = nil, want sensitive-key rejection")
	}
}
