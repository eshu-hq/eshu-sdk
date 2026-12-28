# wirecontract/resultshape

The MCP `tools/call` result layout: `Dual` (text summary, embedded envelope
resource, `structuredContent`) or `Structured` (text summary and
`structuredContent` only).

- `Parse(raw)` maps an operator setting to a `Mode`; empty selects `Dual`,
  matching is case-insensitive, any other value (including padded text) is an
  error naming the allowed values.
- `OrDual(mode)` folds any value other than `Structured` to `Dual`.
- `WithOverride(ctx, mode)` / `FromContext(ctx)` carry a per-request override.

Hoisted unchanged from eshu-mcp `internal/resultshape`. Standard library only.
Run `GOWORK=off go test -race ./resultshape` from `wirecontract/`.
