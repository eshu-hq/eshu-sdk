# collector/stdio

Helpers for stdio collector commands that read one `collector-sdk` request from
stdin and write one result to stdout. They replace the `parseSDKStdio` pieces
that cloudflare, terraform-state, aws-cloud, gcp-cloud, and azure-cloud each
copied.

| Symbol | Purpose |
| --- | --- |
| `DecodeRequest(r, &req)` | One JSON value, unknown fields rejected, trailing value rejected. |
| `DecodeReason(err)` | Closed caller-safe classification of a decode failure (`""`, `malformed JSON`, `field has the wrong type`, `unknown field`, or `trailing JSON value`); follows `%w`/`errors.Join` wrapping and never echoes decoded input. |
| `RequireProtocol(got, allowed...)` | `protocol_version` check. |
| `OptionalString`, `OptionalBool`, `OptionalNumber`, `OptionalStringSlice` | Nested config accessors: absent key selects the default, wrong type fails closed. `OptionalNumber` accepts `float64` and `json.Number` and requires a positive integer. |
| `OptionalLimits(config, LimitField{...}...)` | Apply the optional `limits` block to the collector's own limits struct. |
| `TerminalCause(result)`, `FirstLine(s)` | Bounded failure label for the health line. |

An explicit JSON `null` is a present value of the wrong type and fails closed;
only an absent key selects the default. `OptionalStringSlice` also accepts one
comma-separated string and drops blank items.

`collectStdioPlan` is not here: it is each collector's own collect step. Run
`GOWORK=off go test -race ./stdio` from `collector/`.
