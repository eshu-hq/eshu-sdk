# Reference

## Which module does what

| Module | Reach for it when | Typical imports |
| --- | --- | --- |
| `github.com/eshu-hq/eshu-sdk/apicontract` | You need the frozen HTTP API envelope media type constant (`EnvelopeMIMEType`) with zero third-party dependencies | `apicontract` |
| `github.com/eshu-hq/eshu-sdk/collector` | You're writing or hosting an out-of-tree collector and need the request/result records, validators, paging for large results, `transport` HTTP helpers, the `command.Run` stdio runner, or the `entrypoints` generator | `collector`, `collector/transport`, `collector/command` |
| `github.com/eshu-hq/eshu-sdk/collectorpack` | You're decoding, validating, hashing, executing, or running offline six-cell conformance on `collector-pack/v1` declarative HTTP collector packs without Docker or Eshu core | `collectorpack`, `collectorpack/engine`, `collectorpack/conformance` |
| `github.com/eshu-hq/eshu-sdk/factschema` | You produce or decode fact payloads and want a typed struct per fact kind, the shared `Envelope`, checked-in JSON Schemas, stable fact IDs from `identity`, shared fixtures from `fixturepack`, or assertions from `contracttest` | `factschema`, `factschema/aws/v1` and the other `<family>/v1` packages |
| `github.com/eshu-hq/eshu-sdk/otel` | You're building an Eshu service or short-lived `--sdk-stdio` collector and need canonical OpenTelemetry/Prometheus/OTLP bootstrap, global W3C propagation, `otelhttp` helpers, canonical JSON logging, or `ManualReader` to `collector.Result.Telemetry` relay (see [telemetry.md](telemetry.md)) | `otel` |
| `github.com/eshu-hq/eshu-sdk/parsercontract` | You're building `eshu-parser` or Eshu core (reducer, relationships, storage, replay) and need the shared pure-Go analysis engines, fingerprint codec/math, TOML bounds guard, manifest helpers, path/line-ending rules, Packer detection predicates, or Terraform resource classifier without tree-sitter or HCL | `parsercontract/analysis/interproc`, `parsercontract/fingerprint`, `parsercontract/toml/bounds`, `parsercontract/terraform/resource` |
| `github.com/eshu-hq/eshu-sdk/reducer` | You're building an out-of-tree reducer plugin (alpha `v0.x`, first tag `reducer/v0.1.0`) and need the `reducer-sdk/v1alpha1` request, node/edge/finding intents, strict NDJSON stream, JSON Schemas, and offline conformance harness; the host, not the plugin, turns intents into graph writes | `reducer`, `reducer/stream`, `reducer/conformance`, `reducer/schema` |
| `github.com/eshu-hq/eshu-sdk/registry` | You're validating `eshu.dev/community-extension-index/v1alpha1` community collector or rule-pack index entries in Eshu core, `eshu-cli`, `eshu-api`, or `eshu-registry` CI | `registry` |
| `github.com/eshu-hq/eshu-sdk/rulepack` | You're decoding, validating, hashing, evaluating, or running offline six-cell conformance on `correlation-pack/v1` rule packs and `rule-pack-manifest/v1` wiring manifests without Docker or Eshu core | `rulepack`, `rulepack/model`, `rulepack/evaluator`, `rulepack/manifest`, `rulepack/conformance` |
| `github.com/eshu-hq/eshu-sdk/runtimecontract` | You're building a standalone Eshu API/query server and need the shared runtime contracts (truth, scope, status, telemetry names, graph read-side leaf) without any parser, collector, or reducer code | `runtimecontract/truth`, `runtimecontract/scope` |
| `github.com/eshu-hq/eshu-sdk/terraformschema` | You need Terraform provider schemas without Eshu core: which resource and data-source types a provider major defines, their attributes, which are sensitive or write-only, and inferred identity keys, from embedded multi-major bundles | `terraformschema` |
| `github.com/eshu-hq/eshu-sdk/wirecontract` | You're building a thin client that decodes Eshu API answers and needs the envelopes, query profiles, freshness values, the MCP tool-definition shape, or the client env registry | `wirecontract` |
| `github.com/eshu-hq/eshu-sdk/workflowv1` | You're building `eshu-workflow` (`claim-plane`, `workflow-coordinator`), Eshu core, or a `workflow.v1` client and need the 22-route table, claim/control/report/read DTOs, closed status enums, validators, coded error envelopes, pacing decisions, or family fairness scheduler | `workflowv1` |

Each module has its own README with the full surface:
[apicontract](../../apicontract/README.md),
[collector](../../collector/README.md),
[collectorpack](../../collectorpack/README.md),
[factschema](../../factschema/README.md),
[otel](../../otel/README.md),
[parsercontract](../../parsercontract/README.md),
[reducer](../../reducer/README.md) (alpha `v0.x`),
[registry](../../registry/README.md),
[rulepack](../../rulepack/README.md),
[runtimecontract](../../runtimecontract/README.md),
[terraformschema](../../terraformschema/README.md),
[wirecontract](../../wirecontract/README.md), and
[workflowv1](../../workflowv1/README.md).
See [telemetry.md](telemetry.md) for the full `eshu-sdk/otel` reference.

## Requirements and dependencies

| Module | Go | Third-party dependencies |
| --- | --- | --- |
| `apicontract` | 1.26.12+ | none (standard library only) |
| `collector` | 1.26.12+ | `gopkg.in/yaml.v3` |
| `collectorpack` | 1.26.12+ | `github.com/eshu-hq/eshu-sdk/collector`, `github.com/eshu-hq/eshu-sdk/factschema`, `gopkg.in/yaml.v3` (`CGO_ENABLED=0`; enforced by [`collectorpack/depguard_test.go`](../../collectorpack/depguard_test.go) and [`scripts/ci/check-collectorpack-deps.sh`](../../scripts/ci/check-collectorpack-deps.sh)) |
| `factschema` | 1.26.12+ | `github.com/invopop/jsonschema` |
| `otel` | 1.26.12+ | `github.com/eshu-hq/eshu-sdk/collector`, `github.com/eshu-hq/eshu-sdk/runtimecontract`, OpenTelemetry SDK/exporters/`otelhttp`, `github.com/prometheus/client_golang` (enforced by [`otel/depguard_test.go`](../../otel/depguard_test.go) and [`scripts/ci/check-otel-deps.sh`](../../scripts/ci/check-otel-deps.sh)) |
| `parsercontract` | 1.26.12+ | `github.com/pelletier/go-toml/v2` (enforced by [`parsercontract/depguard_test.go`](../../parsercontract/depguard_test.go) and [`scripts/ci/check-parsercontract-deps.sh`](../../scripts/ci/check-parsercontract-deps.sh)) |
| `reducer` | 1.26.12+ | none beyond `github.com/eshu-hq/eshu-sdk/runtimecontract` (only its `truth` package; default-deny for every other sibling, including `rulepack` and `registry`; enforced by [`reducer/depguard_test.go`](../../reducer/depguard_test.go) and [`scripts/ci/check-reducer-deps.sh`](../../scripts/ci/check-reducer-deps.sh)) |
| `registry` | 1.26.12+ | `github.com/eshu-hq/eshu-sdk/factschema` (`docfacts`), `golang.org/x/mod` (`semver`), `gopkg.in/yaml.v3` (`CGO_ENABLED=0`; enforced by [`registry/depguard_test.go`](../../registry/depguard_test.go) and [`scripts/ci/check-registry-deps.sh`](../../scripts/ci/check-registry-deps.sh)) |
| `rulepack` | 1.26.12+ | `github.com/eshu-hq/eshu-sdk/factschema` (`identity`), `gopkg.in/yaml.v3` (`CGO_ENABLED=0`; enforced by [`rulepack/depguard_test.go`](../../rulepack/depguard_test.go) and [`scripts/ci/check-rulepack-deps.sh`](../../scripts/ci/check-rulepack-deps.sh)) |
| `runtimecontract` | 1.26.12+ | `go.opentelemetry.io/otel` and `go.opentelemetry.io/otel/trace` (API only); test-only: `github.com/stretchr/testify` (enforced test-only by [`runtimecontract/depguard_test.go`](../../runtimecontract/depguard_test.go) and [`scripts/ci/check-runtimecontract-deps.sh`](../../scripts/ci/check-runtimecontract-deps.sh)) |
| `terraformschema` | 1.26.12+ | none (standard library only, `CGO_ENABLED=0`; enforced by [`terraformschema/depguard_test.go`](../../terraformschema/depguard_test.go) and [`scripts/ci/check-terraformschema-deps.sh`](../../scripts/ci/check-terraformschema-deps.sh)) |
| `wirecontract` | 1.26.12+ | none (standard library only) |
| `workflowv1` | 1.26.12+ | none (standard library only, `CGO_ENABLED=0`; enforced by [`workflowv1/depguard_test.go`](../../workflowv1/depguard_test.go) and [`scripts/ci/check-workflowv1-deps.sh`](../../scripts/ci/check-workflowv1-deps.sh)) |

Check each module's `go.mod` for the exact requirements. Nothing here
imports Eshu core at build time.

## Configuration

Every module except `otel` reads no environment variables and takes no flags.
`github.com/eshu-hq/eshu-sdk/otel` reads standard OpenTelemetry/W3C environment
variables (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_PROTOCOL`,
`OTEL_EXPORTER_OTLP_INSECURE`, `TRACEPARENT`, `TRACESTATE`); see
[telemetry.md](telemetry.md). The one runnable tool in the tree is the
entrypoint generator, `collector/cmd/collector-entrypoints-gen`, documented in
[its own README](../../collector/cmd/collector-entrypoints-gen/README.md).

## Versioning, as it actually works today

Tags don't move once they're published. A fix ships as the next
version, so if you pin a tag you keep getting exactly that code.

`github.com/eshu-hq/eshu-sdk/*` is the canonical GA SDK for all new
collectors, clients, and standalone services. Legacy
`github.com/eshu-hq/eshu/sdk/go/*` paths remain only as legacy
compatibility and gate inputs in Eshu core; they define distinct Go
types and are not drop-in replacements for the standalone SDK modules,
even where type names match.

Don't copy a "latest version" number out of any README, this one
included. Check the [compatibility policy](../compatibility.md) and the
exact tag instead. To cut a release yourself, follow the
[release checklist](../release.md).
