// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// secretScanningSchemaPaths are the checked-in factschema JSON Schemas for the
// secret scanning kind, relative to this package directory. factschema is a
// sibling Go module, so the test reads the files instead of importing it.
var secretScanningSchemaPaths = []string{
	filepath.Join("..", "factschema", "schema", "security_alert.secret_scanning_alert.v1.schema.json"),
	filepath.Join("..", "factschema", "fixturepack", "schema", "security_alert.secret_scanning_alert.v1.schema.json"),
}

// secretScanningFixturePayloadPath is the fixture pack's valid payload, which
// out-of-tree collectors copy; it must pass host admission.
var secretScanningFixturePayloadPath = filepath.Join("..", "factschema", "fixturepack", "payloads", "security_alert.secret_scanning_alert.valid.json")

// requireFactschemaCheckout skips when the collector module runs outside the
// repository checkout (for example from the module cache, where the sibling
// factschema module is absent). Inside the checkout, the factschema go.mod
// exists and every schema file is then required, so a moved or deleted schema
// fails the drift test instead of skipping it.
func requireFactschemaCheckout(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(filepath.Join("..", "factschema", "go.mod")); errors.Is(err, fs.ErrNotExist) {
		t.Skip("sibling factschema module not present; drift test runs in the repository checkout")
	} else if err != nil {
		t.Fatalf("stat factschema go.mod: %v", err)
	}
}

// TestSecretScanningRootAllowlistMatchesFactschema keeps the host admission
// allowlist and the factschema contract in lockstep: the closed root-key set
// must equal the schema's declared properties exactly. A field added to only
// one side fails here, so a collector can never emit a field the host admits
// but the decoder rejects, or the reverse.
func TestSecretScanningRootAllowlistMatchesFactschema(t *testing.T) {
	requireFactschemaCheckout(t)
	want := make([]string, 0, len(secretScanningRootKeys))
	for key := range secretScanningRootKeys {
		want = append(want, key)
	}
	sort.Strings(want)
	for _, path := range secretScanningSchemaPaths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		got := make([]string, 0, len(schema.Properties))
		for key := range schema.Properties {
			got = append(got, key)
		}
		sort.Strings(got)
		if len(got) != len(want) {
			t.Fatalf("%s declares %d properties %v, allowlist has %d %v", path, len(got), got, len(want), want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%s properties %v differ from allowlist %v", path, got, want)
			}
		}
	}
}

// TestSecretScanningFixturePayloadPassesAdmission proves the fixture pack's
// valid payload, which out-of-tree collectors copy, passes ValidateResult.
func TestSecretScanningFixturePayloadPassesAdmission(t *testing.T) {
	requireFactschemaCheckout(t)
	raw, err := os.ReadFile(secretScanningFixturePayloadPath)
	if err != nil {
		t.Fatalf("read %s: %v", secretScanningFixturePayloadPath, err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode %s: %v", secretScanningFixturePayloadPath, err)
	}
	result := secretScanningResultFor(t, payload)
	validator := NewValidator(secretScanningResultContract())
	for _, candidate := range []Result{result, wireResult(t, result)} {
		if _, err := validator.ValidateResult(candidate); err != nil {
			t.Fatalf("ValidateResult(fixture pack valid payload) error = %v, want nil", err)
		}
	}
}
