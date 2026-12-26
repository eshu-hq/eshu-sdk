# Terraform Resource Classifier

Pure-Go static Terraform resource and data-source classification shared
between `eshu-parser` (HCL parser) and Eshu core relationship extractors
(ADR-0003).

## Surface

- `ClassifyResourceService(resourceType string) string`
- `ClassifyResourceCategory(resourceType string) string`

Provider schema loading and embedded `schemas/*.json.gz` files stay in Eshu
core `internal/terraformschema`.
