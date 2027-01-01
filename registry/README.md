# registry

`github.com/eshu-hq/eshu-sdk/registry` is the standalone Go module for Eshu's
`eshu.dev/community-extension-index/v1alpha1` extension registry index schema,
strict YAML decoder, publisher namespace check, and offline verifier.

## Exported surface

- Decoding: `DecodeIndex(data []byte) (Index, error)`, `ErrDecode`,
  `MaxIndexBytes`
- Validation: `Validate(Index) Report`,
  `ValidateWithOptions(Index, Options) Report`, `Options`
- Publisher namespace: `PublisherNamespaceGranted(componentID, publisher string) bool`,
  `ValidatePublisherNamespace(componentID, publisher string) error`
- Schema types: `Index`, `Entry`, `ArtifactRef`, `FactClaim`, `EmittedGraph`,
  `ConsumerContracts`, `ReducerContract`, `Telemetry`, `SourceRef`,
  `ReviewRef`, `Provenance`, `ConformanceProof`, `Publication`,
  `CompatibilityBadge`, `Revocation`, `IssueCode`, `Issue`, `Report`
- Constants: `IndexAPIVersion`, `IndexKind`, `Channel*`, `ComponentType*`,
  `CorrelationDSLConformanceSchema`, `PublicationStatus*`, `SignatureStatus*`,
  `ProvenanceStatus*`, `PolicyResult*` (`installable`, `missing_proof`,
  `revoked`), and all `Issue*` codes

## Ownership boundary

- Owns: static community extension index schema, strict YAML decoding,
  publisher namespace checking, and deterministic offline validation.
- Does not own: network/registry fetches, runtime activation policy, trust
  grants, or the core-owned fact-kind inventory (passed via
  `Options.ReservedFactKinds`).

## Dependencies

Depends only on the Go standard library, `golang.org/x/mod/semver`,
`gopkg.in/yaml.v3`, and `github.com/eshu-hq/eshu-sdk/factschema/docfacts`.
Builds with `CGO_ENABLED=0` and zero Eshu core, storage, or parser
dependencies, enforced by `depguard_test.go` and
`scripts/ci/check-registry-deps.sh`.

## Testing

```sh
cd registry && GOWORK=off CGO_ENABLED=0 go test -race -count=1 ./... && GOWORK=off go vet ./...
```
