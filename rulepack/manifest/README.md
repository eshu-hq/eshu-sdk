# rulepack/manifest

`github.com/eshu-hq/eshu-sdk/rulepack/manifest` defines the
`rule-pack-manifest/v1` host-side wiring manifest (`Manifest`, `Entry`,
`Grants`, `EdgeBinding`, `PropertyType`) and its strict YAML decoder
`DecodeManifest`.

## Exported surface

- Constants: `ManifestAPIVersion`, `ManifestFileName`, `MaxManifestBytes`,
  `MaxPackFileBytes`, `MaxManifestPacks`
- Error: `ErrManifest`
- Types: `Manifest`, `Entry`, `Grants`, `EdgeBinding`, `PropertyType`
  (`PropertyTypeString`, `PropertyTypeBool`, `PropertyTypeInt`,
  `PropertyTypeStringList`)
- Functions & methods: `DecodeManifest(data []byte) (Manifest, error)`,
  `(Manifest).Validate() error`, `(PropertyType).Valid() bool`

## Dependencies

Depends only on the Go standard library and `gopkg.in/yaml.v3`.
