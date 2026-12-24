# collector/urlredact

Shared URL credential redaction for collectors and hosts.

| Symbol | Purpose |
| --- | --- |
| `Query(rawQuery, marker)` | Replace the value of every pair whose name `collector.IsSensitiveKeyName` flags; keep names, order, and separators. |
| `PairSeparators` | The bytes (`?&;`) that end one `key=value` pair. |
| `Authority(value)` / `CarriesUserinfo(value)` | Find userinfo in non-hierarchical URLs such as `svc:PASSWORD@host/path`. |
| `ParseErrorReason(err)` | A `net/url` failure reason that never quotes the input. |
| `DecodedByteAt`, `DecodedEscapeBefore`, `IndexBoundary`, `IndexBoundaryBySpelling`, `Decode`, `BoundaryDepth` | Read a separator through exactly one layer of percent-encoding. |

Hoisted from eshu-cli `internal/urlredact`. The package makes no judgement about
what a value looks like; it only asks the shared name predicate about the left
half of a pair. Run `GOWORK=off go test -race ./urlredact` from `collector/`.
