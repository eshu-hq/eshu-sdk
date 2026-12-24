// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// OAuthChallengePolicy supplies the per-request RFC 9728/RFC 6750 OAuth
// challenge parameters a 401's WWW-Authenticate header adds: the
// protected-resource-metadata document URL and the scope string a client
// should request. ok=false (or an empty metadata URL) leaves the challenge
// exactly the bare "Bearer" — the safe default for a nil policy, a
// posture-derivation error, and a token-only deployment alike.
type OAuthChallengePolicy interface {
	OAuthChallenge(ctx context.Context) (metadataURL, scope string, ok bool)
}

// oauthChallengeContextKey is the unexported context key carrying an
// OAuthChallengePolicy across exactly one call boundary: from the auth
// middleware's genuine bearer-credential-denial paths (via
// RequestWithOAuthChallenge) to WriteUnauthorized. Handler-level call sites
// build their own plain *http.Request (never wrapped), so this key is
// structurally absent there and their 401s never carry the OAuth bearer
// challenge.
type oauthChallengeContextKey struct{}

// RequestWithOAuthChallenge returns r wrapped with policy attached to its
// context, or r unchanged when policy is nil.
func RequestWithOAuthChallenge(r *http.Request, policy OAuthChallengePolicy) *http.Request {
	if policy == nil {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), oauthChallengeContextKey{}, policy))
}

// oauthChallengePolicyFromContext returns the OAuthChallengePolicy
// RequestWithOAuthChallenge attached to ctx, if any.
func oauthChallengePolicyFromContext(ctx context.Context) (OAuthChallengePolicy, bool) {
	policy, ok := ctx.Value(oauthChallengeContextKey{}).(OAuthChallengePolicy)
	return policy, ok
}

// oauthWWWAuthenticateChallenge builds the WWW-Authenticate header value
// for a 401. It returns the bare "Bearer" challenge for a nil policy, a
// policy that reports OAuth is not enabled, or a policy that supplies no
// metadata URL. Only an enabled policy with a non-empty metadata URL
// appends the RFC 9728 resource_metadata directive (and, when non-empty,
// the RFC 6750 scope directive).
func oauthWWWAuthenticateChallenge(ctx context.Context, policy OAuthChallengePolicy) string {
	const bare = "Bearer"
	if policy == nil {
		return bare
	}
	metadataURL, scope, ok := policy.OAuthChallenge(ctx)
	if !ok || strings.TrimSpace(metadataURL) == "" {
		return bare
	}
	// Defense in depth: re-check so an unvalidated URL can never inject a
	// quote/CRLF into this header value; degrade to a bare challenge rather
	// than emit a broken one.
	if headerValueHasDelimiter(metadataURL) || headerValueHasDelimiter(scope) {
		return bare
	}
	challenge := bare + ` resource_metadata="` + metadataURL + `"`
	if strings.TrimSpace(scope) != "" {
		challenge += `, scope="` + scope + `"`
	}
	return challenge
}

// headerValueHasDelimiter reports whether s contains a double quote or an
// ASCII control character that would break out of a quoted HTTP header
// parameter value or split the header.
func headerValueHasDelimiter(s string) bool {
	for _, r := range s {
		if r == '"' || r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// OAuthWWWAuthenticateChallengeForRequest resolves the OAuthChallengePolicy
// (if any) attached to ctx and builds the WWW-Authenticate header value.
// Absent context behaves identically to a nil policy: the bare "Bearer"
// challenge.
func OAuthWWWAuthenticateChallengeForRequest(ctx context.Context) string {
	policy, ok := oauthChallengePolicyFromContext(ctx)
	if !ok {
		return oauthWWWAuthenticateChallenge(ctx, nil)
	}
	return oauthWWWAuthenticateChallenge(ctx, policy)
}

// DocumentationCorrelationID returns a correlation ID for r: the
// X-Correlation-ID or X-Request-ID request header when present, or a random
// 16-byte hex identifier otherwise (falling back to a nanosecond timestamp
// if the random read itself fails).
func DocumentationCorrelationID(r *http.Request) string {
	for _, header := range []string{"X-Correlation-ID", "X-Request-ID"} {
		if value := strings.TrimSpace(r.Header.Get(header)); value != "" {
			return value
		}
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
	}
	return hex.EncodeToString(raw[:])
}

// WriteUnauthorized writes a 401 JSON error response. Its WWW-Authenticate
// header is the bare "Bearer" challenge unless an OAuthChallengePolicy was
// attached to the request context by RequestWithOAuthChallenge at a genuine
// bearer-credential denial site.
func WriteUnauthorized(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("WWW-Authenticate", OAuthWWWAuthenticateChallengeForRequest(r.Context()))
	if AcceptsEnvelope(r) {
		WriteJSON(w, http.StatusUnauthorized, ResponseEnvelope{Error: &ErrorEnvelope{
			Code:          ErrorCodeUnauthenticated,
			Message:       "authentication is required",
			CorrelationID: DocumentationCorrelationID(r),
		}})
		return
	}
	WriteJSON(w, http.StatusUnauthorized, map[string]string{
		"error_code":     string(ErrorCodeUnauthenticated),
		"message":        "authentication is required",
		"correlation_id": DocumentationCorrelationID(r),
	})
}
