# Contributing to eshu-sdk

Thank you for contributing to `eshu-sdk`. This repository publishes thirteen
independently versioned Go modules (nine GA, three unreleased `v0.1.0` candidates, and the alpha `v0.x` `reducer/` module) that define Eshu's shared collector,
fact-schema, declarative collector-pack, telemetry bootstrap, parser/core, reducer plugin, registry index, declarative rule-pack, Terraform provider schema, API wire, workflow protocol, and shared runtime/query contracts without importing Eshu core internals:

- `apicontract/` (`github.com/eshu-hq/eshu-sdk/apicontract`)
- `collector/` (`github.com/eshu-hq/eshu-sdk/collector`)
- `collectorpack/` (`github.com/eshu-hq/eshu-sdk/collectorpack`)
- `factschema/` (`github.com/eshu-hq/eshu-sdk/factschema`)
- `otel/` (`github.com/eshu-hq/eshu-sdk/otel`)
- `parsercontract/` (`github.com/eshu-hq/eshu-sdk/parsercontract`)
- `reducer/` (`github.com/eshu-hq/eshu-sdk/reducer`, alpha `v0.x`)
- `registry/` (`github.com/eshu-hq/eshu-sdk/registry`)
- `rulepack/` (`github.com/eshu-hq/eshu-sdk/rulepack`)
- `runtimecontract/` (`github.com/eshu-hq/eshu-sdk/runtimecontract`)
- `terraformschema/` (`github.com/eshu-hq/eshu-sdk/terraformschema`)
- `wirecontract/` (`github.com/eshu-hq/eshu-sdk/wirecontract`)
- `workflowv1/` (`github.com/eshu-hq/eshu-sdk/workflowv1`)

For a compact quick-reference version of these rules, see
[docs/contributing/README.md](docs/contributing/README.md).

## Prerequisites

- **Go 1.26.12 or newer** (matches the `go` directive in each module's `go.mod`).
- **golangci-lint v2.12.2** for local `make lint` parity with CI.
- **ripgrep (`rg`)**, **shellcheck**, and **actionlint** for full `make ci` checks.
- **Optional pre-commit hooks:** install `pre-commit` and run
  `./scripts/dev/bootstrap-hooks.sh` to enable local hygiene checks.

## Repository layout and module rules

- Keep `apicontract/`, `collector/`, `collectorpack/`, `factschema/`, `otel/`, `parsercontract/`, `reducer/`, `registry/`, `rulepack/`, `runtimecontract/`, `terraformschema/`, `wirecontract/`, and `workflowv1/` as thirteen
  independent Go modules (`reducer/` is an alpha `v0.x` module). Do not add a root `go.mod`, a `go.work` workspace,
  or imports of `github.com/eshu-hq/eshu/go/internal/...`. Published release
  tags must contain no `replace` directives (when a module requires new sibling
  types in `collector`, `factschema`, or `runtimecontract`, tag those leaf
  modules first and pin them in `go.mod` before tagging the dependent module).
- Always run Go commands with `GOWORK=off` inside each module directory so each
  module proves it builds and passes tests on its own.
- Every new Go source file must include the repository SPDX header:

  ```go
  // SPDX-License-Identifier: MIT
  // Copyright (c) 2025-2026 eshu-hq
  ```

- Keep every tracked file under 500 lines (`make file-cap`).

## Running tests locally

Run focused tests for a single module:

```sh
(cd apicontract    && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd collector      && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd collectorpack  && GOWORK=off CGO_ENABLED=0 go test -count=1 ./... && GOWORK=off go vet ./...)
(cd factschema     && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd otel           && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd parsercontract && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd reducer        && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd registry       && GOWORK=off CGO_ENABLED=0 go test -count=1 ./... && GOWORK=off go vet ./...)
(cd rulepack       && GOWORK=off CGO_ENABLED=0 go test -count=1 ./... && GOWORK=off go vet ./...)
(cd runtimecontract && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd terraformschema && GOWORK=off CGO_ENABLED=0 go test -count=1 ./... && GOWORK=off go vet ./...)
(cd wirecontract   && GOWORK=off go test -count=1 ./... && GOWORK=off go vet ./...)
(cd workflowv1     && GOWORK=off CGO_ENABLED=0 go test -count=1 ./... && GOWORK=off go vet ./...)
```

Run runnable GoDoc examples across all thirteen modules:

```sh
for mod in apicontract collector collectorpack factschema otel parsercontract reducer registry rulepack runtimecontract terraformschema wirecontract workflowv1; do
  (cd "$mod" && GOWORK=off go test -v -run '^Example' ./...)
done
```

To add or refresh a Terraform provider schema bundle, follow
[terraformschema/README.md](terraformschema/README.md#refreshing-bundles):
`scripts/generate_terraform_provider_schema.sh <id>` (needs `terraform` and
`jq`), then `scripts/package_terraform_schemas.sh <id>`. Never hand-edit
`terraformschema/schemas/`.

If you change any payload struct in `factschema`, regenerate the checked-in JSON
Schemas and verify there is no drift:

```sh
(cd factschema && GOWORK=off go generate ./...)
make generate-check
```

## Before opening a pull request

Run the standard pre-push gate:

```sh
make pre-push
```

`make pre-push` runs `build`, `test`, `vet`, `lint`, `tidy-check`,
`generate-check`, `file-cap`, and `git diff --check` across all thirteen modules
with `GOWORK=off`.

For full local parity with CI (including race detection, coverage floors,
`govulncheck`, `shellcheck`, `shape` guards, and `actionlint`), run:

```sh
make ci
```

## Pull request expectations

- **Start bug fixes with a regression test** that fails before your fix and
  passes after it.
- **Keep wire contracts and generated artifacts in sync:** update checked-in
  JSON Schemas, fixture packs, and golden files whenever a payload contract
  changes.
- **Respect canonical ownership of wire shapes:** `wirecontract` mirrors wire
  shapes pinned byte-for-byte against
  [Eshu core](https://github.com/eshu-hq/eshu) (`sdk/go/apicontract`), verified
  by `scripts/ci/test-wirecontract-core-pin.sh`, and `apicontract` freezes
  `EnvelopeMIMEType`. Coordinate wire-shape changes across Eshu core and
  `eshu-sdk` so golden pins stay in sync.
- **Keep PRs focused and well-described:** explain what changed, why it changed,
  and which local verification commands passed.
- **Do not claim release or production acceptance** without the consumer and
  deployment proof described in the
  [compatibility policy](docs/compatibility.md) and
  [release checklist](docs/release.md).

## Security and license

The license is MIT; see [LICENSE](LICENSE). Report security problems
privately through [GitHub Private Vulnerability
Reporting](https://github.com/eshu-hq/eshu/security/advisories/new); see
the [organization security
policy](https://github.com/eshu-hq/.github/blob/main/SECURITY.md). Do
not open a public issue for a vulnerability.
