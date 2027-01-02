# Contributing to eshu-sdk

See the root [CONTRIBUTING.md](../../CONTRIBUTING.md) for the complete
contributor guide. This page summarizes the day-to-day commands and module rules.

## Setup

- Go 1.26.12 or newer (matching each module's `go.mod`).
- Work on a named feature branch from an up-to-date `main`.
- Optional: run `./scripts/dev/bootstrap-hooks.sh` to enable local pre-commit
  hygiene hooks.

## Before you push

```sh
make pre-push
```

That builds, tests, vets, and lints all thirteen modules (`apicontract/`,
`collector/`, `collectorpack/`, `factschema/`, `otel/`, `parsercontract/`, `reducer/`,
`registry/`, `rulepack/`, `runtimecontract/`, `terraformschema/`,
`wirecontract/`, and `workflowv1/`), and checks tidy state, generation drift, and the 500-line
file cap — with `GOWORK=off` so each module proves it stands alone. For a
single module, run its `GOWORK=off go test ./... -count=1` and `go vet ./...`.
For `factschema` payload changes, also run `go generate ./...` and inspect
drift with `make generate-check`.

For full CI parity (race detection, coverage floors, `govulncheck`,
`shellcheck`, `shape`, and `actionlint`), run `make ci`.

## Ground rules

- Start bug fixes with a failing regression test; pair new CI/script guards with
  a failing/passing check.
- Keep checked-in schemas, fixtures, and goldens aligned with the public wire
  contract.
- Keep `apicontract/`, `collector/`, `collectorpack/`, `factschema/`, `otel/`, `parsercontract/`, `reducer/`, `registry/`, `rulepack/`, `runtimecontract/`, `terraformschema/`, `wirecontract/`, and `workflowv1/` as
  separate modules. Do not add a root module, workspace, `replace` directive,
  or a dependency on Eshu core internals.
- Regenerate Terraform provider schema bundles only through
  `scripts/generate_terraform_provider_schema.sh` and
  `scripts/package_terraform_schemas.sh`; never hand-edit
  `terraformschema/schemas/`.
- Keep every tracked file under 500 lines (`make file-cap`) and include the MIT
  SPDX header on new Go source files.
- Never claim release or production acceptance without consumer and deployment
  proof. Check the [compatibility policy](../compatibility.md) and the
  [release checklist](../release.md).

## Security and licence

The licence is MIT; see [LICENSE](../../LICENSE). Report security
problems privately through [GitHub Private Vulnerability
Reporting](https://github.com/eshu-hq/eshu/security/advisories/new); see
the [organization security
policy](https://github.com/eshu-hq/.github/blob/main/SECURITY.md). Do
not open a public issue for a vulnerability.
