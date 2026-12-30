// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package main implements the schemagen command, which regenerates the
// checked-in JSON Schema artifacts under factschema/schema/. Run it via
// `go generate ./...` from the factschema module root (see the //go:generate
// directive in decode.go), or directly with:
//
//	go run ./internal/schemagen/cmd
//
// The command is deterministic: running it twice in a row against an
// unchanged struct produces byte-identical output, which is what
// schema_gen_test.go's drift test relies on.
package main
