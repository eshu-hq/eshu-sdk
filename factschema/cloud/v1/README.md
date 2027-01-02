# Cloud Fact Payloads (schema version 1)

This package holds the schema-version-1 typed payload structs for the
provider-neutral `cloud` fact family. Reducers never read
`Envelope.Payload["key"]` directly; they decode through the parent `factschema`
package's kind-keyed seam (for example `factschema.DecodeCloudResource`) and
receive one of these structs, validated.

- Go import path: `github.com/eshu-hq/eshu-sdk/factschema/cloud/v1`
- Module: `github.com/eshu-hq/eshu-sdk/factschema` (no `go/internal` imports)

## Purpose

Five canonical multi-cloud fact kinds decode through this package:

| Fact kind | Struct | Decode function | Polymorphic `Attributes` |
| --- | --- | --- | --- |
| `cloud.resource` | `Resource` | `factschema.DecodeCloudResource` | Yes (`WithoutAttributesRemainder()` supported) |
| `cloud.relationship` | `Relationship` | `factschema.DecodeCloudRelationship` | Yes (`WithoutAttributesRemainder()` supported) |
| `cloud.dns_record` | `DNSRecord` | `factschema.DecodeCloudDNSRecord` | No |
| `cloud.tag_observation` | `TagObservation` | `factschema.DecodeCloudTagObservation` | No |
| `cloud.warning` | `Warning` | `factschema.DecodeCloudWarning` | No (named `attributes` map only) |

## Required vs. optional fields

A field is required exactly when its `json` tag carries no `omitempty` option
(and, by the flat-struct convention, is non-pointer). Required fields match the
cross-cloud identity minimum every cloud collector emits unconditionally:

- `Resource`: `provider`, `account_id`, `resource_id`, `resource_type`.
- `Relationship`: `provider`, `relationship_type`, `source_resource_id`, `target_resource_id`.
- `DNSRecord`: `provider`, `zone_id`, `record_type`. In addition,
  `DecodeCloudDNSRecord` validates that at least one of `record_name` or
  `record_name_fingerprint` is present and non-empty so DNS identity cannot
  collapse on either plaintext or redacted providers.
- `TagObservation`: `provider`, `resource_id`, `resource_type`,
  `tag_value_fingerprints` (required keyed fingerprint map; never raw tag
  values).
- `Warning`: `provider`, `warning_kind`, `outcome`.

## Ownership boundary

This package owns the Go type definitions, JSON tags, and polymorphic JSON
marshaling for these five canonical cloud fact kinds. Decode dispatch,
schema-version routing, required-field validation, and `DNSRecord` identity
validation live in the parent `factschema` package (`decode.go`,
`decode_cloud.go`).
