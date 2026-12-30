# Parser Contract Module

This module publishes the pure-Go shared contracts that both `eshu-parser`
and Eshu core (reducer, relationships, storage, replay) depend on without
pulling tree-sitter, CGO, or `hashicorp/hcl/v2` into Eshu core binaries
([ADR-0003](../docs/decisions/ADR-0003-six-independent-ga-modules.md)).

The only external dependency is `github.com/pelletier/go-toml/v2`. The
dependency guard ([`depguard_test.go`](depguard_test.go) and
[`scripts/ci/check-parsercontract-deps.sh`](../scripts/ci/check-parsercontract-deps.sh))
forbids Eshu core, sibling `eshu-sdk` modules, tree-sitter, `hashicorp/hcl`,
`go-cty`, storage drivers, and any unlisted third-party package.

Ported from Eshu core at the commit recorded in
[docs/provenance.md](../docs/provenance.md).

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/parsercontract`
- Tag prefix: `parsercontract/vX.Y.Z`
- Latest published tag: `parsercontract/v0.1.0` (see
  [CHANGELOG.md](CHANGELOG.md) and
  [docs/compatibility.md](../docs/compatibility.md))

There is no root Go module. Each module is tested and versioned
independently with `GOWORK=off`.

## Contracts

- `analysis/cfg` — intraprocedural control-flow graphs, post-dominance,
  control dependence, reaching definitions, and hard size limits.
- `analysis/taint` — intraprocedural taint propagation over CFGs with
  direct and control-dependent flows, sanitizer kills, and call/return
  summaries.
- `analysis/summary` — content-addressed function summaries, Tarjan SCC
  ordering, incremental recomputation store, and immutable snapshots.
- `analysis/interproc` — bounded interprocedural call-graph solver with
  partitioned solving and cycle termination.
- `analysis/valueflow` — value-flow analysis binding CFG, taint, summary,
  and interprocedural solving.
- `fingerprint` — pure-Go body-fingerprint wire codec (`EncodeSketch`,
  `DecodeSketch`, `EncodeShingles`, `DecodeShingles`, `BandHashes`),
  entity/payload keys (`Key*`, `StatsKey`), `Stats`, and token-level
  MinHash/shingle/LSH math.
- `toml/bounds` — linear-time TOML nesting-depth and key-lookup work guard
  protecting `go-toml/v2` callers against stack overflow and quadratic
  key-scan DoS.
- `pathrule` — shared repository-relative path rules (`FixtureDirPattern`,
  `InFixtureDir`, `IsExcludedYAMLPath`).
- `lineending` — length-preserving classic-Mac bare-CR line-ending
  normalizer (`NormalizeLineEndings`).
- `manifest/composer` — Composer package-name grammar (`ValidPackageName`,
  `ManifestName`) and `FixtureDirPattern` re-export.
- `manifest/maven` — Maven POM project coordinate extraction
  (`ExtractPackageCoordinate`) with `<parent><groupId>` fallback and
  property resolution.
- `manifest/python` — PEP 503 name normalization (`NormalizePEP503Name`),
  `pyproject.toml` owner extraction (`ExtractPyProjectPackageName`), and
  pip requirement specifier sanitization (`StripTrailingPipOptions`,
  `SanitizePipRequirementSpecifier`).
- `packer` — Packer HCL path (`IsHCLPath`) and JSON template document
  (`IsJSONDocument`) detection predicates.
- `terraform/resource` — static Terraform resource service and category
  classifiers (`ClassifyResourceService`, `ClassifyResourceCategory`).

## What stays out

- Tree-sitter grammars, AST leaf walks, `FingerprintBody(ies)`, and
  `Attach*`: stay in `eshu-parser`.
- Full HCL/JSON Packer parsing (`hashicorp/hcl/v2`, `go-cty`): stays in
  `eshu-parser`.
- Terraform provider schema loading (`LoadProviderSchema`,
  `InferIdentityKeys`, `EmbeddedSchemasFS`, `schemas/*.json.gz`): lives in
  the sibling [`terraformschema`](../terraformschema/README.md) module
  (ADR-0004), which replaces Eshu core `internal/terraformschema`.
- Parser registry, content-store policy catalog, and git workspace
  collection: stay in `eshu-parser` / `eshu-collector-git` / Eshu core.
