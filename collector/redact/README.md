# Collector Redaction Helpers

`github.com/eshu-hq/eshu-sdk/collector/redact` provides deterministic keyed
redaction markers (`NewKey`, `String`, `Bytes`, `Scalar`), JSON round-trip
marker detection (`IsRedactedValue`), and unkeyed SHA-256 fingerprints
(`Fingerprint`, `FingerprintJoined`) for out-of-tree collectors.

## Compatibility

- Go import path: `github.com/eshu-hq/eshu-sdk/collector/redact`
- Dependencies: Go standard library and
  `github.com/eshu-hq/eshu-sdk/collector/marker` only (never imported by root
  `collector`, `collector/marker`, or `collector/urlredact`).
- Type identity: `redact.Key`, `redact.Value`, and `redact.Prefix` are direct
  aliases of `marker.Key`, `marker.Value`, and `marker.Prefix`.

## Contracts

- `NewKey`, `String`, `Bytes`: direct forwarders to `collector/marker`. Blank
  key material is rejected; blank `reason` or `source` normalizes to
  `"unknown"`.
- `Scalar`: encodes supported scalar types (`nil`, `string`, `[]byte`, `bool`,
  signed/unsigned integers, `float32`/`float64` including `NaN`, `json.Number`,
  and `encoding.TextMarshaler`) into deterministic keyed markers. Unsupported
  composite types (structs, slices, maps) hash a fixed `"unsupported"` sentinel
  instead of serializing raw values.
- `IsRedactedValue`: shape-based recognition of a JSON round-tripped `Value`
  (`map[string]any` carrying `"marker"` with `Prefix`, plus string `"reason"`
  and `"source"`). Bare marker or fingerprint strings return `false` by design.
- `Fingerprint` / `FingerprintJoined`: return `"sha256:<hex>"` or `""` when all
  inputs are blank. `Fingerprint` trims surrounding whitespace;
  `FingerprintJoined` preserves raw part bytes separated by `"\x00"` whenever
  at least one part is non-blank.
