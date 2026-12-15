# Cloud Security Finding Payloads Agent Rules

This directory is part of the public `github.com/eshu-hq/eshu-sdk/factschema`
Go module. It defines the schema-version-1 typed payload structs and closed
enum constants for `cloud_security_finding`,
`cloud_resource_vulnerability_posture`, `cloud_trusted_advisor_check`, and
`cloud_trusted_advisor_resource` (`eshu-hq/eshu-sdk#118`, `eshu-hq/eshu#12404`,
`eshu-hq/eshu-sdk#123`, `eshu-hq/eshu#12453`, `eshu-hq/eshu-sdk#133`). It must remain independent from
Eshu internals.

## Required Checks

- Read the repository root `AGENTS.md`, the module `AGENTS.md`, and `README.md`
  before edits.
- Do not import `github.com/eshu-hq/eshu/go/internal/...`. Keep the module
  standalone.
- After changing any struct field, run `GOWORK=off go generate ./...` from
  `factschema/`, copy all updated `schema/cloud_*.v1.schema.json` artifacts to
  `fixturepack/schema/`, and keep `fixturepack/payloads/cloud_*.{valid,invalid}.json`
  aligned.
- Run `GOWORK=off go test ./... -count=1` and
  `GOWORK=off go test -race ./... -count=1` from `factschema/`, format with
  `gofumpt`, check file caps (`bash scripts/dev/check-file-cap.sh`), and run
  `git diff --check` from the repo root.

## Contract Rules

- Flat structs only: never use embedded/anonymous struct fields.
- A field is required exactly when its `json` tag carries no `omitempty`;
  required fields are non-pointer scalars, optional scalars are pointers with
  `omitempty`, and optional slices/maps carry `omitempty`. Never add required
  slices or maps.
- All four kinds are strict v1 contracts: blank required strings, invalid closed
  enums, negative counts, out-of-range scores (`severity_score` in `[0, 100]`,
  `epss_score` in `[0, 1]`), and invalid RFC3339 timestamps must fail closed
  with `ClassificationInputInvalid`.
- Do not add JSON Schema numeric-bound keywords (`minimum`, `maximum`) or
  `pattern` because `collector/conformance.CompileSchema` rejects unsupported
  JSON Schema keywords; enforce numeric bounds in the Go decoders.
- Never add secret keys, tokens, passwords, credentials, or raw request/response
  payload fields to any struct in this package.
- Removing, renaming, narrowing, or changing `dedup_key` semantics is a major
  schema bump requiring a decode shim in the parent `factschema` decoders.
- This family carries no polymorphic `Attributes map[string]any` pass-through.
