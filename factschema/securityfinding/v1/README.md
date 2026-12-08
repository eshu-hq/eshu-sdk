# Cloud Security Finding Payloads (schema version 1)

This package holds the schema-version-1 typed payload structs for the
provider-neutral `cloud_security_finding` fact kind (`eshu-hq/eshu-sdk#118`,
`eshu-hq/eshu#12404`). Collectors and reducer/query consumers meet here through
`factschema.DecodeCloudSecurityFinding` and `factschema.EncodeCloudSecurityFinding`.

- Go import path: `github.com/eshu-hq/eshu-sdk/factschema/securityfinding/v1`
- Module: `github.com/eshu-hq/eshu-sdk/factschema` (no `go/internal` imports)

## Fact kind

| Fact kind | Struct | Decode function | Schema version |
| --- | --- | --- | --- |
| `cloud_security_finding` | `CloudSecurityFinding` | `factschema.DecodeCloudSecurityFinding` | `1.0.0` |

## Required vs. optional fields and strict decode validation

Field presence follows Contract System v1 §3.1: non-pointer fields without
`omitempty` are schema-required, while optional fields are pointers or slices
with `omitempty` so absent stays distinct from observed zero or `false`.

Because `cloud_security_finding` is a net-new v1 contract with no legacy
pre-typing raw-map consumers, `factschema.DecodeCloudSecurityFinding` enforces
strict validation on top of presence checks and returns a classified
`input_invalid` `*DecodeError` on any violation:

- **Required non-empty strings**: `provider`, `source_service`, `account_id`,
  `region`, `finding_id`, `dedup_key`, `finding_type`, `severity_label`, and
  `record_state` must all be present, non-null, and non-blank after whitespace
  trimming.
- **Closed enums**:
  - `severity_label` (required): `CRITICAL`, `HIGH`, `MEDIUM`, `LOW`,
    `INFORMATIONAL`
  - `record_state` (required): `ACTIVE`, `ARCHIVED`
  - `category` (optional): `threat`, `posture`, `vulnerability`, `health`
  - `workflow_status` (optional): `NEW`, `NOTIFIED`, `SUPPRESSED`, `RESOLVED`
- **Bounded numerics (when present)**:
  - `severity_score`: finite `float64` in `[0, 100]`
  - `event_count`: `int64 >= 0`
- **Timestamps (when present)**:
  - `first_seen_at`, `last_seen_at`: valid RFC3339 (`time.RFC3339Nano`) strings

Nested summary structs (`ActionSummary`, `ActorSummary`, and `AffectedResource`
elements) use optional pointers and slices with `omitempty` so partial provider
observations round-trip without collapsing absent vs. zero values.

## Privacy and sanitization boundaries

- `ActorSummary` carries sanitized identity and network metadata only
  (`principal_arn`, `principal_type`, `access_key_id`, `remote_ip`,
  `remote_asn`, `remote_country`, `user_agent`). Never add secret keys,
  session tokens, credentials, or raw request/response payloads.
- `ActionSummary` carries sanitized operation and network attributes only
  (`service_name`, `operation`, `direction`, `protocol`, `remote_port`,
  `domain`, `blocked`).
- The top-level schema is open (`additionalProperties: true`) with no
  polymorphic `Attributes` pass-through.

## Regeneration

After changing `CloudSecurityFinding` or its nested structs, regenerate the
canonical schema, update the fixture-pack copy and example payloads, and run
the module tests:

```bash
cd factschema
GOWORK=off go generate ./...
cp schema/cloud_security_finding.v1.schema.json fixturepack/schema/cloud_security_finding.v1.schema.json
GOWORK=off go test ./... -count=1
```

## Telemetry

None. This package has no runtime, network, queue, graph, or telemetry path.
