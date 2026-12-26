# Collector Result Pagination Helpers

`github.com/eshu-hq/eshu-sdk/collector/paging` provides shared
`collector-sdk/v1alpha3` result pagination for out-of-tree collectors:
canonical fact ordering, payload-inclusive SHA-256 digests, strict versioned
continuation cursors, page-budget enforcement, and `PaginateResult`.

## Compatibility

- Go import path: `github.com/eshu-hq/eshu-sdk/collector/paging`
- Dependencies: Go standard library and
  `github.com/eshu-hq/eshu-sdk/collector` only (zero cycles).
- Byte ceiling parity: `DefaultStdoutLimitBytes` (4 MiB) minus
  `PageEnvelopeHeadroomBytes` (64 KiB) equals `DefaultMaxPageBytes` and matches
  `collector.PageBoundForStdout(DefaultStdoutLimitBytes)`.

## Contracts

- `CanonicalFactOrder`: non-mutating deterministic sort by
  `(Kind, StableKey, wire JSON)`.
- `PageDigest`: payload-inclusive `"sha256:<hex>"` digest over canonical fact
  order (`kind`, `stable_key`, canonical payload JSON). Fails closed if any
  payload fails JSON marshaling.
- `Cursor`, `EncodeCursor`, `DecodeCursor`: base64 RawURL JSON codec pinned to
  `CursorVersion` (`2`). `DecodeCursor` enforces `DisallowUnknownFields`,
  rejects trailing tokens, validates positive `NextPage`/`TotalFacts`,
  non-blank `GenerationID`/`Digest`, and consistent `PageSizes`, and never
  echoes raw cursor bytes in error messages.
- `SplitFactsWithLimit` / `SplitFactsWithBounds`: delegate byte sizing to
  `collector.SplitFacts` while enforcing `MaxPages` (default
  `DefaultMaxResultPages`, returning `ErrPageLimitExceeded`) and optional
  per-page fact counts (`MaxPageFacts`).
- `PaginateResult`: stamps `collector.Result.Page` directly on `collector.Result`,
  enforces page-0 vs resume slicing by `PageSizes`, verifies re-collected
  digests (`ErrDigestMismatch`) and byte ceilings on resume, preserves
  generation metadata across pages, and emits standalone-valid pages under
  `collector.Validator`.
