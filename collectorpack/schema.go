// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import _ "embed"

//go:embed schema/collector-pack.v1.schema.json
var schemaBytes []byte

// Schema returns the collector-pack/v1 JSON Schema (Draft 2020-12). The
// returned slice is a copy; callers may modify it. The schema describes the
// document shape; Validate remains the authority for cross-field rules.
func Schema() []byte { return append([]byte(nil), schemaBytes...) }
