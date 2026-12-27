# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/terraformschema` module
path. It starts an independent version line; there is no prior tag for this
path. Candidate entries describe source changes; tag publication and
production consumer support are separate states.

## [Unreleased]

## [0.1.0] - 2026-12-27

Initial pure-Go, stdlib-only Terraform provider schema module
(eshu-hq/eshu-sdk#168, ADR-0004). Replaces Eshu core
`go/internal/terraformschema` once Eshu adopts it (Wave 1).

- Multi-major bundles: one slimmed `<namespace>.<type>.v<major>.json.gz` per
  provider major under `schemas/`, with an `index.json` manifest recording
  source, major, exact version, SHA-256 and resource/data-source counts.
- 33 bundles for 29 providers: the 21 bundles Eshu core shipped (re-slimmed,
  same versions) plus `hashicorp/aws` v6, `hashicorp/helm` v3,
  `hashicorp/kubernetes` v3, `cloudflare/cloudflare` v4,
  `hashicorp/google-beta` v8, `hashicorp/vault` v5, `datadog/datadog` v4,
  `snowflakedb/snowflake` v2, `okta/okta` v8, `mongodb/mongodbatlas` v2,
  `fastly/fastly` v10 and `confluentinc/confluent` v2.
- `Registry` (`Default`, `LoadEmbedded`, `LoadFromFS`, `LoadFromDir`) with
  strict index, checksum and provider verification, and `Resolve` /
  `ResolveEntity` with exact, union-fallback and not-found modes that never
  borrow a type from a sibling major.
- Sensitive and write-only attributes are kept through slimming, reported as
  `SensitivePaths` / `WriteOnlyPaths` / `IsSensitiveAttribute`, and never
  chosen as identity keys.
- `ParseProviderSource`, `NormalizeProviderSource` (registry hosts, state and
  legacy reference forms, closed alias table for `snowflake-labs/snowflake`
  and `oktadeveloper/okta`) and `ParseMajorVersion`.
- Kept the Eshu per-file contract: `LoadProviderSchema`,
  `LoadProviderSchemaFromFS`, `InferIdentityKeys`, `EmbeddedSchemasFS`,
  `DefaultSchemaDir` (with `ESHU_TERRAFORM_SCHEMA_DIR`).
- `cmd/slimschema` packaging CLI and `scripts/package_terraform_schemas.sh`,
  `scripts/generate_terraform_provider_schema.sh`, and the quarterly
  `refresh-terraform-schemas.yml` workflow.
