# collector/scopecursor

Additive host-owned scope cursor wire contract shared across Eshu non-Git
collector satellites.

| Symbol | Purpose |
| --- | --- |
| `HostConfigKey` | Per-claim `Request.Config` key (`host_scope_cursor`) injected by the host. |
| `ExtractFromConfig(config)` | Extracts and strips `host_scope_cursor` without mutating the caller's map; malformed or out-of-bounds state fails open as a miss with a closed invalid reason. |
| `ValidateUpdate(update)` | Enforces every cursor wire bound (`MaxCursorValueBytes`, `MaxETagBytes`, `MaxSerialBytes`, metadata counts and byte caps, RFC 3339 watermark, hold rules). |
| `GuardMatch`, `BackstopDue`, `NewMetadata` | Config-fingerprint and digest-version guard checks plus periodic full-reconcile backstop helpers. |
| `MarshalResult`, `MarshalPagedResult`, `Encode`, `Hold` | Encodes `collector.Result` (single-shot or `v1alpha3` paged) with an optional top-level `"cursor"` object, refusing cursors on retryable/terminal results or intermediate pages. |
| `LogDecisionContext(ctx, logger, decision, reason)` | Emits one Info-level `scope_cursor` diagnostic through a caller-supplied `*slog.Logger` (nil logger is a silent no-op, never `slog.Default`; nil `ctx` becomes `context.Background()`). Only the closed `event`, `cursor_decision`, and non-empty `reason` attributes are logged — never cursor values, ETags, serials, or metadata. |
| `LogDecision` | Deprecated: use `LogDecisionContext`. Emits one bounded structured JSON cursor diagnostic line on stderr with byte-identical legacy output. |

Standard library plus root `github.com/eshu-hq/eshu-sdk/collector` only.
Run `GOWORK=off go test -race ./scopecursor` from `collector/`.
