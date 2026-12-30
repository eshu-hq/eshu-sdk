// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadGrantsFailClosedAndCoreCompatibility(t *testing.T) {
	t.Parallel()

	t.Run("blank and dot home return nil", func(t *testing.T) {
		t.Parallel()
		for _, home := range []string{"", "   ", ".", "./"} {
			if got := ReadGrants(home); got != nil {
				t.Fatalf("ReadGrants(%q) = %+v, want nil", home, got)
			}
		}
	})

	t.Run("missing registry file returns nil", func(t *testing.T) {
		t.Parallel()
		if got := ReadGrants(t.TempDir()); got != nil {
			t.Fatalf("ReadGrants(empty dir) = %+v, want nil", got)
		}
	})

	t.Run("corrupt json returns nil", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "registry.json"), []byte("{corrupt"), 0o600); err != nil {
			t.Fatalf("write corrupt registry: %v", err)
		}
		if got := ReadGrants(dir); got != nil {
			t.Fatalf("ReadGrants(corrupt) = %+v, want nil", got)
		}
	})

	t.Run("unreadable registry path returns nil", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "registry.json"), 0o700); err != nil {
			t.Fatalf("mkdir registry.json: %v", err)
		}
		if got := ReadGrants(dir); got != nil {
			t.Fatalf("ReadGrants(dir-as-file) = %+v, want nil", got)
		}
	})

	t.Run("null json returns nil and classifies as grants_unreadable", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "registry.json"), []byte("null"), 0o600); err != nil {
			t.Fatalf("write null registry: %v", err)
		}
		grants := ReadGrants(dir)
		if grants != nil {
			t.Fatalf("ReadGrants(null) = %+v, want nil", grants)
		}
		now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
		if a, g, r := EvaluateEmissionReason(grants, DocumentationGovernedKinds(), testProducerID, testVersion, "documentation_document", "1.0.0", []string{testScope}, now); a || !g || r != ReasonGrantsUnreadable {
			t.Fatalf("EvaluateEmissionReason(null registry) = (%v, %v, %q), want grants_unreadable", a, g, r)
		}
	})

	t.Run("valid registry with omitted grants returns non-nil empty and classifies as no_matching_grant", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "registry.json"), []byte(`{"components":[]}`), 0o600); err != nil {
			t.Fatalf("write empty-grants registry: %v", err)
		}
		grants := ReadGrants(dir)
		if grants == nil || len(grants) != 0 {
			t.Fatalf("ReadGrants(omitted grants) = %#v, want non-nil empty slice", grants)
		}
		now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
		if a, g, r := EvaluateEmissionReason(grants, DocumentationGovernedKinds(), testProducerID, testVersion, "documentation_document", "1.0.0", []string{testScope}, now); a || !g || r != ReasonNoMatchingGrant {
			t.Fatalf("EvaluateEmissionReason(omitted grants) = (%v, %v, %q), want no_matching_grant", a, g, r)
		}
	})

	t.Run("literal core registry decodes read-only and cloned", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		const literalCoreRegistry = `{
  "components": [
    {"id": "dev.eshu.collector.document_import", "version": "0.1.0", "publisher": "eshu-hq"}
  ],
  "grants": [
    {"producer_id": "dev.eshu.collector.document_import", "version": "0.1.0",
     "kind": "documentation_document", "schema_versions": ["1.0.0"],
     "scope": "documentation", "expires_at": "2027-01-01T00:00:00Z", "revoked": false},
    {"producer_id": "dev.eshu.collector.document_import", "version": "v0.1.0",
     "kind": "documentation_section", "schema_versions": ["1.1.0"],
     "scope": "documentation", "expires_at": "2027-01-01T00:00:00Z", "revoked": false}
  ]
}
`
		regPath := filepath.Join(dir, "registry.json")
		if err := os.WriteFile(regPath, []byte(literalCoreRegistry), 0o600); err != nil {
			t.Fatalf("write literal registry.json: %v", err)
		}
		grants := ReadGrants(dir)
		if len(grants) != 2 || grants[0].Kind != "documentation_document" || grants[1].Kind != "documentation_section" {
			t.Fatalf("ReadGrants = %+v, want the two documentation grants", grants)
		}
		grants[0].Kind = "mutated"
		grants[0].SchemaVersions[0] = "mutated"
		again := ReadGrants(dir)
		if again[0].Kind != "documentation_document" || again[0].SchemaVersions[0] != "1.0.0" {
			t.Fatalf("returned grants are not a safe clone: %+v", again[0])
		}
		after, err := os.ReadFile(regPath)
		if err != nil {
			t.Fatalf("re-read registry.json: %v", err)
		}
		if string(after) != literalCoreRegistry {
			t.Fatal("ReadGrants modified registry.json; must be strictly read-only")
		}

		now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
		allowed, isGoverned, reason := EvaluateEmissionReason(
			again, DocumentationGovernedKinds(), testProducerID, testVersion,
			"documentation_section", "1.1.0", []string{testScope}, now,
		)
		if !allowed || !isGoverned || reason != ReasonGranted {
			t.Fatalf("core-fixture section emission = (%v, %v, %q), want granted", allowed, isGoverned, reason)
		}
	})
}
