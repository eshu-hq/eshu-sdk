# Cloudflare Fact Payloads Agent Rules

This directory is part of the public `github.com/eshu-hq/eshu-sdk/factschema`
Go module. It holds the schema-version-1 typed payload structs for the eight
`cloudflare` fact kinds (`eshu-hq/eshu#12301`). It must remain independent from
Eshu internals.

## Required Checks

- Read the repository root `AGENTS.md` and the module `AGENTS.md` before edits.
- Do not import `github.com/eshu-hq/eshu/go/internal/...`. Keep the module
  standalone.
- After changing any struct field, run `GOWORK=off go generate ./...` from
  `factschema/` and copy all `schema/cloudflare_*.v1.schema.json` artifacts
  into `fixturepack/schema/` (`TestFixturePackSchemasMatchCanonical` locks the
  two).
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
- Never add secret values, API credentials, raw WAF/edge rule expressions, raw
  HTTP header values, or raw Logpush log payloads to any struct or fixture.
- Removing, renaming, or narrowing a field, or widening the required set, is a
  major bump and requires a conversion shim in the parent decode seam.
- None of the eight structs carry a polymorphic `Attributes` pass-through.
