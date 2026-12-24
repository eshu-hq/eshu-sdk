// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package httpwire holds the HTTP wire helpers that Eshu's read surfaces
// share: the canonical JSON response writer, envelope content negotiation, and
// the request correlation identifier.
//
// Core (go/internal/query/querycontract) owns these behaviors. eshu-api and
// eshu-mcp each hand-copied them, and the copies drifted: eshu-api wrote
// json.Marshal bytes (HTML-escaped, no trailing newline) while eshu-mcp and core
// wrote an Encoder with HTML escaping off and a trailing newline. WriteJSON pins
// the core bytes; testdata/write_json_golden.json is the shared golden both
// satellites run against.
//
// The package is standard library only and carries no Eshu-internal import, so
// wirecontract keeps its zero-dependency promise.
package httpwire
