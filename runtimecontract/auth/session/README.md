# Browser Session Contract

## Purpose

`runtimecontract/auth/session` holds the browser-session family behind the
dashboard session surface: cookie issuance and clearing, the
`CookieSecureMode` gate, session secret hashing, idle/absolute timeout
resolution, and the browser-session wire types. It is a faithful port of
eshu core's `internal/query/auth/session` with standard-library imports
only, plus `sibling auth` for `AuthContext`/`AuthMode`.

## Exported surface

- Timeout defaults: `DefaultBrowserSessionIdleTimeout`,
  `DefaultBrowserSessionAbsoluteTimeout`.
- Cookie names: `BrowserSessionCookieName`, `BrowserSessionCSRFCookieName`,
  `BrowserSessionCookieNameInsecure`, `BrowserSessionCSRFCookieNameInsecure`.
- `CookieSecureMode` (`auto`, `always`), `CookieSecureModeEnv`,
  `ParseCookieSecureMode`, `ValidateCookieSecureMode`.
- `BrowserSessionSecretHash`, `WriteBrowserSessionCookies`.
- Wire types: `BrowserSessionStore`, `BrowserSessionCreateRecord`,
  `BrowserSessionResponse`, `BrowserSessionAuthResponse`,
  `NormalizeBrowserSessionAuthContext`, `BrowserSessionAuthResponseFor`.
- `ResolveSessionTimeouts`.

## Dependencies

Standard library only, plus
`github.com/eshu-hq/eshu-sdk/runtimecontract/auth`. `auth` does not import
this package.

## Telemetry

`ResolveSessionTimeouts` logs a sign-in-policy read failure at error level
when it falls back to the process defaults.

## Gotchas / invariants

- `ValidateCookieSecureMode` fails closed on unrecognized operator input;
  `ParseCookieSecureMode` only defaults an empty value for already-validated
  struct fields.
- `CookieSecureAuto` relaxes `Secure` only on plain-HTTP loopback and then
  must use the bare cookie names; a `__Host-` cookie with `Secure=false` is
  dropped by browsers.
- Clearing expires both the secure and insecure variants of both cookies.

## Related docs

- `runtimecontract/auth` — parent auth context contract.
