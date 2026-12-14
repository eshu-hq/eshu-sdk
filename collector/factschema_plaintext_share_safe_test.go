// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// plaintextStructuralKinds are the factschema kinds whose schemas gained
// plaintext structural fields in eshu-hq/eshu-sdk#111, plus the new
// vault_identity_group kind. Every key they declare must pass host admission
// unchanged, so the fields need no new redaction allowlist entry and no
// collector release.
var plaintextStructuralKinds = []string{
	"gcp_dns_record",
	"gcp_iam_policy_observation",
	"gcp_image_reference",
	"vault_auth_mount",
	"vault_auth_role",
	"vault_acl_policy",
	"vault_secret_engine_mount",
	"vault_kv_metadata",
	"vault_identity_entity",
	"vault_identity_alias",
	"vault_identity_group",
	"work_item.record",
	"work_item.external_link",
	"documentation_document",
	"documentation_section",
	"documentation_link",
}

// TestPlaintextStructuralSchemaKeysAreShareSafe walks every property name,
// at any depth, of the canonical and fixture-pack schemas for the kinds above
// and asserts IsSensitiveKeyName rejects none of them.
func TestPlaintextStructuralSchemaKeysAreShareSafe(t *testing.T) {
	requireFactschemaCheckout(t)
	for _, kind := range plaintextStructuralKinds {
		for _, dir := range []string{
			filepath.Join("..", "factschema", "schema"),
			filepath.Join("..", "factschema", "fixturepack", "schema"),
		} {
			path := filepath.Join(dir, kind+".v1.schema.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			var schema map[string]any
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatalf("decode %s: %v", path, err)
			}
			keys := schemaPropertyNames(schema)
			if len(keys) == 0 {
				t.Fatalf("%s declares no properties", path)
			}
			for _, key := range keys {
				if IsSensitiveKeyName(key) {
					t.Errorf("%s declares sensitive-shaped key %q; host admission would reject it", path, key)
				}
			}
		}
	}
}

// TestPlaintextStructuralFixturePayloadsPassShareSafeKeys proves the fixture
// pack's valid payloads for the same kinds pass ValidateShareSafeKeys.
func TestPlaintextStructuralFixturePayloadsPassShareSafeKeys(t *testing.T) {
	requireFactschemaCheckout(t)
	for _, kind := range plaintextStructuralKinds {
		path := filepath.Join("..", "factschema", "fixturepack", "payloads", kind+".valid.json")
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var doc any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		if err := ValidateShareSafeKeys(doc); err != nil {
			t.Errorf("%s: ValidateShareSafeKeys: %v", path, err)
		}
	}
}

// schemaPropertyNames returns the sorted property names declared anywhere in a
// JSON Schema document: top-level properties, nested object properties, and
// array item properties.
func schemaPropertyNames(node any) []string {
	seen := map[string]struct{}{}
	var walk func(any)
	walk = func(value any) {
		obj, ok := value.(map[string]any)
		if !ok {
			return
		}
		if props, ok := obj["properties"].(map[string]any); ok {
			for name, child := range props {
				seen[name] = struct{}{}
				walk(child)
			}
		}
		if items, ok := obj["items"]; ok {
			walk(items)
		}
	}
	walk(node)
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
