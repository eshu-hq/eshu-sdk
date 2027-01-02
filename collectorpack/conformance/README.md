# collectorpack/conformance

`github.com/eshu-hq/eshu-sdk/collectorpack/conformance` runs the Docker-free
six-cell conformance suite for `collector-pack/v1` packs. Every HTTP
exchange replays from a recorded cassette, so the suite never opens a network
connection.

1. `schema-validation`: each valid pack passes the published JSON Schema,
   strict decode, validation, and a stable digest that survives JSON
   re-encoding. Each mapping kind must have a `factschema` payload schema.
   Each invalid pack must fail decode.
2. `positive-emission`: each positive case emits exactly the expected count
   per fact kind. Payloads are re-validated against the SDK share-safe key
   rules and `factschema`. Every mapping of every valid pack must emit in at
   least one positive case that runs that same pack: counts are tracked per
   resolved pack path and fact kind, so one pack cannot satisfy another pack
   that declares the same kind. Two mappings within the same pack that share
   one fact kind cannot be distinguished from `Envelope` alone, so either
   mapping emitting satisfies both.
3. `negative-suppression`: each negative case must assert suppression through
   a zero count, a suppressed minimum, a forbidden key, or an expected
   warning, and then satisfy it.
4. `redaction-and-secret-safety`: every case reruns with a unique canary per
   declared auth variable. Credentials may only be read from declared names
   and may only travel in headers, and no canary may appear in facts,
   warnings, cursors, or errors. Embedded probes check that a leaked secret
   fails closed, that a missing secret sends no request, and that PII and URL
   credentials are scrubbed.
5. `determinism`: every case runs three times: a baseline, an identical
   replay, and a replay with every response object's keys reversed. All three
   must produce byte-identical canonical JSON.
6. `pagination-and-bounds`: 13 embedded probes cover all five pagination
   modes, cursor and link loop detection, cross-origin links, `max_pages`,
   `max_facts`, `max_response_bytes`, unsafe fan-out path IDs, and the fan-out
   deadline cutoff. Each corpus case must also stay within `max_facts` and
   send exactly the requests the engine reports.

## Inputs

- Corpus mode: `Options{CorpusDir: "testdata"}` reads `corpus.yaml`, which
  lists `valid_packs`, `invalid_packs`, `positive` cases, and `negative`
  cases. Paths resolve relative to the corpus directory; absolute pack or
  cassette paths are rejected. Pass
  `Options.Corpus` with `CorpusRoot` to supply an in-memory corpus.
- Single-pack mode: `Options{PackPath: p, FixturesPath: f}` runs one pack.
  When `FixturesPath` is empty, fixtures are discovered in this order:
  `<pack>.fixtures.yaml`, `<stem>.fixtures.yaml`,
  `<stem>.fixtures/fixtures.yaml`, and then `fixtures.yaml` beside the pack.
  When the fixtures list no `invalid_packs`, six mutations of the target pack
  are used.
- Cassette: `base_url`, `config`, `env`, `now`, `window_start`, `window_end`,
  `deadline_seconds`, `scope_cursor`, and `exchanges`. Each exchange has
  `method`, `path`, `query`, `body_contains`, `status`, `headers`, and
  `body`. The query string is URL-encoded and compared as a multiset.

## Exported surface

- Cell constants: `CellSchemaValidation`, `CellPositiveEmission`,
  `CellNegativeSuppression`, `CellRedactionAndSecretSafety`,
  `CellDeterminism`, `CellPaginationAndBounds`, and `SuiteName`
  (`collector-pack`).
- Runner: `Run(ctx, Options) (Report, error)`, `Cells(Shard) []string`,
  `ParseShard(string) (Shard, error)`, and
  `ReadCorpus(path string) (Corpus, error)`.
- Types: `Options`, `Shard`, `SuiteStatus`, `CellResult`, `Report`,
  `Corpus`, `Case`, `Cassette`, and `Exchange`.

## Test corpus

`testdata/` holds two offline packs that emit real `factschema` kinds:

- `packs/pagerduty.yaml` emits `incident_routing.observed_pagerduty_service`
  and `_integration` facts. It uses offset pagination, a team lookup cache, a
  `scope_cursor` watermark, fan-out to per-service integrations, and degrade
  rules.
- `packs/loki.yaml` emits `observability.source_instance`, `observed_rule`,
  and `observed_log_signal` facts. It uses bearer auth with a tenant header,
  YAML rule bodies, an unwind of map entries, a success envelope, and
  nanosecond time-window templates.

## Dependencies

This package depends only on `collectorpack`, `collectorpack/engine`,
`collector`, `collector/conformance`, `factschema`, `gopkg.in/yaml.v3`, and
the Go standard library. It has no Docker, database, or network dependencies.
