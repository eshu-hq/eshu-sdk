# Diagrams

Every diagram for eshu-sdk lives on this page. Other pages link here
instead of embedding their own copies. The repo [README](../../README.md)
keeps the first diagram only.

## Where the SDK sits

Collectors emit facts shaped by `collector` and `factschema`, the
reducer reads those same shapes, standalone API servers share
query/runtime types via `runtimecontract` and `apicontract`, and API
clients decode answers with `wirecontract` and `apicontract`. You only
get types and validators here, no running services.

```mermaid
flowchart LR
    C["Collector programs<br/>(separate repos)"] -->|"facts, using<br/>collector + factschema"| R["Eshu core reducer"]
    R --> G["Graph and API<br/>(runtimecontract + apicontract)"]
    G -->|"answers, decoded with<br/>wirecontract + apicontract"| CLI["Thin command-line clients"]
    SDK["eshu-sdk (this repo):<br/>apicontract · collector · collectorpack · factschema · otel · parsercontract · reducer (alpha) · registry · rulepack · runtimecontract · terraformschema · wirecontract · workflowv1"] -.->|"shared types only"| C
    SDK -.-> R
    SDK -.-> G
    SDK -.-> CLI
```

Text version: Collector programs send facts (shaped by `collector` +
`factschema`) to the Eshu core reducer. The reducer feeds the graph
and API (which use `runtimecontract` + `apicontract`). Thin clients
decode API answers with `wirecontract` + `apicontract`. This repo
supplies shared types to all sides and runs nothing itself.

## Who imports what

A collector builds its result with `collector` and fills fact payloads
from `factschema`. Core reads the same two modules on its side of the
wire. Standalone API servers import `runtimecontract` and `apicontract`.
A client decodes API answers with `wirecontract` and `apicontract`.

```mermaid
flowchart TB
    subgraph coll["A collector repo"]
        CH["collector handler code"]
    end
    subgraph sdk["eshu-sdk"]
        C["collector<br/>protocol, validators, paging, stream, scopecursor, command"]
        CP["collectorpack<br/>collector-pack/v1 decoder, engine, conformance"]
        F["factschema<br/>Envelope, family/v1 payloads, identity, fixturepack"]
        O["otel<br/>OTel, Prometheus, W3C trace, JSON logging bootstrap"]
        P["parsercontract<br/>analysis, fingerprint, toml/bounds, manifests, classifiers"]
        RD["reducer (alpha)<br/>reducer-sdk/v1alpha1 intents, stream, schemas, conformance"]
        RG["registry<br/>community extension index schema, DecodeIndex, verifier"]
        RP["rulepack<br/>correlation-pack/v1 schema, evaluator, conformance"]
        R["runtimecontract<br/>truth, scope, status, telemetry, exactdeadcode"]
        T["terraformschema<br/>embedded provider schema bundles, multi-major resolver"]
        W["wirecontract (+ deprecated apicontract)<br/>API envelopes, httpwire, codegraph, env registry"]
        WF1["workflowv1<br/>workflow.v1 routes, claims, pacing, fairness"]
    end
    subgraph core["Eshu core"]
        HOST["extension host"]
        RED["reducer"]
        API["API / MCP surface"]
    end
    WF["eshu-workflow<br/>(claim-plane + coordinator)"]
    CLI["Thin client or CLI"]
    CH --> C
    CH --> F
    CH -.-> CP
    CH -.-> O
    HOST --> C
    HOST --> RD
    HOST --> RG
    HOST --> WF1
    WF --> WF1
    RED --> F
    RED --> P
    RED --> RP
    RED --> T
    CH -.->|"Terraform-state collector"| T
    API --> R
    API --> O
    API -.->|"shapes pinned by golden files"| W
    CLI --> W
    CLI --> RG
```

Text version: Collector handler code imports `collector` (including its
`command`, `transport`, `entrypoints`, `marker`, `paging`, `scopecursor`,
`stream`, and `conformance` subpackages), `factschema`, optionally
`collectorpack` for declarative HTTP packs, and optionally `otel`
for telemetry bootstrap. In core, the extension host imports `collector`,
`reducer` (alpha), `registry`, and `workflowv1` (shared with `eshu-workflow`),
and the reducer imports `factschema`, `parsercontract`, `rulepack`, and
`terraformschema` (which the Terraform-state collector also imports for
provider schemas). The API/MCP surface uses `runtimecontract` and `otel`, and
pins its wire shapes to `wirecontract` (which replaces deprecated
`apicontract`). Thin clients and CLIs import `wirecontract` and `registry`.

## How a call moves

The host sends one request and reads one result per call. Validators
run before anything is committed, and big results come back in pages.

```mermaid
sequenceDiagram
    participant H as Core host
    participant Cmd as Collector command
    participant R as Reducer
    H->>Cmd: collector.Request as JSON on stdin
    Cmd->>Cmd: build facts with factschema payloads
    Cmd-->>H: collector.Result as JSON on stdout
    Note over Cmd,H: a big result comes back in pages,<br/>resumed with a cursor (v1alpha3)
    H->>H: validate before anything is committed
    H->>R: accepted fact envelopes
    R->>R: decode each kind into its typed struct
```

Text version: (1) Core host sends `collector.Request` JSON on stdin.
(2) The collector builds facts with `factschema` payloads. (3) It
returns `collector.Result` JSON on stdout, paged with a resume cursor
if large. (4) The host validates before committing. (5) Accepted
envelopes go to the reducer, which decodes each kind into its typed
struct.
