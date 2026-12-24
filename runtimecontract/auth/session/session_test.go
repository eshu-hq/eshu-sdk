// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package session_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/auth/session"
)

func TestCookieSecureModeParsing(t *testing.T) {
	if got := session.ParseCookieSecureMode(""); got != session.CookieSecureAuto {
		t.Fatalf("empty Parse = %q, want auto", got)
	}
	if got := session.ParseCookieSecureMode(" always "); got != session.CookieSecureMode(" always ") {
		t.Fatalf("Parse passthrough = %q", got)
	}
	if got, err := session.ValidateCookieSecureMode(""); err != nil || got != session.CookieSecureAuto {
		t.Fatalf("Validate empty = %q, %v", got, err)
	}
	if got, err := session.ValidateCookieSecureMode(" AUTO "); err != nil || got != session.CookieSecureAuto {
		t.Fatalf("Validate AUTO = %q, %v", got, err)
	}
	if got, err := session.ValidateCookieSecureMode("always"); err != nil || got != session.CookieSecureAlways {
		t.Fatalf("Validate always = %q, %v", got, err)
	}
	if _, err := session.ValidateCookieSecureMode("sometimes"); err == nil {
		t.Fatal("unrecognized mode must fail closed")
	}
}

func TestBrowserSessionSecretHash(t *testing.T) {
	if got := session.BrowserSessionSecretHash(""); got != "" {
		t.Fatalf("blank hash = %q, want empty", got)
	}
	if got := session.BrowserSessionSecretHash("  "); got != "" {
		t.Fatalf("whitespace hash = %q, want empty", got)
	}
	got := session.BrowserSessionSecretHash(" secret ")
	if !strings.HasPrefix(got, "sha256:") || len(got) != len("sha256:")+64 {
		t.Fatalf("hash = %q", got)
	}
	if session.BrowserSessionSecretHash("secret") != got {
		t.Fatal("hash must trim and be stable")
	}
}

func TestWriteAndClearBrowserSessionCookies(t *testing.T) {
	expires := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	// Secure host cookies under always mode.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	session.WriteBrowserSessionCookies(rec, req, session.CookieSecureAlways, "sess", "csrf", expires, 3600)
	cookies := rec.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("cookies = %d, want 2", len(cookies))
	}
	if cookies[0].Name != session.BrowserSessionCookieName || !cookies[0].Secure || !cookies[0].HttpOnly {
		t.Fatalf("session cookie = %+v", cookies[0])
	}
	if cookies[1].Name != session.BrowserSessionCSRFCookieName || cookies[1].HttpOnly {
		t.Fatalf("csrf cookie = %+v", cookies[1])
	}
	// Auto mode over plain-HTTP loopback relaxes Secure and uses bare names.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	session.WriteBrowserSessionCookies(rec, req, session.CookieSecureAuto, "sess", "csrf", expires, 3600)
	cookies = rec.Result().Cookies()
	if cookies[0].Name != session.BrowserSessionCookieNameInsecure || cookies[0].Secure {
		t.Fatalf("loopback cookie = %+v", cookies[0])
	}
	// Auto mode over plain-HTTP non-loopback keeps Secure.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	session.WriteBrowserSessionCookies(rec, req, session.CookieSecureAuto, "sess", "csrf", expires, 3600)
	cookies = rec.Result().Cookies()
	if !cookies[0].Secure {
		t.Fatalf("non-loopback plain-HTTP cookie must stay Secure, got %+v", cookies[0])
	}
	// Auto mode behind an https-forwarding proxy keeps Secure.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://localhost:8080/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	session.WriteBrowserSessionCookies(rec, req, session.CookieSecureAuto, "sess", "csrf", expires, 3600)
	cookies = rec.Result().Cookies()
	if !cookies[0].Secure || cookies[0].Name != session.BrowserSessionCookieName {
		t.Fatalf("forwarded-https cookie = %+v", cookies[0])
	}
	// Any non-auto mode (including empty via Parse default handled by caller)
	// is secure: empty mode != auto, so secure.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	session.WriteBrowserSessionCookies(rec, req, "", "sess", "csrf", expires, 3600)
	cookies = rec.Result().Cookies()
	if !cookies[0].Secure {
		t.Fatalf("empty-mode cookie = %+v, want Secure", cookies[0])
	}
	// maxAge <= 0 clears both variants of both cookies.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	session.WriteBrowserSessionCookies(rec, req, session.CookieSecureAuto, "sess", "csrf", expires, 0)
	cookies = rec.Result().Cookies()
	if len(cookies) != 4 {
		t.Fatalf("clear cookies = %d, want 4", len(cookies))
	}
	for _, c := range cookies {
		if c.Value != "" || c.MaxAge >= 0 {
			t.Fatalf("clear cookie = %+v", c)
		}
	}
}

func TestBrowserSessionAuthResponseFor(t *testing.T) {
	resp := session.BrowserSessionAuthResponseFor(auth.AuthContext{
		Mode:                     auth.AuthModeScoped,
		TenantID:                 " t1 ",
		RoleIDs:                  []string{" r1 ", "r1"},
		AllScopes:                true,
		ExternalProviderConfigID: "cfg-1",
	})
	if resp.Mode != auth.AuthModeBrowserSession {
		t.Fatalf("mode = %q, want browser_session promotion", resp.Mode)
	}
	if resp.TenantID != "t1" || len(resp.RoleIDs) != 1 {
		t.Fatalf("resp = %+v", resp)
	}
	normalized := session.NormalizeBrowserSessionAuthContext(auth.AuthContext{Mode: auth.AuthModeBrowserSession})
	if normalized.Mode != auth.AuthModeBrowserSession {
		t.Fatalf("browser mode rewritten to %q", normalized.Mode)
	}
	rec := session.BrowserSessionCreateRecord{SessionHash: "h"}
	if rec.SessionHash != "h" {
		t.Fatal("create record lost its hash")
	}
}

type fakePolicyStore struct {
	policy auth.SignInPolicy
	err    error
}

func (f fakePolicyStore) GetSignInPolicy(context.Context, string) (auth.SignInPolicy, error) {
	return f.policy, f.err
}

func TestResolveSessionTimeouts(t *testing.T) {
	idle, abs := session.ResolveSessionTimeouts(context.Background(), nil, "t1", time.Minute, time.Hour)
	if idle != time.Minute || abs != time.Hour {
		t.Fatalf("nil store = %v/%v", idle, abs)
	}
	idle, abs = session.ResolveSessionTimeouts(context.Background(), fakePolicyStore{}, "  ", time.Minute, time.Hour)
	if idle != time.Minute || abs != time.Hour {
		t.Fatalf("blank tenant = %v/%v", idle, abs)
	}
	idle, abs = session.ResolveSessionTimeouts(context.Background(), fakePolicyStore{err: errors.New("boom")}, "t1", time.Minute, time.Hour)
	if idle != time.Minute || abs != time.Hour {
		t.Fatalf("read failure = %v/%v, want defaults", idle, abs)
	}
	idle, abs = session.ResolveSessionTimeouts(context.Background(), fakePolicyStore{policy: auth.SignInPolicy{IdleTimeoutSeconds: 120, AbsoluteTimeoutSeconds: 3600}}, "t1", time.Minute, time.Hour)
	if idle != 2*time.Minute || abs != time.Hour {
		t.Fatalf("policy override = %v/%v", idle, abs)
	}
	// Idle longer than absolute clamps to absolute.
	idle, abs = session.ResolveSessionTimeouts(context.Background(), fakePolicyStore{policy: auth.SignInPolicy{IdleTimeoutSeconds: 7200, AbsoluteTimeoutSeconds: 3600}}, "t1", time.Minute, time.Hour)
	if idle != abs {
		t.Fatalf("clamp failed: idle %v abs %v", idle, abs)
	}
	// Zero policy fields keep defaults.
	idle, abs = session.ResolveSessionTimeouts(context.Background(), fakePolicyStore{}, "t1", time.Minute, time.Hour)
	if idle != time.Minute || abs != time.Hour {
		t.Fatalf("zero policy = %v/%v", idle, abs)
	}
	if session.DefaultBrowserSessionIdleTimeout != 30*time.Minute || session.DefaultBrowserSessionAbsoluteTimeout != 12*time.Hour {
		t.Fatal("session timeout defaults drifted")
	}
}

type fakeSessionStore struct{}

func (fakeSessionStore) CreateBrowserSession(context.Context, session.BrowserSessionCreateRecord) error {
	return nil
}
func (fakeSessionStore) RevokeBrowserSession(context.Context, string, time.Time) error { return nil }
func (fakeSessionStore) SwitchBrowserSessionWorkspace(context.Context, string, string, string, time.Time) (auth.AuthContext, bool, error) {
	return auth.AuthContext{}, false, nil
}

var _ session.BrowserSessionStore = fakeSessionStore{}
