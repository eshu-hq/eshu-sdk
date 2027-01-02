# Architecture

## Who imports what

A collector builds its result with `collector` and fills fact payloads
from `factschema`. A declarative HTTP collector pack uses `collectorpack`
for the `collector-pack/v1` document, engine, and offline conformance
suite. Core reads the same modules on its side of the wire. `eshu-parser` and Eshu core (reducer, relationships, storage, replay)
share pure-Go analysis engines, fingerprint codecs, TOML bounds, manifest
helpers, path/line-ending rules, Packer detection predicates, and Terraform
resource classification through `parsercontract` without pulling
tree-sitter or HCL into core. Core relationship extraction and the
Terraform-state collector resolve provider schemas (types, sensitive and
write-only attributes, identity keys) per provider major through
`terraformschema`, which embeds the bundles and depends only on the standard
library. A client never touches those: it decodes API
answers with `wirecontract`, which core doesn't import at all. A standalone
API server shares the query/runtime contract types (truth, scope, status,
telemetry names, the graph read-side leaf) through `runtimecontract`, whose
dependency guard keeps every parser, collector, reducer, and storage
package out of its closure. `eshu-workflow` (`claim-plane` and
`workflow-coordinator`) and Eshu core share the stdlib-only `workflow.v1`
HTTP/JSON protocol contract through `workflowv1`, so core never imports the
`eshu-workflow` service module.

The full picture, with a text version, is in
[Diagrams: Who imports what](../diagrams/README.md#who-imports-what).

## How a call moves

The host sends one request and reads one result per call, and the SDK
validators run before the host commits anything. If a result won't fit
one bounded stdout write, it splits into pages that the host resumes
until it has the lot. The reducer then decodes each envelope into the
typed struct for that fact kind.

See [Diagrams: How a call moves](../diagrams/README.md#how-a-call-moves).

## Boundaries

- **No core import.** Nothing here imports Eshu core at build time.
  That separation is the whole point of the repo, and
  [AGENTS.md](../../AGENTS.md) states it as a rule.
- **Thirteen independent modules (nine GA, three candidates, one alpha).** No root module, no workspace, no
  `replace` directives. Each module proves it stands alone with
  `GOWORK=off` (see [Contributing](../contributing/README.md)).
- **Core keeps the authority.** Admission, grants, graph writes,
  queues, and durable state stay in core. This repo holds shapes and
  validators only.
- **Consumers.** Collector repos, the core reducer, and thin API
  clients. Which exact version each consumer has accepted is recorded
  in the [compatibility policy](../compatibility.md), because it
  changes per candidate.

## Running things

There's nothing to deploy. The one runnable tool is the entrypoint
generator, `collector/cmd/collector-entrypoints-gen`, with
[its own README](../../collector/cmd/collector-entrypoints-gen/README.md).
