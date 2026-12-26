# Collector NDJSON Streaming Protocol (`collector-sdk/v1alpha4`)

`github.com/eshu-hq/eshu-sdk/collector/stream` implements the additive
`collector-sdk/v1alpha4` line-delimited JSON (NDJSON) wire protocol for
streaming out-of-tree Eshu collectors.

## Compatibility

- Go import path: `github.com/eshu-hq/eshu-sdk/collector/stream`
- Wire protocol: `collector-sdk/v1alpha4`
- Dependencies: Go standard library and
  `github.com/eshu-hq/eshu-sdk/collector` only.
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
- After the handler returns, `Run` checks cancellation, reconciles and stamps
  the exact emitted `FactCount` and `StatusCount`, validates the `Terminal`
  record, writes the single final `terminal` frame, and closes the emitter so
  no subsequent writes can occur.
- Returned errors use typed sentinel values and safe stage descriptions without
  echoing raw stdin, provider errors, or sensitive payload values.

## Host Side (`Read`)

`Read` consumes NDJSON frames line by line from an `io.Reader` without
buffering the entire stream in memory:

- Reads each line bounded by `ReadOptions.MaxFrameBytes` via `bufio.Reader`
  `ReadSlice('\n')`, so oversized lines fail closed (`ErrFrameTooLarge`)
  without OOMing and valid frames above `bufio.Scanner`'s 64 KiB default are
  read cleanly.
- Decodes each frame strictly (`DisallowUnknownFields`, `UseNumber`), rejects
  trailing JSON tokens on a line, verifies strict 1-based monotonic `seq`,
  and dispatches `onFact` and `onStatus` immediately.
- Enforces exactly one `terminal` frame as the final line: fails closed on EOF
  without terminal (`ErrMissingTerminal`), any trailing bytes after terminal
  (`ErrTrailingFrame`), or any `FactCount`/`StatusCount` mismatch
  (`ErrCountMismatch`).

As with `collector/command.Run`, context cancellation is checked before reads,
callbacks, and terminal emission, but cannot forcibly unblock an arbitrary
`io.Reader`; supervising hosts retain process-level timeouts and supervision.
