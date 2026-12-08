# Cloud Security Finding Payloads Agent Rules

This directory is part of the public `github.com/eshu-hq/eshu-sdk/factschema`
Go module. It defines the schema-version-1 typed payload structs and closed
enum constants for `cloud_security_finding` (`eshu-hq/eshu-sdk#118`,
`eshu-hq/eshu#12404`). It must remain independent from Eshu internals.

## Required Checks

- Read the repository root `AGENTS.md`, the module `AGENTS.md`, and `README.md`
  before edits.
- Do not import `github.com/eshu-hq/eshu/go/internal/...`. Keep the module
  standalone.
- After changing any struct field, run `GOWORK=off go generate ./...` from
  `factschema/`, copy `schema/cloud_security_finding.v1.schema.json` to
  `fixturepack/schema/cloud_security_finding.v1.schema.json`, and keep
  `fixturepack/payloads/cloud_security_finding.{valid,invalid}.json` aligned.
- Run `GOWORK=off go test ./... -count=1` and
  `GOWORK=off go test -race ./... -count=1` from `factschema/`, format with
  `gofumpt`, check file caps (`bash scripts/dev/check-file-cap.sh`), and run
  `git diff --check` from the repo root.

## Contract Rules

- Flat structs only: never use embedded/anonymous struct fields.
- A field is required exactly when its `json` tag carries no `omitempty`;
  required fields are non-pointer scalars, optional scalars are pointers with
  `omitempty`, and optional slices carry `omitempty`. Never add required
  slices or maps.
- Required string fields (`provider`, `source_service`, `account_id`, `region`,
  `finding_id`, `dedup_key`, `finding_type`, `severity_label`, `record_state`)
  are validated non-blank by `factschema.DecodeCloudSecurityFinding`; any
  blank value, invalid enum, negative `event_count`, out-of-range
  `severity_score`, or invalid RFC3339 timestamp must fail closed with
  `ClassificationInputInvalid`.
- Do not add JSON Schema numeric-bound keywords (`minimum`, `maximum`) or
  `pattern` because `collector/conformance.CompileSchema` rejects unsupported
  JSON Schema keywords; enforce numeric bounds in the Go decoder.
- Never add secret keys, tokens, passwords, credentials, or raw request/response
  payload fields to `CloudSecurityFinding`, `ActionSummary`, `ActorSummary`, or
  `AffectedResource`.
- Removing, renaming, narrowing, or changing `dedup_key` semantics is a major
  schema bump requiring a decode shim in `../../decode_securityfinding.go`.
- This family carries no polymorphic `Attributes map[string]any` pass-through.
