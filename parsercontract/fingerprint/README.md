# Fingerprint Contract

Pure-Go body-fingerprint wire codec, metadata keys, `Stats` aggregation, and
token-level MinHash/shingle/LSH math shared by `eshu-parser` (encoder) and
Eshu core (decoder, content writer, reducer, replay).

## Surface

- Tunables: `SketchRegs`, `ShingleK`, `LSHBands`, `LSHRows`, `MinTokenCount`.
- Metadata and payload keys: `KeyExact`, `KeyRenamed`, `KeySketch`,
  `KeyTokenCount`, `KeyShingles`, `StatsKey`.
- Skip reasons: `ReasonBelowFloor`, `ReasonHasError`, `ReasonNoBody`.
- Types: `Result`, `Stats` (`Record`, `Map`, `StatsFromMap`).
- Wire codecs: `EncodeSketch`, `DecodeSketch`, `EncodeShingles`,
  `DecodeShingles`, `BandHashes`.
- Token-level math: `HashTokens`, `SplitMix64`, `ShingleHash`,
  `RenamedShingles`, `ShingleIDs`, `MinHash`.

Tree-sitter AST walking and `Attach*` stay in `eshu-parser`.
