# Reducer SDK schemas

## Purpose

`schema` embeds the committed JSON Schema artifacts for the gated
`reducer-sdk/v1alpha1` protocol, so a reducer plugin author or a host can read
the exact wire contract without re-deriving it from Go types.

| File | Describes |
| --- | --- |
| `reducer-request-v1alpha1.schema.json` | The request: claim, bounded fact batch, quotas, and declared contract |
| `reducer-sdk-v1alpha1.schema.json` | One NDJSON stream frame: node, edge, and finding intents, status, and terminal |
| `reducer-component-package-v1alpha1.schema.json` | A `ComponentPackage` manifest with `componentType: reducer` |

## Where this fits

The Go types in [`reducer`](../README.md) and [`reducer/stream`](../stream/README.md)
are the source of truth for behavior. These schemas mirror their structure and
bounds. Tests decode every valid fixture through the strict Go decoder and
through the schema, and require that invalid, unknown-field, and raw-query
fixtures fail, and that every Go JSON field name appears in its schema.

## Exported surface

- `Request()`, `SDK()`, `ComponentPackage()` return a copy of the embedded
  schema bytes.

## Boundaries

- Schemas check shape and bounds only. Raw SQL/Cypher text, credential-like
  keys, the declared graph surface, quotas, and idempotency-key uniqueness are
  Go-validator rules.
- The protocol is a gated alpha. A schema here does not admit a reducer in any
  host; a host grant does.

## Change rules

Change a schema and its Go type together. Run `GOWORK=off go test ./...` in the
`reducer` module; the parity tests fail when a field exists on only one side.
