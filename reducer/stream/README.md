# Reducer NDJSON Streaming Protocol (`reducer-sdk/v1alpha1`)

`github.com/eshu-hq/eshu-sdk/reducer/stream` implements the line-delimited JSON
wire protocol between a core-owned host and an out-of-tree reducer plugin.

- Go import path: `github.com/eshu-hq/eshu-sdk/reducer/stream`
- Dependencies: the Go standard library and
  `github.com/eshu-hq/eshu-sdk/reducer`.

## Wire framing

A plugin reads one JSON `reducer.Request` from stdin and writes one JSON `Frame`
per line to stdout:

- `type`: `node_intent`, `edge_intent`, `finding_intent`, `status`, or
  `terminal`.
- `seq`: strictly monotonic 1-based integer.
- One payload key that matches `type` (`node_intent`, `edge_intent`,
  `finding_intent`, `status`, or `terminal`); every other payload key is
  omitted.

The stream ends with exactly one `terminal` frame. Its `intent_count` and
`status_count` must equal the frames before it, and both keys are required on
the wire: a terminal payload that omits either one fails `Frame.Validate`,
`Terminal.Validate`, and `Read`, while an explicit `0` is valid. `Emitter` always
writes both. A `retryable` or `terminal` result must carry zero intents.

## Plugin side

`Run` decodes the request (bounded by `RunOptions.MaxRequestBytes`, with
`DisallowUnknownFields` and `UseNumber`), validates it, binds the `Emitter` to
the request quotas and contract, calls the `Handler`, then stamps the exact
counts and writes the terminal frame.

`Emitter` is safe for concurrent use. `Emit` encodes the frame and checks
`MaxFrameBytes` before `reducer.Guard` admits the intent, so an oversize frame
does not use a quota slot.

## Host side

`Read` consumes frames incrementally, one bounded line at a time. It applies
the same `Guard`, checks sequence numbers and terminal counts, and verifies that
the terminal claim equals `ReadOptions.ExpectedClaim`.

## Errors

Errors are typed sentinels (`ErrFrameTooLarge`, `ErrClaimMismatch`, and so on)
and never echo raw frames or payload values.
