# Composer Manifest Contract

Pure-Go Composer package-name validation and `composer.json` owner
extraction shared between `eshu-parser` and Eshu core. Callers import
`parsercontract/pathrule` directly for fixture-directory matching.

## Surface

- `ValidPackageName(name string) bool`
- `ManifestName(content []byte) string`
