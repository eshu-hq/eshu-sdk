# Auth Contract

## Purpose

`runtimecontract/auth` is the shared auth/context contract: the
request-scoped authorization bounds every query handler reads, the
permission-catalog gates, the sign-in policy read shapes, the
governance-audit actor mapping, the versioned GitHub/OIDC login contracts,
and the MFA recovery-code issuance contract. It is a faithful port of eshu
core's `internal/query/auth` with standard-library imports only (plus
`sibling governanceaudit` for audit events).

`AuthContext` and `AuthMode` carry no methods on purpose, so eshu core can
type-alias both to this package and keep one definition.

## Exported surface

- `AuthMode` (`shared`, `scoped`, `browser_session`), `AuthContext`,
  `ContextWithAuthContext`, `AuthContextFromContext`, `ScopedAuthContext`,
  `NormalizeAuthContext`, `CleanedStrings`.
- Permission catalog: `PermissionFeatureAskSearch`, `PermissionFeatureIdentityAdmin`,
  `PermissionFeatureRolesGrants`, `PermissionFeatureTokens`,
  `PermissionFeatureAuditExport`, `PermissionDataClassesAskSearch`,
  `AllowsPermissionFeature`, `AllowsPermissionDataClasses`.
- Sign-in policy: `SignInPolicy`, `SignInPolicyReadStore`,
  `SignInPolicyReadAdmissionContractVersion`, `SignInPolicyReadAdmission`.
- Governance audit: `GovernanceAuditAppender`, `ActorClassForAuth`,
  `AuditAppendAdmissionContractVersion`, `AuditAppendAdmission`.
- Login contracts: `AuthLoginContractsVersion`, GitHub/OIDC login services,
  admission versions, provider listers, `SSOLoginDeniedError`,
  `SSOLoginDenialReason`, `ErrBearerCredentialUnrecognized`,
  `ScopedTokenResolver`, `BrowserSessionResolver`.
- MFA recovery: `MFARecoveryContractsVersion`, `MFARecoveryCodeCount`,
  `MFARecoveryCodeBytes`, `GenerateMFARecoveryCodes`.

Route-policy ledgers (`scoped_routes_*`, browser-session route policy,
route-denial signal) are deliberately excluded and deferred.

## Dependencies

Standard library only, plus
`github.com/eshu-hq/eshu-sdk/runtimecontract/governanceaudit`. No
`core/auth`, `secretcrypto`, `database/sql`, or `querycontract` imports.

## Telemetry

None. Callers own logging and audit emission; this package only classifies
actors and shapes contracts.

## Gotchas / invariants

- The context key is unexported and defined only here. A second key in a
  caller package compiles and then reads as unauthenticated at runtime.
- Permission gates fail open on no context, unenforced catalog, and the
  shared bearer path; data classes are all-or-nothing.
- `GenerateMFARecoveryCodes` fails closed: any entropy error returns no
  codes at all.

## Related docs

- `runtimecontract/auth/session` — browser-session cookies and timeouts.
- `runtimecontract/governanceaudit` — audit event vocabulary.
