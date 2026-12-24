// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package querycontract defines the dependency-neutral query read contracts
// shared by Eshu's query surfaces: the response and error envelopes, the
// truth/freshness/profile vocabularies, the capability registry, the bounded
// graph-read and PostgreSQL-reader error contract, the repository-access
// authorization seam, the collector-list readiness envelope, and the
// GraphQuery/ContentStore read ports with the content models they exchange.
//
// The package depends only on the Go standard library and its sibling
// runtimecontract packages (auth, scope, and the querycontract/fields and
// querycontract/rowvalue leaves). It never imports Eshu core, a storage or
// graph driver, or a telemetry provider: shapes ported from core arrive as
// reviewed standard-library-only copies, and the reader sentinels core's
// storage layer owns (ErrReaderStale, ErrReaderUnavailable,
// ErrSnapshotExportUnqualified, ReaderRetryAfterSeconds) are re-declared
// here with byte-identical values so this module stays import-free.
//
// EnvelopeMIMEType is likewise duplicated locally rather than imported from
// the apicontract module: the two modules version independently, and a
// cross-module import without a replace directive cannot resolve here. The
// contract tests pin the exact bytes so the copies cannot drift silently.
package querycontract
