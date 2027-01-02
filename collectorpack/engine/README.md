# collectorpack/engine

`github.com/eshu-hq/eshu-sdk/collectorpack/engine` executes one validated
`collector-pack/v1` pack against one allowlisted HTTPS API and returns
canonical `factschema.Envelope` facts.

## Exported surface

- `Run(ctx, RunOptions) (RunResult, error)`: the only entry point.
- `ToCollectorFacts(envelopes, sourceSystem) []collector.Fact`: adapts the
  result to the `collector` SDK fact shape. `SourceRef.FactKey` is the stable
  key.
- Types: `RunOptions`, `RunResult`, `Warning`, `Stats`.
- Sentinels: `ErrMaxFactsExceeded`, `ErrMaxPagesExceeded`, `ErrMissingSecret`,
  `ErrMissingConfig`, `ErrSecretLeak`, `ErrUnsafePathID`, `ErrCrossOriginLink`,
  `ErrEnvelopeError`, `ErrInvalidResponse`, `ErrInvalidPayload`,
  `ErrInvalidOptions`. Pack validation failures wrap `collectorpack.ErrInvalid`;
  oversized bodies wrap `transport.ErrResponseTooLarge`; unexpected statuses
  are `transport.HTTPError`.

## Safety contract

- `RunOptions.EnvLookup` is the only way to read credentials. If it is nil,
  every lookup is denied. The engine never calls `os.LookupEnv`.
- `RunOptions.BaseURL` must pass `transport.NewSSRFPolicy(allowed_hosts)`. It
  must not carry a query or fragment. Callers should send requests through
  `transport.NewSafeHTTPClient` so redirects and dial targets are checked too.
- Fan-out path values must match `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`. Other
  values are skipped without sending a request and reported once as
  `unsafe_path_id`.
- `next_link` pagination follows only links with the same scheme, host, and
  port as the base URL and no userinfo. Any other link stops the sequence and
  raises `cross_origin_link`.
- Emitted payloads must pass `collector.ValidateShareSafeKeys`,
  `collector.ValidateFactPayload`, and their `factschema` JSON Schema. The
  whole result is then scanned for the raw, JSON-escaped, and query-escaped
  forms of every non-empty secret read through `EnvLookup` during the run,
  including an env-sourced `tenant_header` value. There is no minimum
  length. A hit returns `ErrSecretLeak`. Error messages are redacted the
  same way.
- Every response body, including oversized, error, and degraded bodies, is
  drained up to 1 MiB before it is closed, so connections can be reused
  without reading an unbounded body.
- Any error returns an empty `RunResult`.

## Execution rules

- Plain endpoints run first, in declared order. Fan-out endpoints run after
  them, so a fan-out parent's items and every `lookup_cache` exist before they
  are needed.
- Degrade rules are checked before retries. A status with a degrade rule
  stops that pagination sequence, keeps the pages already read, and raises
  the rule's warning. It is never retried. Other 429 and 5xx statuses, and
  transient transport errors, are retried up to `max_retries`. The delay is
  `Retry-After` clamped to `max_retry_after_seconds`, or exponential backoff
  under the same cap.
- `max_pages` applies to each pagination sequence: one plain endpoint, or one
  fan-out task. Reaching it adds a `max_pages_reached` warning rather than
  failing. Exceeding `max_response_bytes` or `max_facts` fails the run.
- `offset` pagination advances by the number of items actually received.
- A repeated cursor or next link raises `duplicate_cursor_loop` and stops.
- A templated query value that expands to `""`, such as an unset window start
  or cursor, is left out of the URL.
- Fan-out concurrency `0` means `limits.max_fanout_concurrency`. Dispatch
  stops once `deadline_ratio` (default `0.80`) of the time to
  `RunOptions.Deadline` has passed, and raises `deadline_cutoff`. Results are
  combined in source-value order. The fan-out parameter is added to each child
  item when the item has no key of that name.
- `scope_cursor` folds item values into `RunResult.NextCursor`. It starts from
  `RunOptions.ScopeCursor`, and the `max_*` strategies never move it backward.
- Facts sort by (kind, stable key, payload JSON). For a repeated (kind, stable
  key), the first fact in that order is kept and the rest count as suppressed.
  Warnings are sorted and deduplicated.

## Dependencies

`collectorpack`, `collector`, `collector/transport`, `collector/conformance`,
`collector/redact`, `collector/urlredact`, `factschema`,
`factschema/identity`, `gopkg.in/yaml.v3`, and the Go standard library.

## Testing

```sh
cd collectorpack && GOWORK=off CGO_ENABLED=0 go test -race -count=1 ./engine/...
```
