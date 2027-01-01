# Collector NDJSON Streaming Protocol (`collector-sdk/v1alpha4`)

`github.com/eshu-hq/eshu-sdk/collector/stream` implements the additive
`collector-sdk/v1alpha4` line-delimited JSON (NDJSON) wire protocol for
streaming out-of-tree Eshu collectors.

## Compatibility and Admission Boundary

- Go import path: `github.com/eshu-hq/eshu-sdk/collector/stream`
- Wire protocol: `collector-sdk/v1alpha4`
- Dependencies: Go standard library and
  `github.com/eshu-hq/eshu-sdk/collector` only.
- Admission boundary: `collector-sdk/v1alpha4` is admitted on the streaming
  `collector/stream` surface (along with `collector.Request.Validate`,
  `collector.Validator.NewStreamValidator`, the `collector/conformance`
  manifest and fixture validator, and the committed
  `schema/collector-sdk-v1alpha4.schema.json` frame schema and
  `schema/collector-request-v1alpha4.schema.json` request schema).
  `collector/command`, `collector/entrypoints`, and the published
  `v1alpha1`–`v1alpha3` JSON schemas remain scoped to single-shot/paged
  `v1alpha1`–`v1alpha3`.
- Backward compatibility: `collector-sdk/v1alpha1`, `collector-sdk/v1alpha2`,
  and `collector-sdk/v1alpha3` single-shot and paged contracts are unchanged.
  Continuation cursors (`Request.Continuation`) remain strictly `v1alpha3`-only
  and are rejected fail-closed on `v1alpha4`.

## Wire Framing

A `v1alpha4` collector reads one JSON `collector.Request` from stdin and writes
NDJSON lines to stdout. Each line is one JSON `Frame` object:

- `type`: `"fact"`, `"status"`, or `"terminal"`.
- `seq`: strictly monotonic 1-based integer sequence number (`1, 2, ...`).
- `fact`: required iff `type == "fact"`; omitted otherwise.
- `status`: required iff `type == "status"`; omitted otherwise.
- `terminal`: required iff `type == "terminal"`; omitted otherwise.

The stream must end with exactly one `terminal` frame whose `fact_count` and
`status_count` match the exact number of preceding `fact` and `status` frames.
Result-state status requirements match `collector.Validator`:

- `retryable` requires at least one `failure` status and every `failure` status
  must carry `retry_after_seconds > 0`; no facts may be emitted.
- `terminal` requires at least one `failure` status; no facts may be emitted.
- `partial` requires at least one `warning` status or a status with
  `partial: true`.
- `unchanged` permits no facts.

`Terminal.Metadata` is optional, bounded by `MaxTerminalMetadataBytes` (and by
the per-frame byte budget), and validated through
`collector.ValidateShareSafeKeys` so sensitive-looking keys fail closed.

## Satellite Side (`Run` and `Emitter`)

`Run` mirrors `collector/command.Run` for streaming collectors:

- Reads one JSON `collector.Request` up to `RunOptions.MaxRequestBytes` with
  `DisallowUnknownFields` and `UseNumber`.
- Validates request structure, requires `collector-sdk/v1alpha4`, checks that
  `Claim.Deadline` is in the future, and derives the handler context deadline
  from the earlier of the parent context and claim deadline.
- Passes a mutex-protected `*Emitter` to `Handler` so concurrent worker
  goroutines can stream `EmitFact` and `EmitStatus` lines safely. Each write
  enforces `MaxFrameBytes` (including the trailing newline) and flushes
  immediately when the underlying writer implements `Flush() error`.
- After the handler returns, `Run` checks cancellation, verifies that
  `Terminal.Claim` matches `Request.Claim` (`ErrClaimMismatch`), reconciles
  and stamps the exact emitted `FactCount` and `StatusCount`, validates the
  `Terminal` record and state-to-status rules, writes the single final
  `terminal` frame, and closes the emitter so no subsequent writes can occur.
- Returned errors use typed sentinel values and safe stage descriptions without
  echoing raw stdin, untrusted frame/status labels, provider errors, or
  sensitive payload values.

## Host Side (`Read` and `collector.StreamValidator`)

`Read` consumes NDJSON frames line by line from an `io.Reader` without
buffering the entire stream in memory:

- Reads each line bounded by `ReadOptions.MaxFrameBytes` via `bufio.Reader`
  `ReadSlice('\n')`, so oversized lines fail closed (`ErrFrameTooLarge`)
  without OOMing and valid frames above `bufio.Scanner`'s 64 KiB default are
  read cleanly.
- Decodes each frame strictly (`DisallowUnknownFields`, `UseNumber`), rejects
  trailing JSON tokens on a line, verifies strict 1-based monotonic `seq`,
  and dispatches `onFact` and `onStatus` immediately.
- Enforces `ReadOptions.ExpectedClaim` (`ErrClaimMismatch`) when set,
  result-state status rules, exact `FactCount`/`StatusCount` agreement
  (`ErrCountMismatch`), and exactly one `terminal` frame as the final line
  (`ErrMissingTerminal` on premature EOF, `ErrTrailingFrame` on trailing data).
- **EOF after terminal:** because `Read` verifies EOF after the closing
  terminal frame, a child process that keeps stdout open after writing its
  terminal frame will block `Read` until stdout closes or the process exits.

Hosts pair `Read` with `collector.Validator.NewStreamValidator(claim)` to run
the full `collector.Validator` fact, `source_ref`, redaction, duplicate-key,
and status checks incrementally without buffering facts in memory:

```go
sv, err := collector.NewValidator(contract).NewStreamValidator(req.Claim)
if err != nil {
    return err
}
term, err := stream.Read(ctx, stdout, stream.ReadOptions{
    MaxFrameBytes: stream.DefaultMaxFrameBytes,
    ExpectedClaim: &req.Claim,
}, sv.ValidateFact, sv.ValidateStatus)
if err != nil {
    return err
}
report, err := sv.Finalize(term.State, term.Generation)
```

As with `collector/command.Run`, context cancellation is checked before reads,
callbacks, and terminal emission, but cannot forcibly unblock an arbitrary
`io.Reader`; supervising hosts retain process-level timeouts and supervision.
