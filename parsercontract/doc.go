// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package parsercontract is the root of the pure-Go parser/core shared
// contract module (ADR-0003). It holds no code; the contracts live in the
// subpackages ported from Eshu core at the commit recorded in
// docs/provenance.md:
//
//   - analysis/cfg, analysis/taint, analysis/summary, analysis/interproc,
//     analysis/valueflow: pure-Go control-flow, intraprocedural taint,
//     incremental function summaries, interprocedural call-graph solving,
//     and cross-file value-flow analysis engines shared by parsers and the
//     core reducer.
//   - fingerprint: pure-Go body-fingerprint wire codec (EncodeSketch,
//     DecodeSketch, EncodeShingles, DecodeShingles, BandHashes), metadata
//     keys, Stats aggregation, and token-level MinHash/shingle/LSH math.
//     Tree-sitter leaf extraction stays in eshu-parser.
//   - toml/bounds: linear-time TOML nesting-depth and key-lookup work guard
//     for hostile inputs before decoding with github.com/pelletier/go-toml/v2.
//   - pathrule: shared repository-path classification rules (FixtureDirPattern,
//     InFixtureDir, IsExcludedYAMLPath).
//   - lineending: length-preserving bare-CR line-ending normalization
//     (NormalizeLineEndings).
//   - manifest/composer, manifest/maven, manifest/python: pure-Go manifest
//     package-name extraction, normalization, and pip specifier sanitization.
//   - packer: pure-Go Packer HCL path and JSON document detection predicates
//     (IsHCLPath, IsJSONDocument). Full HCL/JSON parsing stays in eshu-parser.
//   - terraform/resource: static Terraform resource service and category
//     classification (ClassifyResourceService, ClassifyResourceCategory).
//     Schema loading and embedded provider schemas stay in Eshu core.
//
// The module must never depend on Eshu core, on any sibling eshu-sdk
// module, on tree-sitter or CGO grammars, on hashicorp/hcl/v2 or go-cty, or
// on storage/runtime clients. The only allowed third-party dependency is
// github.com/pelletier/go-toml/v2. The dependency guard (depguard_test.go
// and scripts/ci/check-parsercontract-deps.sh) enforces that boundary.
package parsercontract
