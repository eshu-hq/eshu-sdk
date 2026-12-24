// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package auth_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/governanceaudit"
)

func TestAuthContextRoundTripAndMissing(t *testing.T) {
	var nilCtx context.Context
	if _, ok := auth.AuthContextFromContext(nilCtx); ok {
		t.Fatal("nil context reported an auth context")
	}
	if _, ok := auth.AuthContextFromContext(context.Background()); ok {
		t.Fatal("empty context reported an auth context")
	}
	want := auth.AuthContext{Mode: auth.AuthModeBrowserSession, TenantID: "t1"}
	ctx := auth.ContextWithAuthContext(context.Background(), want)
	got, ok := auth.AuthContextFromContext(ctx)
	if !ok || got.Mode != want.Mode || got.TenantID != want.TenantID {
		t.Fatalf("round trip = %+v, %v; want %+v, true", got, ok, want)
	}
	if auth.ScopedAuthContext(ctx) {
		t.Fatal("browser session reported scoped")
	}
	scoped := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeScoped})
	if !auth.ScopedAuthContext(scoped) {
		t.Fatal("scoped context not reported scoped")
	}
	if auth.ScopedAuthContext(nilCtx) {
		t.Fatal("nil context reported scoped")
	}
	// A nil parent falls back to context.Background, so storing still works.
	storedOnNil := auth.ContextWithAuthContext(nilCtx, auth.AuthContext{Mode: auth.AuthModeScoped})
	if !auth.ScopedAuthContext(storedOnNil) {
		t.Fatal("auth context stored on a nil parent was lost")
	}
}

func TestNormalizeAuthContextDefaultsAndCleans(t *testing.T) {
	got := auth.NormalizeAuthContext(auth.AuthContext{
		TenantID:                     "  t1 ",
		WorkspaceID:                  " w1",
		RoleIDs:                      []string{" r1 ", "", "r1", "r2"},
		AllowedPermissionFeatures:    []string{" ask_search ", "ask_search"},
		AllowedPermissionDataClasses: []string{" source_content "},
		AllowedScopeIDs:              []string{" s1 ", ""},
		AllowedRepositoryIDs:         []string{"repo1"},
		ExternalProviderConfigID:     " cfg-1 ",
	})
	if got.Mode != auth.AuthModeScoped {
		t.Fatalf("mode = %q, want scoped default", got.Mode)
	}
	if got.TenantID != "t1" || got.WorkspaceID != "w1" || got.ExternalProviderConfigID != "cfg-1" {
		t.Fatalf("trimmed fields = %+v", got)
	}
	if len(got.RoleIDs) != 2 || len(got.AllowedPermissionFeatures) != 1 {
		t.Fatalf("deduped = %+v", got)
	}
	if cleaned := auth.CleanedStrings(nil); len(cleaned) != 0 {
		t.Fatalf("CleanedStrings(nil) = %v", cleaned)
	}
}

func TestPermissionCatalogGates(t *testing.T) {
	// Fail-open: no context, unenforced, shared mode.
	if !auth.AllowsPermissionFeature(context.Background(), "anything") {
		t.Fatal("no-context feature denied")
	}
	if !auth.AllowsPermissionDataClasses(context.Background(), "source_content") {
		t.Fatal("no-context data class denied")
	}
	unenforced := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeScoped})
	if !auth.AllowsPermissionFeature(unenforced, "anything") {
		t.Fatal("unenforced feature denied")
	}
	shared := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{Mode: auth.AuthModeShared, PermissionCatalogEnforced: true})
	if !auth.AllowsPermissionFeature(shared, "anything") || !auth.AllowsPermissionDataClasses(shared, "x") {
		t.Fatal("shared mode denied under catalog")
	}
	enforced := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode:                         auth.AuthModeScoped,
		PermissionCatalogEnforced:    true,
		AllowedPermissionFeatures:    []string{auth.PermissionFeatureAskSearch},
		AllowedPermissionDataClasses: auth.PermissionDataClassesAskSearch(),
	})
	if !auth.AllowsPermissionFeature(enforced, auth.PermissionFeatureAskSearch) {
		t.Fatal("granted feature denied")
	}
	if auth.AllowsPermissionFeature(enforced, auth.PermissionFeatureTokens) {
		t.Fatal("ungranted feature allowed")
	}
	if !auth.AllowsPermissionDataClasses(enforced, auth.PermissionDataClassesAskSearch()...) {
		t.Fatal("granted data classes denied")
	}
	if auth.AllowsPermissionDataClasses(enforced, "ask_reasoning", "secret_class") {
		t.Fatal("partial data-class grant allowed")
	}
	wildcard := auth.ContextWithAuthContext(context.Background(), auth.AuthContext{
		Mode:                         auth.AuthModeScoped,
		PermissionCatalogEnforced:    true,
		AllowedPermissionFeatures:    []string{"*"},
		AllowedPermissionDataClasses: []string{"*"},
	})
	if !auth.AllowsPermissionFeature(wildcard, "anything") || !auth.AllowsPermissionDataClasses(wildcard, "anything") {
		t.Fatal("wildcard denied")
	}
	// PermissionDataClassesAskSearch returns a fresh slice per call.
	a := auth.PermissionDataClassesAskSearch()
	a[0] = "mutated"
	if auth.PermissionDataClassesAskSearch()[0] == "mutated" {
		t.Fatal("PermissionDataClassesAskSearch shares its backing array")
	}
}

func TestActorClassForAuthMapping(t *testing.T) {
	cases := []struct {
		mode auth.AuthMode
		want governanceaudit.ActorClass
	}{
		{auth.AuthModeBrowserSession, governanceaudit.ActorClassBrowserSession},
		{auth.AuthModeScoped, governanceaudit.ActorClassScopedToken},
		{auth.AuthModeShared, governanceaudit.ActorClassSharedToken},
		{"", governanceaudit.ActorClassAnonymous},
		{auth.AuthMode("unknown"), governanceaudit.ActorClassAnonymous},
	}
	for _, tc := range cases {
		if got := auth.ActorClassForAuth(auth.AuthContext{Mode: tc.mode}); got != tc.want {
			t.Errorf("mode %q = %q, want %q", tc.mode, got, tc.want)
		}
	}
}

func TestSSOLoginDeniedErrorSemantics(t *testing.T) {
	err := &auth.SSOLoginDeniedError{Sentinel: auth.ErrGitHubLoginDenied, Reason: "org_not_allowed"}
	if err.Error() != "github login denied: org_not_allowed" {
		t.Fatalf("Error() = %q", err.Error())
	}
	if !errors.Is(err, auth.ErrGitHubLoginDenied) {
		t.Fatal("errors.Is does not match through Unwrap")
	}
	if got := auth.SSOLoginDenialReason(err, "fallback"); got != "org_not_allowed" {
		t.Fatalf("reason = %q", got)
	}
	wrapped := fmt.Errorf("callback: %w", err)
	if got := auth.SSOLoginDenialReason(wrapped, "fallback"); got != "org_not_allowed" {
		t.Fatalf("wrapped reason = %q", got)
	}
	if got := auth.SSOLoginDenialReason(errors.New("boom"), "fallback"); got != "fallback" {
		t.Fatalf("unwrapped reason = %q, want fallback", got)
	}
	emptyReason := &auth.SSOLoginDeniedError{Sentinel: auth.ErrOIDCLoginDenied}
	if emptyReason.Error() != "oidc login denied" {
		t.Fatalf("empty-reason Error() = %q", emptyReason.Error())
	}
	if got := auth.SSOLoginDenialReason(emptyReason, "fallback"); got != "fallback" {
		t.Fatalf("empty reason = %q, want fallback", got)
	}
	noSentinel := &auth.SSOLoginDeniedError{Reason: "no_grants"}
	if noSentinel.Error() != "no_grants" {
		t.Fatalf("nil-sentinel Error() = %q", noSentinel.Error())
	}
	if noSentinel.Unwrap() != nil {
		t.Fatal("nil-sentinel Unwrap() must be nil")
	}
}

func TestLoginContractVersionsAndSentinels(t *testing.T) {
	if auth.AuthLoginContractsVersion != "v0" || auth.GitHubLoginAdmissionContractVersion != "v0" || auth.OIDCLoginAdmissionContractVersion != "v0" {
		t.Fatal("login contract versions drifted from v0")
	}
	if auth.SignInPolicyReadAdmissionContractVersion != "v0" || auth.AuditAppendAdmissionContractVersion != "v0" || auth.MFARecoveryContractsVersion != "v0" {
		t.Fatal("admission contract versions drifted from v0")
	}
	for _, sentinel := range []error{auth.ErrGitHubLoginUnavailable, auth.ErrGitHubLoginInvalidRequest, auth.ErrGitHubLoginDenied, auth.ErrOIDCLoginUnavailable, auth.ErrOIDCLoginInvalidRequest, auth.ErrOIDCLoginDenied, auth.ErrBearerCredentialUnrecognized} {
		if sentinel == nil || sentinel.Error() == "" {
			t.Fatalf("sentinel %v is empty", sentinel)
		}
	}
	if auth.DefaultGitHubSessionRefreshWindow != 15*time.Minute || auth.DefaultOIDCSessionRefreshWindow != 15*time.Minute {
		t.Fatal("session refresh windows drifted")
	}
	var _ auth.GitHubLoginAdmission = fakeGitHubLogin{}
	var _ auth.OIDCLoginAdmission = fakeOIDCLogin{}
	var _ auth.GitHubProviderLister = fakeGitHubLogin{}
	var _ auth.OIDCProviderLister = fakeOIDCLogin{}
	var _ auth.ScopedTokenResolver = fakeResolvers{}
	var _ auth.BrowserSessionResolver = fakeResolvers{}
	var _ auth.SignInPolicyReadAdmission = fakeSignInPolicyReader{}
	var _ auth.AuditAppendAdmission = fakeAppender{}
	var _ auth.GovernanceAuditAppender = fakeAppender{}
	var _ auth.SignInPolicyReadStore = fakeSignInPolicyReader{}
}

func TestGenerateMFARecoveryCodes(t *testing.T) {
	codes, err := auth.GenerateMFARecoveryCodes(rand.Read)
	if err != nil || len(codes) != auth.MFARecoveryCodeCount {
		t.Fatalf("codes = %d, err = %v", len(codes), err)
	}
	for _, code := range codes {
		if code == "" {
			t.Fatal("empty recovery code generated")
		}
	}
	calls := 0
	_, err = auth.GenerateMFARecoveryCodes(func(buf []byte) (int, error) {
		calls++
		if calls == 3 {
			return 0, errors.New("entropy boom")
		}
		return len(buf), nil
	})
	if err == nil {
		t.Fatal("entropy failure must fail closed with an error")
	}
	if auth.MFARecoveryCodeCount != 10 || auth.MFARecoveryCodeBytes != 20 {
		t.Fatal("MFA recovery shape drifted")
	}
}

type fakeGitHubLogin struct{}

func (fakeGitHubLogin) StartGitHubLogin(context.Context, auth.GitHubLoginStartRequest) (auth.GitHubLoginStartResponse, error) {
	return auth.GitHubLoginStartResponse{}, nil
}

func (fakeGitHubLogin) CompleteGitHubLogin(context.Context, auth.GitHubLoginCompleteRequest) (auth.GitHubLoginCompleteResponse, error) {
	return auth.GitHubLoginCompleteResponse{}, nil
}
func (fakeGitHubLogin) ListGitHubProviderIDs() []auth.GitHubRegisteredProvider { return nil }

type fakeOIDCLogin struct{}

func (fakeOIDCLogin) StartOIDCLogin(context.Context, auth.OIDCLoginStartRequest) (auth.OIDCLoginStartResponse, error) {
	return auth.OIDCLoginStartResponse{}, nil
}

func (fakeOIDCLogin) CompleteOIDCLogin(context.Context, auth.OIDCLoginCompleteRequest) (auth.OIDCLoginCompleteResponse, error) {
	return auth.OIDCLoginCompleteResponse{}, nil
}
func (fakeOIDCLogin) ListOIDCProviderIDs() []auth.OIDCRegisteredProvider { return nil }

type fakeResolvers struct{}

func (fakeResolvers) ResolveScopedToken(context.Context, string) (auth.AuthContext, bool, error) {
	return auth.AuthContext{}, false, nil
}

func (fakeResolvers) ResolveBrowserSession(context.Context, string, string, bool, time.Time) (auth.AuthContext, bool, error) {
	return auth.AuthContext{}, false, nil
}

type fakeSignInPolicyReader struct{}

func (fakeSignInPolicyReader) GetSignInPolicy(context.Context, string) (auth.SignInPolicy, error) {
	return auth.SignInPolicy{}, nil
}

type fakeAppender struct{}

func (fakeAppender) Append(context.Context, []governanceaudit.Event) error { return nil }
