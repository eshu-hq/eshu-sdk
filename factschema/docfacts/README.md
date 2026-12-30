# factschema/docfacts

Shared documentation-fact building blocks for collectors emitting the
`documentation_document` (`1.0.0`) and `documentation_section` (`1.1.0`)
fact kinds. It hoists the payload, identity, and envelope code the
document-import and media-import collectors each carried in
`internal/docfacts`.

| Symbol | Purpose |
| --- | --- |
| `DocumentFactKind`, `SectionFactKind`, `FactSchemaVersion`, `SectionFactSchemaVersion` | The two wire fact kinds and their schema versions. |
| `SourceConfidence` (`SourceConfidenceObserved` ... `SourceConfidenceDerived`, `SourceConfidenceUnknown`), `ValidSourceConfidence` | Closed confidence vocabulary. Only `observed`, `reported`, `inferred`, and `derived` are valid for new output; `unknown` is recognized but never valid. |
| `DocumentPayload`, `SectionPayload` | Source-neutral document/section payloads. `OwnerRef` and `ACLSummary` are type aliases for the `documentation/v1` payload types, not copies. |
| `DocumentStableID`, `SectionStableID`, `StableID` | Deterministic stable IDs via `factschema/identity` (byte-for-byte identical to core `facts.StableID`; golden vectors are pinned in tests). |
| `EncodeDocument`, `EncodeSection` | Encode payloads through `factschema.EncodeDocumentationDocument` / `EncodeDocumentationSection` and normalize the result into JSON round-trip shape (integers widen to `float64`). Empty optional strings are omitted. |
| `Ref`, `Envelope` (with `ScopeGenerationKey()` and `Clone()`) | Collector-neutral fact envelope whose wire fields line up one-to-one with `collector.Fact`. |

`SDKFactFromEnvelope` is deliberately **not** in this package: it would
force `factschema` to import the collector module. Each collector keeps a
small local adapter instead (about 30 lines) that maps `FactKind` /
`StableFactKey` / `IsTombstone` / `SourceRef.SourceURI` /
`SourceRef.SourceRecordID` onto the collector SDK's `Kind` / `StableKey` /
`Tombstone` / `SourceRef.URI` / `SourceRef.RecordID`, converts
`SourceConfidence`, and drops the host-owned fields (`FactID`,
`CollectorKind`, `FencingToken`). A dependency-guard test proves this
package's closure excludes `eshu-sdk/collector` and Eshu core.

Golden tests lock `DocumentStableID`, `SectionStableID`, and the encoded
payload maps to the outputs both import collectors emit today.

Run `GOWORK=off go test -race ./docfacts` from `factschema/`.
