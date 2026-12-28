// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import _ "embed"

//go:embed schema/detect_changes.schema.json
var detectChangesSchemaJSON []byte

//go:embed schema/get_repo_map.schema.json
var getRepoMapSchemaJSON []byte

// DetectChangesSchemaJSON returns a fresh copy of the canonical Draft 2020-12
// JSON Schema for detect_changes.
func DetectChangesSchemaJSON() []byte {
	out := make([]byte, len(detectChangesSchemaJSON))
	copy(out, detectChangesSchemaJSON)
	return out
}

// RepoMapSchemaJSON returns a fresh copy of the canonical Draft 2020-12
// JSON Schema for get_repo_map.
func RepoMapSchemaJSON() []byte {
	out := make([]byte, len(getRepoMapSchemaJSON))
	copy(out, getRepoMapSchemaJSON)
	return out
}

// GetRepoMapSchemaJSON returns a fresh copy of the canonical Draft 2020-12
// JSON Schema for get_repo_map.
//
// Deprecated: Use RepoMapSchemaJSON instead.
// DEFER(v0.4/v1.0): remove this compatibility alias in the next breaking release.
func GetRepoMapSchemaJSON() []byte {
	return RepoMapSchemaJSON()
}
