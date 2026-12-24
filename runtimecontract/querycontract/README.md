# querycontract

Dependency-neutral query read contracts shared by Eshu's query surfaces:
response/error envelopes, truth and freshness vocabularies, the capability
registry, bounded graph-read error mapping, repository-access
authorization, collector-list readiness, and the `GraphQuery` /
`ContentStore` read ports.

## Why it exists

Every query route answers in the same shapes: a data payload with truth
metadata, or a stable error envelope with a machine-readable code. Without
one home for those shapes, each handler family re-declares them and the
copies drift. This package is that home. The HTTP and MCP dispatchers write
through it, and the read ports let a query runtime depend on graph and
content reads without importing a driver.

## What lives here

| Area | Key symbols |
| --- | --- |
| API boundary | `CoreReadContractsVersion`, `EnvelopeMIMEType`, `ResponseEnvelope`, `ErrorEnvelope` |
| HTTP helpers | `WriteJSON`, `WriteSuccess`, `WriteErrorEnvelope`, `WriteContractError`, `ReadJSON`, `ReadJSONPositiveLimit`, `ParseBoundedLimit`, `ParseOffset` |
| Truth | `TruthLevel`, `TruthBasis`, `TruthEnvelope`, `BuildTruthEnvelope`, `MinTruthLevel`, `AnswerTruthClass` |
| Freshness | `FreshnessCause`, `WithFreshnessCause`, `FreshnessCauseNextCheck`, `NullableRFC3339` |
| Profiles | `QueryProfile`, `GraphBackend`, `ParseQueryProfile`, `ParseGraphBackend` |
| Capabilities | `CapabilitySupport`, `RegisterCapabilities`, `CapabilitySupportFor`, `RequireContextOverview` |
| Read errors | `ErrGraphReadDeadline`, `ErrGraphUnavailable`, `ErrReaderRetryable`, `WriteGraphReadError`, `ClassifyBoundedGraphReadError` |
| Auth responses | `WriteUnauthorized`, `WritePermissionDenied`, `RequirePermissionFeature`, `WriteIdentityStoreUnavailable` |
| Repository authz | `RepositoryAccessFilter`, `RepositoryAccessFilterFromContext`, `GitRepositoryScopePrefix`, `WorkloadScopePredicate` |
| Readiness | `CollectorListReadinessEnvelope`, `BuildCollectorListReadiness` |
| Ports | `GraphQuery`, `ContentStore`, `GraphConfigured`, `WithBoundedGraphReadDeadline` |
| Content models | `FileContent`, `EntityContent`, `RepositoryCatalogEntry`, `EntityContentSearchRow` |

## Decoupled sentinels

Core's storage layer owns the PostgreSQL reader sentinels. This module
never imports it, so `ErrReaderStale`, `ErrReaderUnavailable`,
`ErrSnapshotExportUnqualified`, and `ReaderRetryAfterSeconds` are declared
locally with byte-identical values and messages. `GitRepositoryScopePrefix`
instead aliases the sibling `scope` package, and `EnvelopeMIMEType` is
duplicated locally rather than imported from `apicontract`. Contract tests
pin every one of these bytes.

## Sparse fields

`WriteSuccess` applies the `?fields=` projection through the sibling
`fields` package and decodes row values through `rowvalue`; both leaves are
under `querycontract/` and import only the standard library.

## Dependencies

Go standard library plus sibling `runtimecontract` packages (`auth`,
`scope`, `querycontract/fields`, `querycontract/rowvalue`) only. No Eshu
core, driver, parser, or telemetry-provider imports.
