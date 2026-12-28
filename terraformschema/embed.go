// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"embed"
	"io/fs"
)

// embeddedSchemas carries every packaged bundle and its index so binaries can
// resolve schemas without a source-tree path.
//
//go:embed schemas/*.json.gz schemas/index.json
var embeddedSchemas embed.FS

// EmbeddedSchemasFS returns the embedded bundle directory as an fs.FS rooted at
// schemas/: index.json plus one "<namespace>.<type>.v<major>.json.gz" per
// bundle.
func EmbeddedSchemasFS() fs.FS {
	sub, err := fs.Sub(embeddedSchemas, "schemas")
	if err != nil {
		panic("terraformschema: embedded schemas directory missing: " + err.Error())
	}
	return sub
}
