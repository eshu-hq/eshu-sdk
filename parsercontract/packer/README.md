# Packer Detection Predicates

Pure-Go Packer artifact detection predicates shared between `eshu-parser`
and Eshu core relationship extractors (ADR-0003). Full HCL2/JSON parsing
stays in `eshu-parser` so Eshu core never imports `hashicorp/hcl/v2` or
`go-cty`.

## Surface

- `IsHCLPath(path string) bool`: reports whether `path` is a `.pkr.hcl` or
  `.pkrvars.hcl` file.
- `IsJSONDocument(path string, document map[string]any) bool`: reports
  whether a decoded JSON object represents a Packer template without
  colliding with package manifests, lockfiles, TypeScript configs, or
  CloudFormation templates.
