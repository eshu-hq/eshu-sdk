# Concepts

This repo is a set of agreements, not a program. Thirteen Go modules pin
down the shapes, telemetry setup, and pure-Go contracts that collectors,
`eshu-parser`, `eshu-workflow`, `eshu-cli`, `eshu-registry`, the Eshu core
reducer, standalone API servers, and thin API clients swap with each other.
Each side imports the contracts it needs and nobody has to import Eshu core
to get them.

## The thirteen modules

**`apicontract` freezes the HTTP API envelope media type (`EnvelopeMIMEType`).**
It is deprecated for new callers in favor of `wirecontract/httpwire.EnvelopeMIME`
(the media type string remains frozen so existing imports keep working). It has
zero third-party dependencies (standard library only).

**`collector` is the deal between an out-of-tree collector and its host.**
It defines the request and result records, the validators that fail
closed with typed validation errors, and the paging helpers
(`PageBoundForStdout`, `FactWireBytes`, `SplitFacts`) that size every
page against the host's bound. Around that core sit `transport` for HTTP
work, `command` for running one bounded request over stdio, `entrypoints`
for generating a collector command from a manifest, `health`, `seed`,
`stdio`, `urlredact`, `marker`, `redact` (HMAC markers, scalar redaction,
and SHA-256 fingerprints), `paging` (`v1alpha3` paged emission, canonical
ordering, digests, and versioned cursors), and `conformance`.

**`collectorpack` is the declarative `collector-pack/v1` HTTP collector
contract** (ADR-0009). It holds the typed pack document, strict YAML/JSON
decoder, canonical digest, static validator, execution engine, embedded JSON
Schema, and a Docker-free six-cell conformance suite. A pack describes how
to read one allowlisted HTTPS API and map records to typed `factschema`
facts. Its dependency guard allows only `collector` (exact path or
`collector/` subpackage), `factschema`, and `gopkg.in/yaml.v3`.

**`factschema` is the collector-to-reducer payload contract** (Contract
System v1). It carries the shared `Envelope`, shared `identity` and
`packageidentity` normalizers, and one typed struct per fact kind under
`<family>/v1`. A missing required field is a classified decode error
naming the field, never a silent zero.

**`otel` is the OpenTelemetry, Prometheus, W3C trace propagation, and
structured JSON logging bootstrap module** for Eshu services and short-lived
`--sdk-stdio` collectors (ADR-0006). Keeping the OpenTelemetry SDK, OTLP
exporters, `otelhttp`, and `prometheus/client_golang` in `otel` lets services
and collectors opt into live telemetry without adding exporter dependencies
to contract-only consumers. Its dependency guard allows only `otel`,
`collector`, and `runtimecontract` within `eshu-sdk`.

**`parsercontract` is the pure-Go parser/core shared contract** (ADR-0003).
It holds the pure-Go analysis engines (`cfg`, `taint`, `summary`,
`interproc`, `valueflow`), body-fingerprint wire codec and token-level math,
the TOML bounds guard (`toml/bounds`), shared path and line-ending rules
(`pathrule`, `lineending`), manifest helpers (`manifest/composer`,
`manifest/maven`, `manifest/python`), Packer detection predicates (`packer`),
and static Terraform resource classifiers (`terraform/resource`). Its
dependency guard keeps tree-sitter, CGO, and `hashicorp/hcl/v2` out of Eshu
core closures; only stdlib and `github.com/pelletier/go-toml/v2` are allowed.

**`registry` is the community extension registry index contract.**
It owns the `eshu.dev/community-extension-index/v1alpha1` schema, strict YAML
decoding (`DecodeIndex`), publisher namespace checking
(`PublisherNamespaceGranted`), and offline metadata verification
(`Validate`/`ValidateWithOptions`) shared by Eshu core, `eshu-cli`,
`eshu-api`, and `eshu-registry` CI. Index membership is discovery-only and
never grants runtime trust.

**`rulepack` is the declarative `correlation-pack/v1` rule-pack contract.**
It provides the typed pack schema, strict YAML/JSON decoder, validator,
canonical SHA-256 digest, candidate state model (`rulepack/model`), pure
deterministic evaluator (`rulepack/evaluator`), host wiring manifest decoder
(`rulepack/manifest`), and Docker-free six-cell conformance suite
(`rulepack/conformance`). Bundled core YAML packs and Cypher graph writers
stay in Eshu core.

**`runtimecontract` is the zero-parser shared runtime/query contract:**
truth and scope lifecycles, the graph edge-type registry and read-side
graph leaf, operator status report shapes, governance audit events, and
the frozen telemetry vocabulary, ported byte-for-byte from Eshu core so a
standalone API server never links a parser, collector, reducer, or
storage package. Its dependency guard proves that closure in CI.

**`terraformschema` is the packaged Terraform provider schema contract**
(ADR-0004). It embeds one slimmed bundle per provider major
(`<namespace>.<type>.v<major>.json.gz`) with an `index.json` manifest of
versions and checksums. It resolves a resource or data-source type for a
provider source and major: an exact major answer, an explicit union across
majors, or a typed not-found reason. A requested major never borrows types
from a sibling major. It reports sensitive and write-only attribute paths and
infers identity keys that are never secret. It is stdlib-only and CGO-free.

**`wirecontract` is a byte-pinned copy of the client-facing API shapes:**
response, truth, and error envelopes, query profiles, freshness values,
the MCP tool-definition shape, and the client environment registry.
Golden files pin every JSON field to core bytes.

**`workflowv1` is the versioned `workflow.v1` protocol contract** (ADR-0005),
promoted from `eshu-workflow/workflowv1` so both Eshu core and
`eshu-workflow` (`claim-plane` and `workflow-coordinator`) import one leaf
SDK module rather than core importing the `eshu-workflow` service module. It
defines the 21 `POST /workflow.v1/<Operation>` routes across the claim,
control, report, and read planes, closed/open workflow vocabularies,
request/response validators, coded protocol error envelopes, commit payload
size bounds, pure hysteresis claim-pacing decisions, and deterministic
weighted round-robin family fairness scheduling. It is stdlib-only and
CGO-free.

**`reducer` is the alpha `v0.x` contract for out-of-tree reducer
plugins** (`reducer-sdk/v1alpha1`, ADR-0008). A plugin receives a bounded
request (claim, facts, quotas, and a declared graph surface) and answers with
typed node, edge, and finding intents over a strict NDJSON stream. It never
sends SQL or Cypher, every intent carries idempotency and retraction keys, and
the host decides what to write. The module also ships committed JSON Schemas and
an offline conformance harness. It depends only on the standard library and
`runtimecontract/truth`.

## Where each contract stops

Don't use these modules to reach into core behavior. Admission, grants,
graph writes, queues, and durable state stay in core on purpose. The
package comment in `wirecontract/doc.go` lists exactly what's left out
of `wirecontract` and why; [Conformance grants](../conformance-grants.md)
explains the one trusted-context seam in `collector`.

## The story in one paragraph

A collector emits facts shaped by `collector` and `factschema`; the
reducer reads those same shapes and turns them into a queryable graph;
standalone API servers share runtime/query contracts through
`runtimecontract` and `wirecontract/httpwire`; and API clients decode
answers with `wirecontract` (with `apicontract` retained only as a
deprecated compatibility alias). You only get types and validators here
— no running code, no service. The diagrams are in
[Diagrams](../diagrams/README.md).
