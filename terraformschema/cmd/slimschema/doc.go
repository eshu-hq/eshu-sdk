// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Command slimschema packages one raw `terraform providers schema -json`
// document into a terraformschema bundle: it slims the document, proves the
// resource, data-source, sensitive and write-only counts survived, writes
// "<namespace>.<type>.v<major>.json.gz" with deterministic gzip, and upserts
// that bundle's entry in index.json without touching any other entry.
//
// Usage:
//
//	slimschema -in raw.json -source hashicorp/aws -major 6 -version 6.75.0 -out-dir schemas
//
// -in may name a gzip file (".gz"), which lets existing bundles be re-slimmed.
package main
