// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// SchemaDirEnv names the environment variable that overrides DefaultSchemaDir.
const SchemaDirEnv = "ESHU_TERRAFORM_SCHEMA_DIR"

// DefaultSchemaDir returns the schema directory for disk-based loading: the
// trimmed ESHU_TERRAFORM_SCHEMA_DIR when set, otherwise this module's
// schemas/ directory next to its source (in the module cache for consumers).
// Containerized binaries should prefer LoadEmbedded, which needs no path.
func DefaultSchemaDir() string {
	if envDir := strings.TrimSpace(os.Getenv(SchemaDirEnv)); envDir != "" {
		return envDir
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "schemas"))
}
