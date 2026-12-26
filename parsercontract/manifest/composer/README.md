# Composer Manifest Contract

Pure-Go Composer package-name validation, `composer.json` owner extraction,
and fixture-directory predicate re-export shared between `eshu-parser` and
Eshu core.

## Surface

- `ValidPackageName(name string) bool`
- `ManifestName(content []byte) string`
- `FixtureDirPattern` (re-export of `parsercontract/pathrule.FixtureDirPattern`)
- `InFixtureDir(relativePath string) bool`
