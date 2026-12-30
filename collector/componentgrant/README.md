# collector/componentgrant

Read-only producer-grant evaluation and component manifest validation for
collectors that emit core-owned (governed) fact kinds under a host-issued
producer grant. It hoists the grant logic the document-import and
media-import collectors each carried in `internal/componentgrant`.

| Symbol | Purpose |
| --- | --- |
| `ProducerGrant` | Core-issued grant record, JSON tags matching `registry.json`. |
| `ReadGrants(home)` | Reads `<home>/registry.json` read-only (the document-import spelling; media-import called it `LiveGrants`). Fails closed to `nil` on blank/`.` home, missing, unreadable, or corrupt registry; returns a cloned slice. |
| `NormalizeGrantVersion(version)` | Trims and ensures a leading `v` for version identity comparison. |
| `GovernedKind`, `DocumentationGovernedKinds()` | The caller-supplied governed-kind set. `DocumentationGovernedKinds` returns a fresh slice with `documentation_document@1.0.0` and `documentation_section@1.1.0`, manually mirrored from `factschema/fact_kinds.go` because this module must not import `factschema`. |
| `EvaluateEmission(grants, governed, producerID, version, kind, schemaVersion, scopes, now)` | Reports `(allowed, isGoverned)` for one emitted fact. |
| `EvaluateEmissionReason(...)` | Same decision plus a closed deny reason (`ReasonGranted`, `ReasonNoMatchingGrant`, `ReasonRevoked`, `ReasonExpired`, `ReasonScopeMismatch`, `ReasonSchemaNotCovered`, `ReasonGrantsUnreadable`). |
| `Manifest.ValidateWithGrants(grants, governed)` / `ValidateWithGrantsAt(grants, governed, now)` | Validates a component manifest (identity, protocol and adapter constants, digest-pinned artifacts, governed emitted kinds, `payloadSchemaRef` allowlist, source-confidence vocabulary) against live grants. |
| `GovernedSchemaVersion(governed, kind)` | Looks up a kind's governed schema version in a supplied set. |

Key invariants:

- The governed-kind set is a required parameter, never a hidden default.
  An empty set denies every emission and fails manifest validation.
- Kind lookup trims surrounding whitespace and compares exact-byte;
  `schemaVersion`, `grant.Kind`, `grant.Scope`, declared `scopes`, and
  `grant.SchemaVersions` compare exact-byte without trimming (matching Eshu
  core and `collector.Validator`), so `v1.0.0` or padded `" 1.0.0 "` never
  equals `1.0.0`. Producer IDs compare byte-for-byte; grant and manifest
  versions compare after `v` normalization.
- A grant binds only when it is not revoked, `now` is strictly before
  `expires_at` (zero time and equality are expired), its scope is one of
  the declared collector kinds, and it covers the exact governed schema
  version. A grant for a non-governed schema version authorizes nothing.
- `payloadSchemaRef` must be empty or name a governed kind; core remains
  the authority for the registry-wide fixture-pack allowlist.
  `sourceConfidence` accepts only `observed`, `reported`, `inferred`, and
  `derived` for new output (`unknown` is rejected).
- Version-shape checks use a dependency-free semver pattern matching
  `collector/conformance` (no `golang.org/x/mod`). A dependency-guard test
  proves the closure excludes `factschema`, `otel`, `golang.org/x/mod`,
  and Eshu core. Errors and deny reasons never echo grant contents.

Run `GOWORK=off go test -race ./componentgrant` from `collector/`.
