// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package terraformschema serves packaged Terraform provider schemas: which
// resource and data-source types a provider major defines, their attributes
// and nested blocks, which attributes are sensitive or write-only, and which
// attributes identify a resource.
//
// The module embeds one slimmed bundle per (provider, major) under schemas/,
// named "<namespace>.<type>.v<major>.json.gz", plus an index.json manifest
// recording each bundle's source, major, exact version, SHA-256 and counts.
// Registry loads them strictly (LoadEmbedded, Default, LoadFromFS,
// LoadFromDir) and answers lookups through ResolveEntity and Resolve.
//
// Resolution never borrows across majors: a bundled requested major is
// answered from that major alone (ResolutionExact, or ResolutionNotFound with
// NotFoundTypeAbsentInRequestedMajor). Major 0 or an unbundled major yields
// ResolutionUnionFallback, the union of every bundled major holding the type,
// with redaction flags OR-ed and the highest major's types kept (TypeConflict
// marks disagreement). Provider sources are normalized by ParseProviderSource
// (registry hosts, state and legacy reference forms, and a closed alias table
// for retired namespaces); ParseMajorVersion reads a major from a version or
// a single-major constraint.
//
// LoadProviderSchema and LoadProviderSchemaFromFS keep the per-file contract
// of the former Eshu-internal package: (nil, nil) for a missing file or an
// empty provider_schemas map, a wrapped error for unreadable gzip or JSON.
// InferIdentityKeys never selects a sensitive or write-only attribute.
//
// The module depends only on the Go standard library and holds no CGO.
package terraformschema
