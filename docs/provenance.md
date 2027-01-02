# Source provenance

The initial relocation source is Eshu commit
`eb62fa3056f5ed3518bb5aa676bf2e3adc96c1d5`. Later SDK additions are
recorded in the module changelogs; they are not part of that source snapshot.

| Source directory | Destination | Permitted source transformation |
| --- | --- | --- |
| `sdk/go/collector/` | `collector/` | Module and import prefix substitution |
| `sdk/go/factschema/` | `factschema/` | Module/import and contributor-path metadata substitution; test-only splitting and dispatch consolidation |
| `go/internal/collector/sdk/` | `collector/transport/` | Package declaration and documentation changes; three inherited public comments corrected |
| `sdk/go/apicontract/` | `wirecontract/` | Module and package rename `apicontract` to `wirecontract`, error-prefix substitution, doc path updates; envelope/profile/freshness/tool/env bytes unchanged, goldens copied. Port source: core commit `c606960c97` (last apicontract change), verified against checkout `fb4b777757ab`; fallback tag `sdk/go/apicontract/v0.1.0` NOT cut at port time |
| `go/internal/query/querycontract/` (`http.go` envelope media type only) | `apicontract/` | Frozen copy of `EnvelopeMIMEType` only; MIME-constant module, not a port of core `sdk/go/apicontract/` (that port is `wirecontract/` above); stdlib only, no core-internal imports |
| `eshu-mcp` `internal/resultshape/` (itself ported from core `go/internal/mcp/result/shape/shape.go` at `9922b49`) | `wirecontract/resultshape/` | SPDX header and package `doc.go` added; code and tests unchanged |
| core `go/internal/query/querycontract/http.go` (`WriteJSON`, `AcceptsEnvelope`, `EnvelopeMIMEType`) and `DocumentationCorrelationID`, as hand-copied into `eshu-api` `api/auth.go` and `eshu-mcp` `internal/mcpserver/auth.go` | `wirecontract/httpwire/` | New code pinned to core's bytes: encoder with HTML escaping off and a trailing newline (`eshu-api` had used `json.Marshal`); nil-safe `AcceptsEnvelope` and `CorrelationID`; standard library only |
| core `go/internal/urlredact/` `authority.go`, `escape.go`, `query.go`, via `eshu-cli` `internal/urlredact/`; byte-identical to core `4818aa17ee` when hoisted | `collector/urlredact/` | Verbatim code; new `doc.go`, README, examples, and the eshu-cli tests renamed. The free-text scanner (`FreeText`) and its boundary corpora stay in core. Lives in `collector` because `Query` calls `collector.IsSensitiveKeyName`, which `wirecontract` (standard library only) cannot import |
| Collector satellites' `health.go` (loki, pagerduty, aws-cloud, terraform-state, cloudflare), `cmd/collector/seed.go` (loki, pagerduty, jira, package-registry, tempo, kubernetes-live), and `parseSDKStdio` config accessors (cloudflare, terraform-state, aws-cloud, gcp-cloud, azure-cloud) | `collector/health/`, `collector/seed/`, `collector/stdio/` | Consolidated, not copied: the variants differ, so each package fixes one behavior and `collector/CHANGELOG.md` lists the choices (retry method renamed `ObserveRetryAttempt`, `omitzero`, exactly-one-image stamping, null config fails closed) |
| `internal/httpx` forks in `eshu-collector-jira` and `eshu-collector-pagerduty` | `collector/transport/` | Only the hardening `transport` lacked, as opt-in or stricter additions: response cap, `Retry-After` clamp, `http`/`https`-only `ParseBaseURL` with no input echo, `NoRedirectHTTPClient`, `StatusPolicy.TerminalRedirects`. The forks' other code already existed in `transport` |

The initial relocation proof counted 1,076 source files. All 730 non-Go schema and fixture data files were byte identical in the relocation specimen. The original and relocated suites discovered the same 46 collector and 144 factschema Test/Benchmark names. The two original factschema decoder switches bound the same 179 fact-kind and public-decoder pairs; the relocated test map preserves that set. These are pre-publication local proofs, not consumer or deployment evidence.

The existing in-tree implementations remain active until consumer validation
and cutover. The new paths have source prepared for `v0.1.0-rc.1`; at this
preparation, no candidate tag was cut. Check Git tags and the Go proxy for
current availability. They are new module identities, distinct from the
supported original paths at `v0.2.0`; see [compatibility](compatibility.md). Module
READMEs describe inherited contracts and prepared additions. Canonical
admission and graph ownership remain in Eshu.

The transport extraction copies five production Go files and six test files.
The four non-documentation production files and all six tests preserve the
implementation after the package rename. Three public comments now accurately
describe URL credential rejection, the inherited version marker, and caller-owned
TLS reporting; `doc.go` describes the new public helper boundary. The inherited `Version = "v0.1.0"` remains an internal marker, not a
selected module version. No Eshu core import has been redirected.

The public `collector.Request` promotes the existing host request fields without
adding wire fields. Its validator reuses the SDK claim rules. `command.Run` and
the neutral generator are new SDK tooling around that wire boundary; they do
not copy the legacy templates that open core databases or manage leases.
The request schema is a separate artifact; the existing result schema is
unchanged. Provider handlers own configuration decoding and telemetry.

The identity and generic fact-contract helpers record their pinned sources and
later core-adoption requirements in [identity migration](identity-migration.md)
and [contract-test migration](contracttest-migration.md). Temporary overlap does
not permit permanently independent canonical implementations.

The supported old modules resolve through the Go proxy at exact `v0.2.0`
versions. Against that old factschema version, the source baseline has 176 to
179 schemas: three additions, no removals, and four optional nullable field
additions. The [migration evidence](sdk-migration-evidence.md) records the tag
origins, checksums, full schema diff, and reproduction commands. This is a
source comparison, not a qualified core/SDK pair or a deployed result. The
release decision packet will bind any candidate tag to its final reviewed,
merged source commit and green CI; this provenance note does not preselect
that changing commit SHA.

## Runtimecontract port

Ported from Eshu core commit `495ec0002259b803b345587b56195fd5782e33f3`
(`git -C eshu rev-parse HEAD` at port time). Every exported name, JSON
tag, string value, and signature is copied verbatim; the only edits are
import-path rewrites (`github.com/eshu-hq/eshu/go/internal/<path>` to
`github.com/eshu-hq/eshu-sdk/runtimecontract/<path>`), the package
renames noted below, and the file splits the 500-line cap requires.
Core adopts these packages by alias in the AC3 follow-up; the tag is
cut as AC4 between the two changes.

| Source directory (core) | Destination | Permitted source transformation |
| --- | --- | --- |
| `go/internal/truth/` | `runtimecontract/truth/` | Import prefix only |
| `go/internal/graph/edgetype/` | `runtimecontract/graph/edgetype/` | Import prefix only; `coverage_schema_test.go` (core production-Cypher sweep) stays in core, replaced by `registry_completeness_test.go` |
| `go/internal/graph/` (`cypher.go`, `entity.go`, `schema_infra_search_key.go`, constraint label sets from `schema_tables.go`/`schema_id_constraint.go`) | `runtimecontract/graph/` | Read-side leaf only: DDL builder `neo4jInfraSearchKeyIndex` dropped; uid label list copied verbatim, id label list pinned as the literal projection of core's DDL-derived set in `constraint_labels.go`; DDL-side tests stay in core, replaced by set-pinning tests |
| `go/internal/codeprovenance/` | `runtimecontract/codeprovenance/` | Import prefix only |
| `go/internal/governanceaudit/` | `runtimecontract/governanceaudit/` | Import prefix only (bench included; it imports stdlib only) |
| `go/internal/scope/`, `go/internal/scope/selection/`, `go/internal/scope/org/shard/` | `runtimecontract/scope/`, `runtimecontract/scope/selection/`, `runtimecontract/scope/org/shard/` | Import prefix only; `tfstate` scope hash vectors pinned by the ported `tfstate_test.go` |
| `go/internal/buildinfo/`, `go/internal/tfstatewarning/` | `runtimecontract/buildinfo/`, `runtimecontract/tfstatewarning/` | Import prefix only. AC3 note: the release `-ldflags -X` stamp target must move from `github.com/eshu-hq/eshu/go/internal/buildinfo.Version` to the SDK module path in the same core change |
| `go/internal/status/` + `shared`, `queue`, `generation`, `changedsince`, `cloud`, `semantic`, `collector`, `tfstate` and `testdata/` goldens | `runtimecontract/status/` + same subpackages | Import prefix only. Core-only tests stay in core: `runtime_admin_openapi_*_test.go` (core OpenAPI spec files), `http_failure_test.go` (core `testutil/logging` + OTEL SDK tracetest), `status/collector/terminal_failure_writers_test.go` (core collector-writer AST sweep), and the doc-count/extension-host/doc-table test functions in `terminal_failure_*_test.go` (core relative-path doc pins). The 1,292-line `testdata/render_json_golden.json` is split into `render_json_golden.part{1,2,3}.json` for the 500-line file cap; concatenated with no separator they are 36,407 bytes with SHA-256 `4704c3510c246a4c3d777e68eef6bcc815a372c7d108a077f2bad4204b92682b`, byte-identical to core commit `495ec00022` |
| `go/internal/telemetry/contract.go`, `go/internal/telemetry/contract/`, `go/internal/telemetry/logging.go` | `runtimecontract/telemetrycontract/` (+ `observability/`, `thirdparty/`) | Contract leaf only. Package renamed `telemetry`/`contract` to `telemetrycontract`; the `contract/` family files are flattened into the package keeping their `z_`/`zz_`/`zzz_`/`zzzz_` filename prefixes; `contract.go` split into `contract_namespace.go`, `contract_dimensions.go`, `contract_spans.go`, `contract_spans_more.go`, `contract_logkeys.go`, `bootstrap.go` with every constant name/value preserved (verified mechanically by Go AST against core commit `495ec00022`: 629 exported string constants / 630 total in top-level `telemetrycontract`, 664 exported string constants across `telemetrycontract` + `observability` + `thirdparty`, zero missing, zero changed), including the frozen `InstrumentationScopeName = "eshu/go/internal/telemetry"`. `Instruments`, providers, exporters, and registration stay core-owned; registry-slice tests stay with them |
| `go/internal/query/auth/`, `go/internal/query/auth/session/` | `runtimecontract/auth/`, `runtimecontract/auth/session/` | Stdlib-only auth/context, permission-catalog, sign-in policy/audit-append/login admission, MFA recovery, and browser-session cookie/timeout contracts; import prefix rewrite to `runtimecontract/governanceaudit` and `runtimecontract/auth`. Route-policy ledgers (`scoped_routes_*`, browser-session route policy, route-denial signal) and `go/internal/core/auth` DB/keyring wiring stay in core |
| `go/internal/query/querycontract/` (+ `fields/`, `pagination/`, `rowvalue/`) | `runtimecontract/querycontract/` (+ `fields/`, `pagination/`, `rowvalue/`) | Stdlib-only query wire envelopes, truth/freshness/profile vocabularies, capability registry, bounded graph-read error mapping, repository-access authz, collector-list readiness, `GraphQuery`/`ContentStore` read ports, sparse field projection, cursor pagination, and row-value decoding; import prefix rewrite to sibling `runtimecontract/{auth,scope,querycontract/{fields,rowvalue}}`. Core PostgreSQL reader sentinels (`ErrReaderStale`, `ErrReaderUnavailable`, `ErrSnapshotExportUnqualified`, `ReaderRetryAfterSeconds`) and `EnvelopeMIMEType` are re-declared with byte-identical values and pinned by contract tests so this module stays driver- and cross-module-import-free |
| `go/internal/storage/localgraph/exactdeadcode/` (core `a313715285`) | `runtimecontract/exactdeadcode/` | Verbatim stdlib-only port (zero external imports, enforced by `TestExactDeadCodeStdlibOnly`); relative core-repo doc links trimmed from `README.md`. Core deletes its internal copy on adopting `runtimecontract/v0.3.0` |

Explicitly out of this port: `go/internal/graph` schema DDL and
writers, `graph/anchor`, `graph/capture`, `graph/legacy`,
`go/internal/content/artifacts`, `go/internal/recovery`,
`go/internal/query` handlers (outside the `query/auth` and
`query/querycontract` leaves above), `go/internal/core/auth`,
`go/coreserve`, and `go/apilib` (consumers and server internals, not
contract leaves).
Tests added by this port (direct package tests where core covers the
same code through the status root) are named in each file's header
comment.

## Parsercontract port (ADR-0003)

Ported from Eshu core `origin/main` commit `4cf1194e9b`. Every ported
pure-Go contract preserves byte-identical outputs, verified by committed
golden parity tests (`analysis/summary/golden_parity_test.go`,
`analysis/interproc/golden_parity_test.go`,
`fingerprint/golden_parity_test.go`) and committed exhaustive classifier
parity (`terraform/resource/classify_test.go` against
`terraform/resource/testdata/embedded_schema_types_golden.tsv.gz`: all 9,028
distinct resource and data-source types from core `4cf1194e9b`'s embedded
schemas, 0 mismatches). Dependency closure is restricted to the Go standard
library plus `github.com/pelletier/go-toml/v2` (`depguard_test.go` and
`scripts/ci/check-parsercontract-deps.sh`).

| Source directory (core at `4cf1194e9b`) | Destination | Permitted source transformation |
| --- | --- | --- |
| `go/internal/parser/{cfg,taint,summary,interproc,valueflow}/` | `parsercontract/analysis/{cfg,taint,summary,interproc,valueflow}/` | Import prefix rewrite only; added `golden_parity_test.go` in `summary` and `interproc` |
| `go/internal/parser/fingerprint/` (codec, keys, `Stats`, token-level math only) | `parsercontract/fingerprint/` | Excluded tree-sitter AST walking (`collectLeaves`, `FingerprintBody(ies)`, `Attach*`); exported pure token math (`HashTokens`, `SplitMix64`, `ShingleHash`, `RenamedShingles`, `ShingleIDs`, `MinHash`) alongside `Encode*`/`Decode*`/`BandHashes`/`Stats`; added `golden_parity_test.go` |
| `go/internal/parser/shared/toml/nesting/` | `parsercontract/toml/bounds/` | Package renamed `nesting` to `bounds`; all hostile-input tests (`bounds_test`, `check_test`, `generator_test`, `hostile_size_*`, `keywork_oracle_test`, `keywork_test`, `steptracker_test`) ported whole |
| `go/internal/parser/shared/fixture_dir.go`, `go/internal/parser/yaml/ansible/detect.go` (`IsExcludedYAMLPath`) | `parsercontract/pathrule/` | Pure stdlib path predicates only |
| `go/internal/parser/shared/line_endings.go` (`NormalizeLineEndings`) | `parsercontract/lineending/` | Pure `NormalizeLineEndings` + tests and benchmark (`ReadSource` cache stays in core/parser) |
| `go/internal/parser/php/composer/` (`ValidPackageName`, `ManifestName`) | `parsercontract/manifest/composer/` | Pure package-name validation and manifest name extraction (fixture-dir predicates live solely in `parsercontract/pathrule`) |
| `go/internal/parser/maven/` (`ExtractPackageCoordinate` + XML helpers) | `parsercontract/manifest/maven/` | Pure XML coordinate extraction only (`Parse` / runtime evidence stay in `eshu-parser`) |
| `go/internal/parser/pythondep/` (`NormalizePEP503Name`, `ExtractPyProjectPackageName`, `StripTrailingPipOptions`, `SanitizePipRequirementSpecifier`) | `parsercontract/manifest/python/` | Uses `github.com/pelletier/go-toml/v2` + `parsercontract/toml/bounds`; full dependency/lockfile parsers stay in `eshu-parser` |
| `go/internal/parser/packer/detect.go` (`IsHCLPath`, `IsJSONDocument`) | `parsercontract/packer/` | Pure detection predicates only (zero `hashicorp/hcl/v2`, zero `go-cty`) |
| `go/internal/terraformschema/` (`ClassifyResourceCategory`, `ClassifyResourceService`, `terraformResourceServicePart`, `categories.go`, `classify_test.go`) | `parsercontract/terraform/resource/` | Static classifier only; `LoadProviderSchema`, `InferIdentityKeys`, `EmbeddedSchemasFS`, and `schemas/*.json.gz` stay in core `internal/terraformschema` |

## Terraformschema port (ADR-0004)

Ported from Eshu core `origin/main` commit `21406ab79f`. The 21 bundles came
from `go/internal/terraformschema/schemas/`, last changed in `fe5a6a7c5f`.
Each was re-slimmed through `cmd/slimschema` at the same provider version.
The slimmer proved its resource, data-source, sensitive and write-only counts
equal to the source bundle's. The 12 new bundles were generated on
2026-12-27 with Terraform `v1.14.9` from the pins in
`terraformschema/terraform_providers/`. Their versions come from the
resolved lock files. Dependency closure: standard library only
(`depguard_test.go`, `scripts/ci/check-terraformschema-deps.sh`).

| Source (core at `21406ab79f`) | Destination | Permitted source transformation |
| --- | --- | --- |
| `go/internal/terraformschema/schema.go` (`LoadProviderSchema`, `LoadProviderSchemaFromFS`, `ProviderSchemaInfo`, `AttributeSchema`, `InferIdentityKeys`) | `terraformschema/loader.go`, `types.go`, `identity.go`, `convert.go` | Same per-file contract and fields; adds data sources, `Sensitive`/`WriteOnly`/`Contains*` flags, and never picks a redacted identity key |
| `go/internal/terraformschema/embed.go`, `paths.go` | `terraformschema/embed.go`, `paths.go` | Embeds `index.json` too; `ESHU_TERRAFORM_SCHEMA_DIR` override kept |
| `go/internal/terraformschema/{identity,loader,clone_semantics,paths}_test.go` | `terraformschema/{identity,loader,paths,resolve}_test.go` | Identity cases ported verbatim; loader and clone cases rewritten against the new types |
| `go/internal/terraformschema/schemas/<provider>-<version>.json.gz` (21 files) | `terraformschema/schemas/<namespace>.<type>.v<major>.json.gz` | Slimmed (descriptions, optionality, provider config, functions, ephemeral and identity schemas dropped); version moved from the file name to `index.json` |
| `scripts/generate_terraform_provider_schema.sh`, `scripts/package_terraform_schemas.sh`, `terraform_providers/<provider>/versions.tf`, `.github/workflows/refresh-terraform-schemas.yml` | same paths under this repo (`terraform_providers/` moved into `terraformschema/` and keyed by bundle id) | Packaging no longer deletes other versions, checks the lock-file major and provider key, and upserts `index.json`; provider blocks removed from pins |
| new | `terraformschema/source.go`, `version.go`, `registry.go`, `resolve.go`, `query.go`, `internal/bundle/`, `cmd/slimschema/` | Multi-major registry and resolver, provider-source and major-version parsing, bundle codec and packaging CLI |

## Workflowv1 promotion (ADR-0005)

Promoted from `github.com/eshu-hq/eshu-workflow` `origin/main` commit
`7ee248ba2cfc50c67ac5d53e5a0975f2afdb5c0e` (`workflowv1/`) so both Eshu core
and `eshu-workflow` depend on the standalone SDK contract module instead of
core importing `eshu-workflow`. Every exported type, constant, JSON wire tag,
route path, closed/open enum check, validator, pacing/fairness algorithm, and
unit test is ported verbatim. Dependency closure: standard library only,
`CGO_ENABLED=0` (`boundary_test.go`, `depguard_test.go`,
`scripts/ci/check-workflowv1-deps.sh`).

| Source (`eshu-workflow` at `7ee248ba2c`) | Destination | Permitted source transformation |
| --- | --- | --- |
| `workflowv1/{claim,commit,control,defaults,errors,fairness,http,identities,pacing,quota,read,report,types,validate,version}.go` | `workflowv1/` (same filenames) | Byte-identical verbatim port, except `claim.go` (`ClaimMutation.Validate`) enforces the documented `^[a-z0-9_]{1,128}$` rule on non-empty `FailureOperation` |
| `workflowv1/*_test.go` (19 test files, including `boundary_test.go`) | `workflowv1/` (same filenames) | Byte-identical verbatim port, plus `FailureOperation` validation cases in `claim_validate_test.go` |
| `workflowv1/doc.go` | `workflowv1/doc.go` | Expanded package comment naming all four route planes (`claim`, `control`, `report`, `read`) and the SDK stdlib-only dependency guard |
| new | `workflowv1/{go.mod,.golangci.yml,README.md,CHANGELOG.md,depguard_test.go,example_test.go}`, `scripts/ci/{check-workflowv1-deps.sh,test-workflowv1-depguard.sh}` | Standalone module metadata, lint configuration, runnable GoDoc example, and seeded RED/GREEN dependency guard |

## Rulepack and registry extractions (`eshu-hq/eshu#13810`)

Extracted from Eshu core (`go/internal/correlation/{model,pack,pack/evaluator}`,
`go/internal/reducer/rulepack/manifest.go`,
`go/tools/internal/conformance/runner/correlation_dsl*.go`,
`go/internal/collector/discovery/component/`, and
`go/internal/workflow/component/rule_pack.go`) so Eshu core, `eshu-cli`,
`eshu-api`, and `eshu-registry` CI share one `correlation-pack/v1` and
community extension registry contract with zero Eshu core or Docker
dependencies.

| Source (core) | Destination | Permitted source transformation |
| --- | --- | --- |
| `go/internal/correlation/model/` | `rulepack/model/` | Import prefix rewrite only; added field-level validation tests |
| `go/internal/correlation/pack/` (excluding `bundled/` core YAML packs) | `rulepack/` | Package renamed `pack` to `rulepack`; `validate.go` split into `validate.go` and `validate_rules.go` for the 500-line file cap; representative `testdata/` YAML fixtures kept test-only (not embedded) |
| `go/internal/correlation/pack/evaluator/` | `rulepack/evaluator/` | Switched `facts/encode.StableID` to `factschema/identity.StableID`; split `evaluate_test.go` into `evaluate_test.go`, `evaluate_ties_test.go`, and `evaluate_bounds_test.go` for the 500-line file cap |
| `go/internal/reducer/rulepack/manifest.go` | `rulepack/manifest/` | Package renamed `rulepack` to `manifest`; added `PropertyType.Valid()` and `Manifest.Validate()` structural helpers and JSON tags alongside YAML tags |
| `go/tools/internal/conformance/runner/correlation_dsl*.go` (excluding `correlation_dsl_writers.go`, `correlation_dsl_first_party.go`, `correlation_dsl_bundled_aws.go`) | `rulepack/conformance/` | Extracted pure six-cell Docker-free suite with exported `Options`, `Shard`, `Corpus`, `Report`, `CellResult`, `Cells`, `Run`, `ReadCorpus`, and optional `RetractionHook` so core keeps Cypher-writer verification layered on top |
| `go/internal/collector/discovery/component/{verify,rule_pack,publication}.go` + `go/internal/workflow/component/rule_pack.go` (`PublisherNamespaceGranted`) | `registry/` | Package renamed `component` to `registry`; parameterized core-owned fact-kind reservation via `Options.ReservedFactKinds`; switched `facts.ValidateSourceConfidence` to `factschema/docfacts.ValidSourceConfidence`; exported strict `DecodeIndex` and `ValidatePublisherNamespace` |

## Collectorpack module (`eshu-hq/eshu#13849`)

`collectorpack/` is a new standalone module for the `collector-pack/v1`
declarative HTTP collector contract. It is not a relocation of an existing
`eshu-sdk` directory. The module pins published `collector/v0.6.3` and
`factschema/v0.4.0`, ships its own dependency guard, and joins the thirteen
independent modules recorded in
[ADR-0009](decisions/ADR-0009-thirteen-independent-modules.md).
