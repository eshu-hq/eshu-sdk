# wirecontract/httpwire

HTTP wire helpers shared by Eshu's read surfaces (eshu-api, eshu-mcp):

| Symbol | Behavior |
| --- | --- |
| `WriteJSON(w, status, v)` | `Content-Type: application/json; charset=utf-8`, status, then an encoder with HTML escaping off and a trailing newline. |
| `AcceptsEnvelope(r)` | True when `Accept` names `application/eshu.envelope+json`; false for a nil request. |
| `CorrelationID(r)` | Trimmed `X-Correlation-ID`, else trimmed `X-Request-ID`, else 32 random hex characters (nanosecond timestamp if the random read fails). |
| `EnvelopeMIME`, `JSONContentType` | The two constants the helpers use. |

The bytes are core's (`querycontract.WriteJSON`). eshu-api previously used
`json.Marshal`, which escapes `<`, `>`, `&` and writes no trailing newline;
adopting `WriteJSON` changes those bytes, so a satellite's own goldens may need
a refresh when it moves over. `testdata/write_json_golden.json` holds the
canonical bytes this module's tests pin.

Standard library only. Run `GOWORK=off go test -race ./httpwire` from
`wirecontract/`.
