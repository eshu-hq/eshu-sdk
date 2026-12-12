# Kubernetes Live Fact Payloads Agent Rules

This directory is part of the public
`github.com/eshu-hq/eshu-sdk/factschema` Go module. It holds the
schema-version-1 typed payload structs for the eighteen `kubernetes_live`
fact kinds (see `README.md` for the kind-to-struct table) and their nested
summaries. It must remain independent from Eshu internals.

## Required Checks

- Read the root `AGENTS.md`, the module `AGENTS.md`, and
  the repository root `README.md` before edits.
- Do not import `github.com/eshu-hq/eshu/go/internal/...`. Keep the module
  standalone.
- After changing any payload struct's fields, run `go generate ./...` from
  the module root and commit the regenerated schema under `../../schema/`.
- Run `go test ./... -count=1` from the module root (`factschema`),
  `gofmt` on changed Go files, and `git diff --check` from the repo root.

## Contract Rules

- A field is required exactly when its json tag carries no `omitempty`; by the
  flat-struct convention required fields are also non-pointer, and optional
  fields are pointers or slices/maps, carrying `omitempty`. Both the schema
  generator (`../../internal/schemagen`) and the decode seam's required-field
  check (`../../decode.go`) derive that set reflectively from the struct's own
  tags via `../../fields.go`, so there is no hand-maintained key list to keep
  in sync. `TestDerivedKeySetsMatchGeneratedSchemas` locks the two derivations
  to the generated schema, `TestPayloadStructShapeConvention` enforces the
  flat-struct convention, and `TestSchemasHaveNoDrift` keeps every checked-in
  schema in lockstep with its struct.
- `ClassificationInputInvalid` is the parent `factschema` package's own
  constant (`decode.go`). A reducer handler receiving it must dead-letter the
  fact rather than proceed with a zero-value struct.
- Removing, renaming, or narrowing a field is a major schema bump and needs a
  conversion shim in the parent package's decode seam (`decodeLatestMajor` in
  `../../decode.go`), not a silent edit here.
- **No Attributes pass-through in this family**: unlike `awsv1.Resource` /
  `gcpv1.Resource`, no struct in this package is a polymorphic generic
  envelope. Each fact kind describes one
  fixed observation shape, so every collector-emitted payload key is a named
  field. Do not add an `Attributes map[string]any` catch-all here without
  discussing scope — it would be a shape change for this family, not a
  mirror of the AWS/GCP pattern.
- Only `ObjectID` (every object kind), `ObservationSource` (`SecretMetadata`),
  `GroupVersionResource`/`Family`/`Kind` (`PlatformResource`),
  `RelationshipType`/`FromObjectID`/`ToObjectID` (`Relationship`), and
  `Reason`/`ClusterID` (`Warning`) are required. Every other field stays
  optional even though a collector emitter unconditionally writes most of
  them: the emitter can validly write an empty string for a cluster-scoped or
  unlabeled object, and the reducer read path tolerates an absent or empty
  value. Making one of these required would dead-letter a valid fact — do not
  "round up" to required just because the emitter usually writes a field.
  Every field of a nested summary (`ServicePort`, `IngressPath`,
  `ObjectConditionSummary`, the security-context summaries, the Gateway,
  external-secret, and platform-resource summaries) is optional too.
- This package defines eighteen fact kinds. Adding another kind, or a `v2`
  major, needs its own issue and the full registration set listed in the
  module `AGENTS.md` (struct, `FactKind*` constant in
  `fact_kinds_kuberneteslive.go`, decode seam, schemagen entry, schema and
  fixturepack copies, valid/invalid fixtures, `payloadContracts`,
  `allDecodedKinds`, `decoderByKind`, and a `kubernetesLiveSchemaCases` row).
- `SecretMetadata.ObservationSource` and `PlatformResource.Family` are the
  closed enums in this family (`jsonschema:"enum=..."`, pinned by
  `TestKubernetesLiveSecretMetadataSchemaConstrainsObservationSource` and
  `TestKubernetesLivePlatformResourceSchemaConstrainsFamily`). Adding a member
  is a schema change, not a free edit. `ExternalSecret.SourceKind` stays an
  open string on purpose.
- Metadata only, by construction: never add a field that could carry a Secret
  or ConfigMap data value, certificate or key material, a condition message,
  or an unbounded annotation map. `TestKubernetesLiveSchemasCarryNoDataValues`
  guards the data-value names; the rest is review discipline.
- Redaction-scanner trap: the `collector` module rejects any payload key that
  matches `(token|secret|password|credential|api[_-]?key|authorization)` at any
  depth unless it is allowlisted in `collector/redaction.go`. `secret_refs`,
  `tls_secret_names`, `target_secret_name`, `secret_type`, and
  `remote_refs[].secret_key` all match today, so the valid fixtures omit them
  (as `env_from_secret` was omitted before its allowlist landed). A collector
  that emits these keys through the SDK validator fails until the `collector`
  module carves them out, scoped by fact kind and value shape. Do not add
  those keys to a valid fixture before that carve-out ships.
- `Namespace.Annotations` is a RESERVED field slot for #5444
  (ArgoCD-destination evidence). #5434's scope is labels only — the
  collector never populates `Annotations` today (always nil/absent on the
  wire) because annotations may carry operator-authored or sensitive data
  that has not been through a redaction review. Do not start populating it
  without first extending `client_redaction_test.go`-style coverage for
  whatever annotation keys #5444 decides to collect.
- `PodTemplateContainer.EnvKeys` carries environment variable NAMES only —
  never values. Do not add a values field; it would violate the collector's
  redaction contract (see `go/internal/collector/kuberneteslive/doc.go` /
  `envelope.go`'s `ContainerSummary` comment).
- `PodTemplateContainer.EnvFromSecret` is a redaction-safe BOOLEAN existence
  flag (it reports only that a container references secret-backed env, never a
  value), and the real in-tree collector emits it. The `env_from_secret` key
  name used to trip the `collector` conformance redaction scanner's `secret`
  substring heuristic (`validation.go` `sensitiveQueryPattern`), which could
  not distinguish a safe existence flag from a secret value. That
  false-positive is now resolved: `env_from_secret` is an exact-name
  `redactionSafePayloadKeys` entry whose carve-out is value-bound to JSON
  booleans (or null) — see `redactionSafeValue` — so the
  `kubernetes_live.pod_template.valid.json` fixture carries the field again
  and the fixture-pack conformance test (`TestFixturePackPayloadsAgreeWithConformance`)
  exercises the previously-omitted field on every run.
