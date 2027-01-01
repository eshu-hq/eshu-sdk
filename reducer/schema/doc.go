// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package schema embeds the committed reducer-sdk/v1alpha1 JSON Schemas:
// the request envelope, the NDJSON stream frame (node, edge, and finding
// intents, status, and terminal), and the ComponentPackage manifest for
// componentType reducer.
//
// The schemas describe structure and bounds. Rules JSON Schema cannot express
// (raw SQL or Cypher rejection, credential-like keys and values, the declared
// graph surface, quotas, and idempotency-key uniqueness) are enforced by the
// Go validators in package reducer and package reducer/stream. Tests in this
// package pin each Go wire type to its schema: every JSON field name must
// appear on both sides, so the two cannot drift apart silently.
//
// This package imports only the standard library.
package schema
