# Getting started with eshu-sdk

There's no root Go module here. Each of the **thirteen** modules (nine GA, three candidates, plus the alpha `reducer`) builds, tests,
and versions on its own, with its own `go.mod`, changelog, and tags shaped like
`<module>/vX.Y.Z`. All thirteen modules require Go `1.26.12` or newer (check the
`go` line in each `go.mod`).

All new collectors, API clients, and standalone services should import
`github.com/eshu-hq/eshu-sdk/*` rather than legacy in-core
`github.com/eshu-hq/eshu/sdk/go/*` module paths.

## 1. Pick exact GA versions

Start with the [compatibility policy](../compatibility.md). It lists the
published GA tags, prepared candidates, and acceptance states for all thirteen
modules. Pin exact versions in `go.mod` and never use `@latest` as release
evidence.

## 2. Add the modules you need

```sh
go get github.com/eshu-hq/eshu-sdk/collector@v0.6.0
go get github.com/eshu-hq/eshu-sdk/factschema@v0.4.0
go get github.com/eshu-hq/eshu-sdk/parsercontract@v0.1.0
go get github.com/eshu-hq/eshu-sdk/runtimecontract@v0.6.1
go get github.com/eshu-hq/eshu-sdk/terraformschema@v0.1.0
go get github.com/eshu-hq/eshu-sdk/wirecontract@v0.3.1
```

You rarely need all thirteen:

- **Out-of-tree collectors:** `collector` + `factschema` (plus `otel` for
  OpenTelemetry, Prometheus, and structured JSON logging bootstrap).
- **Declarative HTTP collector packs (`collector-pack/v1`):** `collectorpack`
  (prepared `v0.1.0` candidate; pins `collector/v0.6.3` and `factschema/v0.4.0`).
- **Eshu services with live telemetry:** `otel`.
- **Parsers and core reducer/relationships/storage:** `parsercontract`.
- **Declarative correlation rule packs and offline conformance (`eshu`,
  `eshu-cli`, `eshu-registry`):** `rulepack` (prepared `v0.1.0` candidate).
- **Community extension registry index validation (`eshu`, `eshu-cli`,
  `eshu-api`, `eshu-registry`):** `registry` (prepared `v0.1.0` candidate).
- **Terraform provider schema lookups (core relationships, Terraform-state
  collector):** `terraformschema`.
- **Workflow claim/control/report/read protocol (`eshu-workflow` and core):**
  `workflowv1` (`workflowv1/v0.1.1`; see [compatibility policy](../compatibility.md)).
- **Thin API clients / CLIs:** `wirecontract` (including
  `wirecontract/httpwire.EnvelopeMIME`; `apicontract` is deprecated).
- **Standalone API/runtime services:** `runtimecontract` + `wirecontract`.
- **Out-of-tree reducer plugins (alpha `v0.x`, first tag `reducer/v0.1.0`):** `reducer`;
  see [ADR-0009](../decisions/ADR-0009-thirteen-independent-modules.md).

See [Reference](../reference/README.md) for the full thirteen-module table.

## 3. Make a first import

Save a minimal `main.go` using blank imports to confirm every module you added
resolves and compiles cleanly:

```go
package main

import (
	_ "github.com/eshu-hq/eshu-sdk/apicontract"
	_ "github.com/eshu-hq/eshu-sdk/collector"
	_ "github.com/eshu-hq/eshu-sdk/collector/command"
	_ "github.com/eshu-hq/eshu-sdk/factschema"
	_ "github.com/eshu-hq/eshu-sdk/factschema/servicecatalog/v1"
	_ "github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
	_ "github.com/eshu-hq/eshu-sdk/wirecontract"
	_ "github.com/eshu-hq/eshu-sdk/workflowv1"
)

func main() {}
```

Run `GOWORK=off go build ./...`. If that compiles, you're wired up.

## 4. Check the version before you rely on it

Before you depend on a version in a release, recheck its tag and origin through
the public Go proxy, then build a fresh consumer with `GOWORK=off` and no
`replace` directive. That proves the published module works on its own instead
of quietly leaning on a local checkout.

The [provenance note](../provenance.md) and
[migration evidence](../sdk-migration-evidence.md) record historical extraction
lineage and schema comparisons.

## Where to go next

- Building a collector? [Wire up a collector](../guides/wire-up-a-collector.md).
- Decoding facts or API answers? [Decode facts and answers](../guides/decode-facts-and-answers.md).
- Want the mental model first? [Concepts](../concepts/README.md).
