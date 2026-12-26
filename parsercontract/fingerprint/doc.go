// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package fingerprint provides the pure-Go wire codec, entity metadata keys,
// per-file Stats aggregation, and token-level hashing/MinHash/LSH math for
// function body fingerprints shared between eshu-parser and Eshu core.
//
// Tree-sitter leaf collection, language tables, FingerprintBody(ies), and
// Attach* stay in eshu-parser so Eshu core and other pure-Go consumers never
// link tree-sitter or CGO grammars.
package fingerprint
