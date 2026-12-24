// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package auth_test

import (
	"context"
	"fmt"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
)

func Example() {
	ctx := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode:                      auth.AuthModeScoped,
		TenantID:                  "tenant-1",
		PermissionCatalogEnforced: true,
		AllowedPermissionFeatures: []string{auth.PermissionFeatureAskSearch},
	})
	got, ok := auth.AuthContextFromContext(ctx)
	fmt.Println(got.Mode, ok, auth.AllowsPermissionFeature(ctx, auth.PermissionFeatureAskSearch), auth.ScopedAuthContext(ctx))
	// Output: scoped true true true
}
