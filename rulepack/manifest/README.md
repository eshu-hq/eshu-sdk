# rulepack/manifest

`github.com/eshu-hq/eshu-sdk/rulepack/manifest` defines the
`rule-pack-manifest/v1` host-side wiring manifest (`Manifest`, `Entry`,
`Grants`, `EdgeBinding`, `PropertyType`) and its strict YAML decoder
`DecodeManifest`.

## Exported surface

- Constants: `ManifestAPIVersion`, `ManifestFileName`, `MaxManifestBytes`,
  `MaxPackFileBytes`, `MaxManifestPacks`
- Error: `ErrManifest`
- Types: `Manifest`, `Entry`, `Grants`, `EdgeBinding`, `DeltaRetraction`,
  `PropertyType` (`PropertyTypeString`, `PropertyTypeBool`, `PropertyTypeInt`,
  `PropertyTypeStringList`)
- `delta_retraction` modes: `DeltaRetractionRepoPathFenced`
  (`repo_path_fenced`), `DeltaRetractionCandidatePathsWholeRepo`
  (`candidate_paths_whole_repo`)
- Functions & methods: `DecodeManifest(data []byte) (Manifest, error)`,
  `(Manifest).Validate() error`, `(PropertyType).Valid() bool`,
  `(EdgeBinding).SourceIdentityKeys() []string`,
  `(EdgeBinding).TargetIdentityKeys() []string`

## Entry and edge-binding fields

| Field | Meaning | `Validate` checks |
| --- | --- | --- |
| `edges.<type>.source_key` / `source_keys` | Single or composite source identity keys. | Exactly one is set; no blank or duplicate composite entries. |
| `edges.<type>.target_key` / `target_keys` | Single or composite target identity keys. | Exactly one is set; no blank or duplicate composite entries. |
| `edges.<type>.preserve_foreign_target_owner` | Fence edge writes on the target node's owner. | Target label is in `grants.node_labels`. |
| `adopt_legacy_owner` | Adopt pre-migration writes with the same `evidence_source` and no `rule_pack`. | Host policy (embedded packs only). |
| `adopt_unowned_stub_labels` | Labels whose unowned stubs may be adopted. | Requires `adopt_legacy_owner: true`; no blank entries. Eligible labels are host policy. |
| `require_edge_endpoints` | Fail closed as retryable when an edge endpoint is not committed yet. | Host checks the pack has an edge output. |
| `delta_retraction` | Repository-scoped delta-aware retraction. | Known mode; `repo_path_fenced` needs `repo_property` and `path_property` and forbids `candidate_paths`; `candidate_paths_whole_repo` needs non-blank `candidate_paths` and forbids both properties. |

## Dependencies

Depends only on the Go standard library and `gopkg.in/yaml.v3`.
