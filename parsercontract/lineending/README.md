# Line Ending Normalization

Pure-Go, length-preserving bare-CR line-ending normalizer shared between
`eshu-parser` and Eshu core source readers.

## Surface

- `NormalizeLineEndings(source []byte) []byte`: rewrites `\r` to `\n` in a
  fresh copy only when `source` contains no `\n` at all; returns `source`
  untouched (same backing array, zero allocations) for all LF and CRLF files.
