// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
)

// RepositoryAccessFilterFromContext builds the repository-access bounds
// for a request from its authenticated context. A caller with no grants
// comes back Empty rather than AllScopes. The AllScopes shortcut is
// reached only for an unauthenticated context, an explicit all-scopes
// grant, or the legacy shared-token mode.
func RepositoryAccessFilterFromContext(ctx context.Context) RepositoryAccessFilter {
	authCtx, ok := auth.AuthContextFromContext(ctx)
	if !ok || authCtx.AllScopes || authCtx.Mode == auth.AuthModeShared {
		return RepositoryAccessFilter{AllScopes: true}
	}
	allowedScopeIDs := auth.CleanedStrings(authCtx.AllowedScopeIDs)
	allowedRepositoryIDs := auth.CleanedStrings(authCtx.AllowedRepositoryIDs)
	allowed := make(map[string]struct{}, len(allowedScopeIDs)+len(allowedRepositoryIDs))
	for _, id := range allowedScopeIDs {
		allowed[id] = struct{}{}
	}
	for _, id := range allowedRepositoryIDs {
		allowed[id] = struct{}{}
	}
	return RepositoryAccessFilter{
		AllowedScopeIDs:      allowedScopeIDs,
		AllowedRepositoryIDs: allowedRepositoryIDs,
		Allowed:              allowed,
	}
}
