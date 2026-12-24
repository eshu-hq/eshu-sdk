// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package auth owns the request-scoped authorization bounds a query handler
// reads, and the context slot they travel in. It is the shared auth/context
// contract ported from eshu core (internal/query/auth) with standard-library
// imports only, plus this module's governanceaudit package for audit actor
// classification.
//
// AuthContext carries the caller's mode, tenant, and allow-lists.
// ContextWithAuthContext stores it; AuthContextFromContext reads it back. The
// key those two use is unexported and defined only here, so every writer and
// reader in the query surface addresses the same slot. AuthContext and
// AuthMode carry no methods, so eshu core can type-alias both and existing
// callers are unaffected.
//
// AllowsPermissionFeature and AllowsPermissionDataClasses answer the
// permission-catalog questions a handler asks before serving. Both fail open
// on the three pre-catalog cases — no auth context, the catalog not enforced,
// and the legacy shared bearer path — because the catalog gates callers
// carrying a derived grant snapshot, and failing closed there would deny
// every deployment that has not enabled it. AllowsPermissionDataClasses
// requires every requested class, not any.
//
// The login contracts (login_contracts.go) are the versioned core-owned
// shapes for external-provider sign-in: the GitHub and OIDC login admission
// ports, the SSO denial wrapper, the bearer-unrecognized sentinel, and the
// token/session resolver interfaces. AuthLoginContractsVersion versions this
// set. Every symbol keeps fail-closed semantics: sentinels keep their fixed
// 503/400/403 mapping at the handler layer, denials keep their
// classification, and unknown outcomes map to denied, never allowed.
//
// The sign-in policy read admission (read_admission.go) and the audit-append
// admission (audit_append_admission.go) are versioned ports that freeze one
// read each. Their mirror assertions keep the re-declared signatures honest
// against the shared ports in this package.
//
// The MFA recovery-code issuance contract (mfa_recovery.go) generates the
// fixed-count recovery codes with an injected entropy reader so production
// passes crypto/rand.Read and any entropy failure fails closed with no
// partial batch.
//
// Route-policy ledgers (scoped routes, browser-session route policy, and the
// route-denial signal) are deliberately not part of this package; they are
// deferred to a later stage. This package imports only the standard library
// and governanceaudit.
package auth
