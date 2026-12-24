// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package session holds the browser-session family: browser-session wire
// types, cookie issuance and clearing, idle/absolute timeout resolution, and
// the browser-session auth-context normalizers. The session types name
// auth.AuthContext and auth.AuthMode; auth does not import session. It is a
// faithful port of eshu core's internal/query/auth/session with
// standard-library imports only, plus this module's auth package.
//
// CookieSecureMode selects how the session and CSRF cookies decide the
// Secure attribute. CookieSecureAuto relaxes Secure only for a plain-HTTP
// loopback origin (localhost, 127.0.0.1, ::1) so local development without
// TLS keeps a persistent session; every other plain-HTTP origin keeps
// Secure=true. The relaxed path uses the bare insecure cookie names because
// a __Host--prefixed cookie with Secure=false is invalid and browsers drop
// it silently.
//
// ResolveSessionTimeouts prefers a per-tenant SignInPolicy override and
// falls back to the caller-supplied defaults when no policy store is wired,
// the tenant is blank, or the policy read fails. A read failure fails open
// to the static default so a sign-in-policy outage never changes every
// session's lifetime or blocks login.
package session
