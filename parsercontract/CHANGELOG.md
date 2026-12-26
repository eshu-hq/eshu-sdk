# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/parsercontract` module
path. It starts an independent version line; there is no prior in-tree tag
for this path. Candidate entries describe source changes; tag publication
and production consumer support are separate states.

## [Unreleased]

## [0.1.0] - Prepared (unpublished)

Initial pure-Go parser/core shared contract module (eshu-hq/eshu-sdk#159,
ADR-0003). Cut only after Eshu core and `eshu-parser` are both green on the
same release candidate (see [compatibility](../docs/compatibility.md)).

- Ported pure-Go analysis engines from Eshu core (`4cf1194e9b`):
  `analysis/cfg`, `analysis/taint`, `analysis/summary`,
  `analysis/interproc`, and `analysis/valueflow`.
- Ported pure-Go `fingerprint` codec, metadata keys, `Stats`, and
  token-level MinHash/shingle/LSH math (excluding tree-sitter AST leaf
  extraction).
- Ported `toml/bounds` (whole `parser/shared/toml/nesting` guard and its
  full hostile-input test suite).
- Ported `pathrule` (`FixtureDirPattern`, `InFixtureDir`,
  `IsExcludedYAMLPath`) and `lineending` (`NormalizeLineEndings`).
- Ported pure-Go manifest helpers: `manifest/composer`, `manifest/maven`,
  and `manifest/python` (using `go-toml/v2` + `toml/bounds`).
- Ported pure-Go Packer detection predicates (`packer`: `IsHCLPath`,
  `IsJSONDocument`) without `hashicorp/hcl/v2` or `go-cty`.
- Ported static Terraform resource classifiers (`terraform/resource`:
  `ClassifyResourceService`, `ClassifyResourceCategory`) without provider
  schema loading or embedded schema files.
- Added golden parity fixtures pinning summary versions, interproc solve
  outputs, and fingerprint shingle/sketch/band-hash encodings byte-for-byte
  against Eshu core `4cf1194e9b`.
- Added production and test dependency guards (`depguard_test.go`,
  `scripts/ci/check-parsercontract-deps.sh`, and seeded RED/GREEN
  `scripts/ci/test-parsercontract-depguard.sh`) restricting the module
  closure to the Go standard library and `github.com/pelletier/go-toml/v2`.

## [0.1.0-rc.1] - Prepared (unpublished)

- Release candidate carrying the initial `parsercontract` port listed under
  `0.1.0` above for lockstep `eshu-parser` and Eshu core qualification.
