// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"net/http"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
)

// WritePermissionDenied writes the standard 403 permission-denied envelope
// for capability. It lives here rather than in auth because it depends on
// this package's own envelope primitives, and auth cannot import
// querycontract without a cycle.
func WritePermissionDenied(w http.ResponseWriter, capability string) {
	WriteJSON(w, http.StatusForbidden, ResponseEnvelope{Error: &ErrorEnvelope{
		Code:       ErrorCodePermissionDenied,
		Message:    "permission denied",
		Capability: capability,
	}})
}

// RequirePermissionFeature reports whether the request's auth context
// grants feature, writing the WritePermissionDenied envelope and returning
// false when it does not.
func RequirePermissionFeature(w http.ResponseWriter, r *http.Request, capability string, feature string) bool {
	if auth.AllowsPermissionFeature(r.Context(), feature) {
		return true
	}
	WritePermissionDenied(w, capability)
	return false
}
