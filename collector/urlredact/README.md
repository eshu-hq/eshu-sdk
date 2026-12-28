# collector/urlredact

Shared URL credential redaction for collectors and hosts.

| Symbol | Purpose |
| --- | --- |
| `Query(rawQuery, marker)` | Replace the value of every pair whose name `collector.IsSensitiveKeyName` flags; keep names, order, and separators. |
| `SanitizeURL(raw)` | Strip userinfo, fragments, and sensitive/signed-URL query parameters (failing closed on unparseable or opaque-userinfo strings) for `SourceRef.URI` and logs. |
| `PairSeparators` | The bytes (`?&;`) that end one `key=value` pair. |
| `Authority(value)` / `CarriesUserinfo(value)` | Find userinfo in non-hierarchical URLs such as `svc:PASSWORD@host/path`. |
| `ParseErrorReason(err)` | A `net/url` failure reason that never quotes the input. |
| `DecodedByteAt`, `DecodedEscapeBefore`, `IndexBoundary`, `IndexBoundaryBySpelling`, `Decode`, `BoundaryDepth` | Read a separator through exactly one layer of percent-encoding. |

`CarriesUserinfo` reads userinfo only where `net/url` does, inside an authority:
`svc:/user:PW@h/x` (empty authority) is a path and reports false, as does the purl
`pkg:npm/lodash@4.17.21`. That boundary belongs to Eshu core's rule, so a change
lands in core first and the copies move together.

Hoisted from eshu-cli `internal/urlredact`. The package makes no judgement about
what a value looks like; it only asks the shared name predicate about the left
half of a pair. Run `GOWORK=off go test -race ./urlredact` from `collector/`.
