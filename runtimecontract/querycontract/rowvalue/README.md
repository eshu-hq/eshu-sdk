# rowvalue

Type-asserting accessors for untyped driver result rows (`map[string]any`).

## Why it exists

Graph and SQL drivers return rows as `map[string]any`. Without a shared
accessor, every read path writes its own type switch and disagrees about what a
missing or mistyped column means. These five helpers settle that contract once:

| Helper | Returns on missing key, nil, or wrong type |
| --- | --- |
| `StringVal` | `""` — except a non-string *present* value, rendered with `%v` |
| `BoolVal` | `false` |
| `IntVal` | `0` — accepts `int64`, `int`, `float64` |
| `StringSliceVal` | `nil` — accepts `[]string` and `[]any`, skipping non-string elements |
| `FloatVal` | `0` — accepts `float64`, `float32`, `int`, `int64` |

The asymmetry in `StringVal` is deliberate: a driver returning a number where a
string was expected still carries the value the caller asked for, so rendering
it with `%v` is more useful than discarding it.

## Degrade the field, not the request

Every helper is total: no error return, no panic. A graph read that lost one
column degrades that field rather than failing the whole response. Callers that
need to distinguish "absent" from "zero" check the map key directly.

## Dependencies

Go standard library only. This package is a leaf under `querycontract` and
imports no other runtimecontract or query package.
