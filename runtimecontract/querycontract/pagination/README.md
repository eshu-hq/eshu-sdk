# pagination

Canonical `pagination` metadata block (`Metadata`), offset and cursor
constructors, and keyset relationship-edge cursor codec shared across Eshu's
list HTTP APIs.

## Ownership boundary

Owns the wire schema struct, mode/accuracy enum constants, page-math
invariants, continuation-argument normalization, and relationship-edge cursor
serialization. Does not parse HTTP requests, execute database or graph queries,
or mutate legacy top-level pagination fields on individual endpoints.

## Exported surface

- `Mode` (`ModeOffset`, `ModeCursor`) — pagination strategy discriminator.
- `TotalCountAccuracy` (`AccuracyExact`, `AccuracyLowerBound`,
  `AccuracyEstimate`) — accuracy guarantee for `total_count`.
- `Metadata` — canonical JSON pagination metadata payload.
- `Metadata.WithMinTotalCount` — raises `TotalCount` to a known lower-bound
  floor and recomputes `TotalPages` (downgrading `AccuracyExact` to
  `AccuracyLowerBound` if raised).
- `OffsetExact` — constructs offset-mode metadata when the matching total count
  was queried.
- `OffsetLowerBound` — constructs offset-mode metadata when only bounded page
  probing (`limit + 1`) was performed.
- `OffsetPageLowerBound` — constructs offset-mode metadata when `offset` counts
  a different unit than the returned items (fingerprint groups, raw edge rows),
  so `total_count` is `returned` and never adds the offset.
- `CursorExact` — constructs cursor-mode metadata when the matching total count
  was queried.
- `CursorLowerBound` — constructs cursor-mode metadata when only bounded
  keyset probing (`limit + 1`) was performed and `hasMore` implies an extra row
  was observed.
- `CursorLowerBoundScan` — constructs cursor-mode metadata for bounded scans
  where `hasMore` may be true from a scan cap without observing a `(limit+1)`-th
  matching row (`observedMore == false`).
- `RelationshipEdgeCursor`, `EncodeRelationshipEdgeCursor`,
  `DecodeRelationshipEdgeCursor`, and `ErrInvalidRelationshipEdgeCursor` —
  opaque base64url JSON keyset token codec for
  `POST /api/v0/relationships/edges`.

## Dependencies

Go standard library only.

## Invariants

- Never claim `total_count_accuracy: "exact"` when `has_more` is true and no
  authoritative total count was executed.
- Never fabricate `total_count = offset` on past-end offsets or empty grants
  when `returned == 0`; offset constructors omit `next_args` when
  `returned == 0`.
- On a cursor page with no cursor supplied (`hasCursor == false`),
  `current_page` is `1`; when a cursor was supplied (`hasCursor == true`),
  `current_page` is `0`.
- `next_args` is always omitted when `has_more` is false.
