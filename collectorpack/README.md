# collectorpack

`github.com/eshu-hq/eshu-sdk/collectorpack` is the standalone Go module for
Eshu's `collector-pack/v1` declarative HTTP collector contract. It holds the
contract itself, the execution engine, and an offline six-cell conformance
suite.

A pack describes how to read one allowlisted HTTPS API and map its records to
typed `factschema` facts. It has no scripts, no user-supplied regex, and no
expression language. Every source, transform, predicate, and bound comes from
a closed set, and every limit has a hard maximum.

## Packages

| Package | Responsibility |
| --- | --- |
| `github.com/eshu-hq/eshu-sdk/collectorpack` | Typed `collector-pack/v1` document. Strict YAML/JSON `Decode`, `Pack.Normalized`, `Pack.Validate`, canonical `sha256:` `Pack.Digest`, hard limits, template helpers, and the embedded `schema/collector-pack.v1.schema.json` (`Schema()`). |
| `github.com/eshu-hq/eshu-sdk/collectorpack/engine` | `Run` executes a pack: SSRF-checked base URL, auth from an injected `EnvLookup` only, degrade before retry, five pagination modes, one-level bounded fan-out, closed transforms, payload schema checks, a secret-leak scan, and deterministic output. `ToCollectorFacts` adapts the result to `collector.Fact`. |
| `github.com/eshu-hq/eshu-sdk/collectorpack/conformance` | Docker-free six-cell suite (`schema-validation`, `positive-emission`, `negative-suppression`, `redaction-and-secret-safety`, `determinism`, `pagination-and-bounds`) that replays recorded HTTP cassettes against a pack corpus or a single pack. |

## Ownership boundary

- Owns: the `collector-pack/v1` schema, strict decoder, canonical digest,
  static validator, execution engine, and offline conformance runner.
- Does not own: the fact kinds and payload schemas (`factschema`), the
  collector SDK runtime and HTTP transport (`collector`), pack discovery,
  scheduling, or the `eshu collector-pack` CLI (Eshu core).

## Dependencies

Depends only on the Go standard library, `gopkg.in/yaml.v3`,
`github.com/eshu-hq/eshu-sdk/collector`, and
`github.com/eshu-hq/eshu-sdk/factschema`. There is no JSON Schema library:
payloads are checked with `collector/conformance.ValidatePayloadSchemas`, and
the pack schema is checked by a small standard-library validator in
`conformance`. Builds with `CGO_ENABLED=0`. `depguard_test.go` rejects every
other Eshu SDK sibling and any third-party import that is not allowlisted.

## Testing

```sh
cd collectorpack && GOWORK=off CGO_ENABLED=0 go test -race -count=1 ./... && GOWORK=off go vet ./...
```
