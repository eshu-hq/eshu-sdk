// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package resultshape defines the MCP tools/call result layout vocabulary
// (Dual or Structured), its strict parser, default fallback helper, and
// per-request context override helpers.
//
// This package imports only the Go standard library so clients and servers can
// share the layout contract without pulling in core or third-party packages.
package resultshape
