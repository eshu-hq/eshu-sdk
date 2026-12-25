# Getting started with eshu-sdk

There's no root Go module here. Each of the **five** modules builds, tests,
and versions on its own, with its own `go.mod`, changelog, and tags shaped like
`<module>/vX.Y.Z`. All five modules require Go `1.26.12` or newer (check the
`go` line in each `go.mod`).

All new collectors, API clients, and standalone services should import
`github.com/eshu-hq/eshu-sdk/*` rather than legacy in-core
`github.com/eshu-hq/eshu/sdk/go/*` module paths.

## 1. Pick exact GA versions

Start with the [compatibility policy](../compatibility.md). It lists the
published GA tags and acceptance states for all five modules. Pin exact
versions in `go.mod` and never use `@latest` as release evidence.

## 2. Add the modules you need

```sh
go get github.com/eshu-hq/eshu-sdk/apicontract@v0.1.0
go get github.com/eshu-hq/eshu-sdk/collector@v0.2.0
go get github.com/eshu-hq/eshu-sdk/factschema@v0.1.0
go get github.com/eshu-hq/eshu-sdk/runtimecontract@v0.1.0
go get github.com/eshu-hq/eshu-sdk/wirecontract@v0.1.0
```

You rarely need all five:

- **Out-of-tree collectors:** `collector` + `factschema`.
- **Thin API clients / CLIs:** `wirecontract` (plus `apicontract` if you check
  `EnvelopeMIMEType`).
- **Standalone API/runtime services:** `runtimecontract` + `wirecontract` +
  `apicontract`.

See [Reference](../reference/README.md) for the full five-module table.

## 3. Make a first import

```go
import (
    "github.com/eshu-hq/eshu-sdk/apicontract"
    "github.com/eshu-hq/eshu-sdk/collector"
    "github.com/eshu-hq/eshu-sdk/collector/command"
    "github.com/eshu-hq/eshu-sdk/factschema"
    servicecatalogv1 "github.com/eshu-hq/eshu-sdk/factschema/servicecatalog/v1"
    "github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
    "github.com/eshu-hq/eshu-sdk/wirecontract"
)
```

Build it. If that compiles, you're wired up.

## 4. Check the version before you rely on it

Before you depend on a version in a release, recheck its tag and origin through
the public Go proxy, then build a fresh consumer with `GOWORK=off` and no
`replace` directive. That proves the published module works on its own instead
of quietly leaning on a local checkout.

The [provenance note](../provenance.md) and [evidence notes](../evidence)
record historical extraction lineage and consumer proofs.

## Where to go next

- Building a collector? [Wire up a collector](../guides/wire-up-a-collector.md).
- Decoding facts or API answers? [Decode facts and answers](../guides/decode-facts-and-answers.md).
- Want the mental model first? [Concepts](../concepts/README.md).
