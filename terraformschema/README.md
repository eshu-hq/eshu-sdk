# Terraform Schema Module

This module publishes packaged Terraform provider schemas and the resolver
that reads them: which resource and data-source types a provider major
defines, their attributes and nested blocks, which attributes are sensitive
or write-only, and which attributes identify a resource
([ADR-0004](../docs/decisions/ADR-0004-seven-independent-ga-modules.md)).

It depends only on the Go standard library and builds with `CGO_ENABLED=0`.
The dependency guard ([`depguard_test.go`](depguard_test.go) and
[`scripts/ci/check-terraformschema-deps.sh`](../scripts/ci/check-terraformschema-deps.sh))
forbids Eshu core, sibling `eshu-sdk` modules, tree-sitter, `hashicorp/hcl`,
`go-cty`, storage drivers, and every third-party package.

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/terraformschema`
- Tag prefix: `terraformschema/vX.Y.Z`
- Latest published tag: `terraformschema/v0.1.0` (see
  [CHANGELOG.md](CHANGELOG.md) and
  [docs/compatibility.md](../docs/compatibility.md))

## Bundles

`schemas/` holds one slimmed bundle per provider major, named
`<namespace>.<type>.v<major>.json.gz` (for example `hashicorp.aws.v6.json.gz`
and `hashicorp.google-beta.v8.json.gz`), and `index.json`, one line per bundle
sorted by `(source, major)`:

```json
{"file":"hashicorp.aws.v6.json.gz","source":"hashicorp/aws","major":6,"version":"6.75.0","sha256":"…","resource_count":1775,"data_source_count":690}
```

Slimming keeps `format_version` and, per resource and data source, each
block's attributes (`type`, `nested_type`, `sensitive`, `write_only`) and
nested `block_types` (`nesting_mode`, `block`). Descriptions, optionality,
deprecation, provider configuration, functions, ephemeral resources and
resource identity schemas are dropped. The slimmer fails if the resource,
data-source, sensitive or write-only counts change.

Unit tests cap each bundle at 1.5 MiB compressed and 16 MiB decompressed, and
all bundles together at 6.0 MiB compressed. They also prove that every bundle
is the slimmer's fixed point. Gzip output is deterministic for one Go
toolchain but can change between Go releases, so
`scripts/package_terraform_schemas.sh` always builds with the toolchain that
`go.mod` names. Under that toolchain, which CI uses, the tests also check
that each bundle's bytes equal a fresh encoding. Under other toolchains they
skip that check and log the skip. The index SHA-256 pins the committed bytes.

## Resolution

```go
reg, err := terraformschema.Default()
res, err := reg.Resolve("registry.terraform.io/hashicorp/aws", 6, "aws_db_instance")
// res.Mode == terraformschema.ResolutionExact
// res.SensitivePaths, res.WriteOnlyPaths, res.IdentityKeys
```

| Request | Result |
| --- | --- |
| `majorVersion < 0` | `ErrInvalidMajorVersion` |
| named provider not bundled | `ResolutionNotFound`, `NotFoundProviderNotBundled` |
| bundled major, type present | `ResolutionExact` from that major only |
| bundled major, type absent | `ResolutionNotFound`, `NotFoundTypeAbsentInRequestedMajor` (no sibling borrowing) |
| major `0` or an unbundled major | `ResolutionUnionFallback` over every bundled major holding the type |
| empty source | first provider in sorted source order holding the type, as a union |
| no bundled major holds the type | `ResolutionNotFound`, `NotFoundTypeNotInProvider` |

A union keeps every attribute and block from any major, ORs the sensitive and
write-only flags, and keeps the highest major's type and nesting mode. It
sets `TypeConflict` when majors disagree. Identity keys come from the highest
major first, then new keys from lower majors. Keys that any major marks as
redacted are dropped.

Provider sources accept `<type>`, `<namespace>/<type>`,
`<hostname>/<namespace>/<type>`, `provider["<source>"][.<alias>]` and
`provider.<type>[.<alias>]`. The Terraform and OpenTofu public registries
share canonical keys. A bare type resolves to `hashicorp/<type>` when that is
bundled, otherwise to the one bundled namespace with that type, and
otherwise fails with `ErrAmbiguousProviderSource`. A closed alias table maps
`snowflake-labs/snowflake` to `snowflakedb/snowflake` and `oktadeveloper/okta`
to `okta/okta`, and the result records `AliasedFrom`.

`LoadFromFS` is strict when `index.json` exists. Every bundle must be listed,
and its SHA-256, provider key and counts must match its entry. Without an
index, as in an operator `ESHU_TERRAFORM_SCHEMA_DIR` of legacy
`<provider>-<version>.json.gz` files, every `*.json` and `*.json.gz` file is
loaded and the major is read from the file name. Either way a corrupt
document, an empty `provider_schemas`, or a duplicate `(source, major)` fails
the load.

## Refreshing bundles

`terraform_providers/<namespace>.<type>.v<major>/versions.tf` pins one
provider major with `~> <major>.0`. To add or refresh a bundle:

```sh
scripts/generate_terraform_provider_schema.sh hashicorp.aws.v6   # needs terraform + jq
scripts/package_terraform_schemas.sh hashicorp.aws.v6
cd terraformschema && GOWORK=off CGO_ENABLED=0 go test ./... -count=1
```

Generation runs `terraform init` in a temp directory and writes the raw
schema and lock file to the gitignored `terraformschema/schemas_raw/`.
Packaging refuses a locked version whose major differs from the id. It also
refuses a raw schema that holds any provider other than `<namespace>/<type>`.
It writes only that bundle and its `index.json` entry, and it never deletes
sibling majors or other providers. `.github/workflows/refresh-terraform-schemas.yml`
runs this quarterly and opens a PR.

## What stays out

- Static resource service and category classification:
  `github.com/eshu-hq/eshu-sdk/parsercontract/terraform/resource`.
- HCL parsing and Terraform state collection: `eshu-parser` and
  `eshu-collector-terraform-state`.
