# Wire up a collector

An out-of-tree collector receives one `collector.Request` JSON document on
`stdin` and writes one `collector.Result` JSON document to `stdout`. It builds
its wire result with `github.com/eshu-hq/eshu-sdk/collector` and encodes typed
fact payloads with `github.com/eshu-hq/eshu-sdk/factschema`. Eshu core reads
the same two modules on its side of the boundary. The flow is illustrated in
[Diagrams](../diagrams/README.md#how-a-call-moves).

## 1. Initialize your module and pin SDK versions

Requires Go `1.26.12` or newer. Pin exact GA module tags (see
[Getting started](../getting-started/README.md)):

```sh
mkdir my-collector && cd my-collector
go mod init example.com/my-collector
go get github.com/eshu-hq/eshu-sdk/collector@v0.2.0
go get github.com/eshu-hq/eshu-sdk/factschema@v0.1.0
```

## 2. Write a minimal stdio collector (`main.go`)

The example below uses `collector/command.Run` to decode a bounded
`collector.Request` from `stdin`, encodes a typed `service_catalog.entity`
payload with `factschema.EncodeServiceCatalogEntity`, validates the result
against `req.Contract` with `collector.NewValidator`, and writes the JSON
`collector.Result` to `stdout`:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/collector/command"
	"github.com/eshu-hq/eshu-sdk/factschema"
	servicecatalogv1 "github.com/eshu-hq/eshu-sdk/factschema/servicecatalog/v1"
)

func main() {
	opts := command.Options{
		SupportedProtocols: []string{
			collector.ProtocolVersionV1Alpha1,
			collector.ProtocolVersionV1Alpha3,
		},
		MaxRequestBytes: 1 << 20, // 1 MiB
		MaxResultBytes:  4 << 20, // 4 MiB
	}
	if err := command.Run(context.Background(), os.Stdin, os.Stdout, collect, opts); err != nil {
		fmt.Fprintf(os.Stderr, "collector failed: %v\n", err)
		os.Exit(1)
	}
}

func collect(ctx context.Context, req collector.Request) (collector.Result, error) {
	if err := ctx.Err(); err != nil {
		return collector.Result{}, err
	}

	observedAt := time.Now().UTC()
	provider := "backstage"
	entityType := "component"
	displayName := "Checkout Service"

	payload, err := factschema.EncodeServiceCatalogEntity(servicecatalogv1.Entity{
		EntityRef:   "component:default/checkout",
		Provider:    &provider,
		EntityType:  &entityType,
		DisplayName: &displayName,
	})
	if err != nil {
		return collector.Result{}, fmt.Errorf("encode entity payload: %w", err)
	}

	stableKey := "service_catalog:backstage:component:default/checkout"
	res := collector.Result{
		ProtocolVersion: req.ProtocolVersion,
		State:           collector.ResultComplete,
		Claim:           req.Claim,
		Generation: collector.Generation{
			ID:         req.Claim.GenerationID,
			ObservedAt: observedAt,
		},
		Facts: []collector.Fact{{
			Kind:             factschema.FactKindServiceCatalogEntity,
			SchemaVersion:    "1.0.0",
			StableKey:        stableKey,
			SourceConfidence: collector.SourceConfidenceObserved,
			ObservedAt:       observedAt,
			SourceRef: collector.SourceRef{
				SourceSystem: req.Claim.SourceSystem,
				ScopeID:      req.Claim.Scope.ID,
				GenerationID: req.Claim.GenerationID,
				FactKey:      stableKey,
				URI:          "backstage://default/component/checkout",
				RecordID:     "component:default/checkout",
			},
			Payload: payload,
		}},
	}

	if _, err := collector.NewValidator(req.Contract).ValidateResult(res); err != nil {
		return collector.Result{}, fmt.Errorf("validate result: %w", err)
	}
	return res, nil
}
```

Build and verify it compiles cleanly:

```sh
go build -o my-collector .
```

## 3. Key rules the host enforces

- **Fail-closed validation:** `collector.NewValidator(req.Contract).ValidateResult(res)`
  rejects undeclared fact kinds, `SourceConfidenceUnknown`, blank stable keys,
  mismatched `SourceRef` scope/generation/fact-key tuples, credential-bearing
  URIs, and unredacted secret-looking payload keys.
- **Redaction markers:** When a source record contains sensitive values (such as
  PII or tokens) that must still correlate deterministically, replace them with
  `collector/marker.String` using a nonzero `marker.Key` and record each field
  in `Fact.Redactions`.
- **Pagination for large results (`collector-sdk/v1alpha3`):** If your fact
  batch can exceed the host's stdout budget, compute the per-page limit with
  `collector.PageBoundForStdout(stdoutLimit)`, measure facts with
  `collector.FactWireBytes`, split with `collector.SplitFacts(facts, bound)`,
  and return `Result.Page` (`More: true`, non-blank `Cursor`, zero-based
  `PageIndex`). The host resumes with `req.Continuation.Cursor`.
- **Generated entrypoints:** Instead of writing `main.go` by hand, you can also
  generate a conforming stdio entrypoint from a manifest using
  `collector/entrypoints` or `collector/cmd/collector-entrypoints-gen`.

## Read next

- [Command behavior](../command.md) — exact request/result swap, byte limits, and deadline handling with a core host.
- [Entrypoint generation](../entrypoints.md) — rendering a stdio command from a provider handler.
- [Conformance grants](../conformance-grants.md) — trusted core fact context for reserved fact kinds.
- [collector README](../../collector/README.md) — the full contract surface, validation rules, and pagination details.
