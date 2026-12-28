// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultSchemaDirPrefersEnvironmentOverride(t *testing.T) {
	t.Setenv(SchemaDirEnv, "  /tmp/custom-schemas  ")
	if got := DefaultSchemaDir(); got != "/tmp/custom-schemas" {
		t.Fatalf("DefaultSchemaDir() = %q", got)
	}
}

func TestDefaultSchemaDirIsModuleSchemasDir(t *testing.T) {
	t.Setenv(SchemaDirEnv, "")
	dir := DefaultSchemaDir()
	if filepath.Base(dir) != "schemas" {
		t.Fatalf("DefaultSchemaDir() = %q", dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "index.json")); err != nil {
		t.Fatalf("index.json missing under %s: %v", dir, err)
	}
	r, err := LoadFromDir(dir)
	if err != nil {
		t.Fatalf("LoadFromDir(DefaultSchemaDir()): %v", err)
	}
	embedded, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Sources()) != len(embedded.Sources()) {
		t.Fatalf("disk and embedded registries differ: %d vs %d", len(r.Sources()), len(embedded.Sources()))
	}
}
