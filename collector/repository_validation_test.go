// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"testing"
	"time"
)

func testRepositoryFact(kind, schema string, payload map[string]any) Fact {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	return Fact{
		Kind:             kind,
		SchemaVersion:    schema,
		StableKey:        "repository:r_test",
		SourceConfidence: SourceConfidenceObserved,
		ObservedAt:       now,
		SourceRef: SourceRef{
			SourceSystem: "git",
			ScopeID:      "git-repository-scope:repository:r_test",
			GenerationID: "gen-1",
			FactKey:      "repository:r_test",
			URI:          "git://acme/repo",
			RecordID:     "repository:r_test",
		},
		Payload: payload,
	}
}

func TestRepositoryImportsMapAdmitsSymbolNamesToFilePaths(t *testing.T) {
	t.Parallel()

	nativeFact := testRepositoryFact("repository", "1.0.0", map[string]any{
		"repo_id": "repository:r_test",
		"imports_map": map[string][]string{
			"read_secret": {"scripts/read_secret.py"},
			"test_job_keeps_passwords_out_of_the_server_log": {"scripts/test_logs.py"},
			"mint_token":        {"auth/token.go"},
			"api_key_validator": {"auth/keys.go"},
			"empty_paths":       nil,
		},
	})
	if err := validateFactPayload(nativeFact); err != nil {
		t.Fatalf("validateFactPayload(native imports_map) error = %v, want nil", err)
	}

	rawJSON, err := json.Marshal(nativeFact.Payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(rawJSON, &decoded); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	wireFact := testRepositoryFact("repository", "1.0.0", decoded)
	if err := validateFactPayload(wireFact); err != nil {
		t.Fatalf("validateFactPayload(wire imports_map) error = %v, want nil", err)
	}

	// Null imports_map is also safe.
	if err := validateFactPayload(testRepositoryFact("repository", "1.0.0", map[string]any{
		"imports_map": nil,
	})); err != nil {
		t.Fatalf("validateFactPayload(nil imports_map) error = %v, want nil", err)
	}
}

func TestRepositoryImportsMapTypedNilParityWithWireNull(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		payload map[string]any
	}{
		{
			name: "typed-nil map path value",
			payload: map[string]any{
				"imports_map": map[string]any{"sym": map[string]any(nil)},
			},
		},
		{
			name: "typed-nil string-map path value",
			payload: map[string]any{
				"imports_map": map[string]any{"sym": map[string]string(nil)},
			},
		},
		{
			name: "typed-nil string slice as imports_map",
			payload: map[string]any{
				"imports_map": []string(nil),
			},
		},
		{
			name: "typed-nil any slice as imports_map",
			payload: map[string]any{
				"imports_map": []any(nil),
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := validateFactPayload(testRepositoryFact("repository", "1.0.0", tc.payload)); err != nil {
				t.Fatalf("validateFactPayload(%s) error = %v, want nil (wire null parity)", tc.name, err)
			}
		})
	}
}

func TestRepositoryImportsMapFailsClosedOnUnsafeShapesAndScopes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		kind    string
		schema  string
		payload map[string]any
	}{
		{
			name:   "string value instead of path list",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": map[string]any{"read_secret": "super-secret-value"},
			},
		},
		{
			name:   "nested map value",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": map[string]any{"read_secret": map[string]any{"password": "shhh"}},
			},
		},
		{
			name:   "non-string element inside path slice",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": map[string]any{"read_secret": []any{"ok.go", map[string]any{"secret": "raw"}}},
			},
		},
		{
			name:   "non-object imports_map",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": "not-a-map",
			},
		},
		{
			name:   "non-nil empty slice imports_map",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": []string{},
			},
		},
		{
			name:   "non-nil empty map path value",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": map[string]any{"sym": map[string]any{}},
			},
		},
		{
			name:   "wrong fact kind",
			kind:   "file",
			schema: "1.0.0",
			payload: map[string]any{
				"imports_map": map[string][]string{"read_secret": {"a.go"}},
			},
		},
		{
			name:   "wrong schema major",
			kind:   "repository",
			schema: "2.0.0",
			payload: map[string]any{
				"imports_map": map[string][]string{"read_secret": {"a.go"}},
			},
		},
		{
			name:   "nested imports_map not at root",
			kind:   "repository",
			schema: "1.0.0",
			payload: map[string]any{
				"nested": map[string]any{
					"imports_map": map[string][]string{"read_secret": {"a.go"}},
				},
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := validateFactPayload(testRepositoryFact(tc.kind, tc.schema, tc.payload)); err == nil {
				t.Fatalf("validateFactPayload(%s) succeeded, want rejection", tc.name)
			}
		})
	}

	// Context-free share check must still reject sensitive symbol keys.
	if err := ValidateShareSafeKeys(map[string]any{
		"imports_map": map[string]any{"read_secret": []any{"a.go"}},
	}); err == nil {
		t.Fatal("ValidateShareSafeKeys accepted imports_map.read_secret, want rejection")
	}
}

func TestDockerfileDroppedCredentialsCountBound(t *testing.T) {
	t.Parallel()

	for _, okVal := range []any{0, 2, float64(4), json.Number("3"), nil} {
		payload := map[string]any{"dockerfile_dropped_credentials": okVal}
		if err := validateFactPayload(testRepositoryFact("file", "1.0.0", payload)); err != nil {
			t.Fatalf("validateFactPayload(dockerfile_dropped_credentials=%#v) error = %v, want nil", okVal, err)
		}
	}
	for _, badVal := range []any{"raw-secret", -1, 1.5, true, map[string]any{"k": "v"}} {
		payload := map[string]any{"dockerfile_dropped_credentials": badVal}
		if err := validateFactPayload(testRepositoryFact("file", "1.0.0", payload)); err == nil {
			t.Fatalf("validateFactPayload(dockerfile_dropped_credentials=%#v) succeeded, want rejection", badVal)
		}
	}
}
