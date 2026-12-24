// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package entrypoints_test

import (
	"fmt"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/entrypoints"
)

func Example() {
	files, err := entrypoints.Generate(entrypoints.Manifest{
		SchemaVersion:      1,
		CommandDir:         "cmd/sample-collector",
		HandlerImportPath:  "example.com/provider/handler",
		HandlerFunc:        "Handle",
		SupportedProtocols: []string{collector.ProtocolVersionV1Alpha1},
		MaxRequestBytes:    1024 * 1024,
		MaxResultBytes:     16 * 1024 * 1024,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("files=%d first=%s\n", len(files), files[0].Name)
	// Output:
	// files=1 first=main.go
}
