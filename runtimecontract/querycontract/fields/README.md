# fields

Sparse-fieldset projection shared by the HTTP API (`?fields=a,b.c`) and the MCP
`fields` tool argument.

## Contract

- `Parse` and `FromRequest` reject a path with characters other than letters,
  digits, `_`, `-`, and `.`, an empty segment, more than `MaxDepth` (4)
  segments, more than `MaxFields` (64) paths, or a path longer than 128 bytes.
- `Set.Project` takes a decoded JSON value and returns a copy without mutating
  the input. Rows of each collection key, and of each list inside a `buckets`
  or `*_buckets` object, are projected; every other top-level key stays.
- A response with no such rows, or whose requested roots all name present
  top-level keys and no row field, is projected at the top level while keeping
  pagination, truncation, cursor keys, and empty collections. When nothing
  matches in that mode, the response is returned unchanged.
- Rows keep `page_position`, `source_cache_clipped`, and `docstring_clipped`,
  and `entity_id` on a `rank_walk` page, because the MCP response budget reads
  them.
- A path that matches nothing is omitted silently from each row, with no empty
  `{}` or `[]` left in its place. An empty source list stays, and a partly
  matched list keeps its length.

## Dependencies

Go standard library only. This package is a leaf under `querycontract`.
