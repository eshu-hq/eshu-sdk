// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package collectorpack defines the collector-pack/v1 document: a declarative,
// bounded description of how to read an allowlisted HTTPS API and map its
// records to typed factschema facts, plus its strict decoder, canonical
// SHA-256 digest, static validator, and embedded JSON Schema.
//
// A pack declares metadata, an exact DNS host allowlist, environment-variable
// auth (none, bearer, basic, header, headers, plus an optional tenant header),
// required hard-capped limits, endpoints (GET or JSON POST, JSON or YAML
// responses, closed pagination modes, scope cursors, lookup caches, one-level
// fan-out, and per-status degrade rules), and mappings that turn each item
// into one fact through a closed set of field sources, transforms, and
// three-valued predicates. There is no user regex, script, or expression
// language.
//
// Decode is the only entry point that accepts bytes: it rejects unknown
// fields, duplicate or case-mismatched JSON keys, trailing data, and a second
// YAML document, applies the documented defaults, and runs Validate. Validate
// checks the SSRF host allowlist with collector/transport.NewSSRFPolicy, that
// every mapping kind has a factschema payload schema, that auth fields name
// environment variables rather than carry secrets, and every bound in
// limits.go. Digest hashes the compact JSON encoding of the normalized pack,
// so YAML and JSON spellings in any key order hash identically.
//
// Execution lives in the engine sub-package; the offline six-cell conformance
// suite lives in conformance.
package collectorpack
