// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func envelopeReq(target string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, target, nil)
	r.Header.Set("Accept", EnvelopeMIMEType)
	return r
}

func plainReq(target string) *http.Request {
	return httptest.NewRequest(http.MethodGet, target, nil)
}

func TestWriteJSONAndError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusOK, map[string]any{"a": 1})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"a":1`) {
		t.Fatalf("WriteJSON = %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	rec = httptest.NewRecorder()
	WriteError(rec, http.StatusNotFound, "gone")
	if !strings.Contains(rec.Body.String(), `"detail":"gone"`) {
		t.Fatalf("WriteError = %s", rec.Body.String())
	}
	if AcceptsEnvelope(nil) || AcceptsEnvelope(plainReq("/")) || !AcceptsEnvelope(envelopeReq("/")) {
		t.Error("AcceptsEnvelope mismatch")
	}
}

func TestWriteSuccessEnvelopeAndFields(t *testing.T) {
	data := map[string]any{"results": []map[string]any{{"id": 1, "body": "x"}}, "count": 1}
	rec := httptest.NewRecorder()
	WriteSuccess(rec, envelopeReq("/"), http.StatusOK, data, &TruthEnvelope{Level: TruthLevelExact})
	if !strings.Contains(rec.Body.String(), `"truth"`) {
		t.Fatalf("envelope body = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	WriteSuccess(rec, plainReq("/"), http.StatusOK, data, nil)
	if strings.Contains(rec.Body.String(), `"truth"`) {
		t.Fatalf("plain body must not carry truth: %s", rec.Body.String())
	}
	// Sparse fields projection keeps only the requested row field.
	rec = httptest.NewRecorder()
	WriteSuccess(rec, plainReq("/?fields=id"), http.StatusOK,
		map[string]any{"results": []any{map[string]any{"id": float64(1), "body": "x"}}}, nil)
	if strings.Contains(rec.Body.String(), "body") {
		t.Fatalf("fields projection kept unrequested field: %s", rec.Body.String())
	}
	// Invalid fields param answers 400 with an error envelope.
	rec = httptest.NewRecorder()
	WriteSuccess(rec, envelopeReq("/?fields=a..b"), http.StatusOK, data, nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad fields status = %d", rec.Code)
	}
	// Error statuses are not projected.
	rec = httptest.NewRecorder()
	WriteSuccess(rec, plainReq("/?fields=id"), http.StatusInternalServerError, data, nil)
	if rec.Code != 500 {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestWriteErrorEnvelopeRetryAfter(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteErrorEnvelope(rec, plainReq("/"), http.StatusServiceUnavailable, ReaderRetryableEnvelope("cap"))
	if rec.Header().Get("Retry-After") != "2" {
		t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
	rec = httptest.NewRecorder()
	WriteErrorEnvelope(rec, plainReq("/"), http.StatusServiceUnavailable,
		&ErrorEnvelope{Code: ErrorCodeBackendUnavailable, Message: "permanent"})
	if rec.Header().Get("Retry-After") != "" {
		t.Error("permanent 503 must not carry Retry-After")
	}
	rec = httptest.NewRecorder()
	WriteErrorEnvelope(rec, envelopeReq("/"), http.StatusTeapot, nil)
	if rec.Code != http.StatusTeapot {
		t.Fatalf("nil envelope status = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	WriteContractError(rec, envelopeReq("/"), http.StatusNotImplemented, "nope",
		ErrorCodeUnsupportedCapability, "cap", ProfileLocalLightweight, ProfileProduction)
	if !strings.Contains(rec.Body.String(), "unsupported_capability") {
		t.Fatalf("WriteContractError = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	WriteContractError(rec, plainReq("/"), http.StatusNotImplemented, "nope",
		ErrorCodeUnsupportedCapability, "cap", ProfileLocalLightweight, ProfileProduction)
	if !strings.Contains(rec.Body.String(), `"detail":"nope"`) {
		t.Fatalf("plain WriteContractError = %s", rec.Body.String())
	}
}

type limitBody struct {
	Name  string `json:"name"`
	Limit int    `json:"limit"`
}

func TestReadJSON(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","limit":3}`))
	var body limitBody
	if err := ReadJSON(r, &body); err != nil || body.Name != "a" || body.Limit != 3 {
		t.Fatalf("ReadJSON = %+v, %v", body, err)
	}
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"unknown":1}`))
	if err := ReadJSON(r, &body); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("unknown field err = %v", err)
	} else if UnknownFieldSuffix(err) == "" {
		t.Error("UnknownFieldSuffix must name the field")
	}
	if UnknownFieldSuffix(errors.New("boom")) != "" || UnknownFieldSuffix(nil) != "" {
		t.Error("UnknownFieldSuffix must be empty for other errors")
	}
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a"} {}`))
	if err := ReadJSON(r, &body); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("trailing err = %v", err)
	}
	r = httptest.NewRequest(http.MethodPost, "/", nil)
	r.Body = nil
	if err := ReadJSON(r, &body); err == nil {
		t.Error("nil body must error")
	}
	big := `{"name":"` + strings.Repeat("x", maxRequestBodyBytes) + `"}`
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(big))
	var maxErr *http.MaxBytesError
	if err := ReadJSON(r, &body); !errors.As(err, &maxErr) {
		t.Fatalf("oversized body err = %v, want MaxBytesError", err)
	}
}

func TestReadJSONPositiveLimit(t *testing.T) {
	for _, raw := range []string{`{"name":"a"}`, `{"name":"a","limit":null}`, `{"name":"a","limit":2}`} {
		r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(raw))
		var body limitBody
		if err := ReadJSONPositiveLimit(r, &body); err != nil {
			t.Errorf("ReadJSONPositiveLimit(%s) = %v", raw, err)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","limit":0}`))
	var body limitBody
	if err := ReadJSONPositiveLimit(r, &body); !errors.Is(err, ErrLimitBelowMinimum) {
		t.Fatalf("limit 0 err = %v", err)
	}
	r = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","limit":-1}`))
	if err := ReadJSONPositiveLimit(r, &body); !errors.Is(err, ErrLimitBelowMinimum) {
		t.Fatalf("limit -1 err = %v", err)
	}
	r = httptest.NewRequest(http.MethodPost, "/", nil)
	r.Body = nil
	if err := ReadJSONPositiveLimit(r, &body); err == nil {
		t.Error("nil body must error")
	}
}

func TestQueryParamHelpers(t *testing.T) {
	r := plainReq("/?limit=5&offset=2&q=hi")
	if QueryParam(r, "q") != "hi" || QueryParamInt(r, "limit", 9) != 5 || QueryParamInt(r, "absent", 9) != 9 {
		t.Error("query param helpers mismatch")
	}
	if QueryParamInt(plainReq("/?limit=x"), "limit", 7) != 7 {
		t.Error("non-numeric int param must use default")
	}
	r.SetPathValue("id", " abc ")
	if PathParam(r, "id") != "abc" {
		t.Error("PathParam must trim")
	}
	// Nil requests and nil URLs fall back instead of panicking.
	var nilReq *http.Request
	if QueryParam(nilReq, "q") != "" || QueryParamInt(nilReq, "limit", 9) != 9 || PathParam(nilReq, "id") != "" {
		t.Error("nil request helpers must fall back")
	}
	noURL := &http.Request{}
	if QueryParam(noURL, "q") != "" || QueryParamInt(noURL, "limit", 9) != 9 {
		t.Error("nil-URL request helpers must fall back")
	}
	rec := httptest.NewRecorder()
	if got, ok := ParseBoundedLimit(rec, plainReq("/"), 10, 100); !ok || got != 10 {
		t.Error("blank limit must use default")
	}
	if got, ok := ParseBoundedLimit(httptest.NewRecorder(), plainReq("/?limit=50"), 10, 100); !ok || got != 50 {
		t.Error("valid limit must parse")
	}
	rec = httptest.NewRecorder()
	if _, ok := ParseBoundedLimit(rec, plainReq("/?limit=500"), 10, 100); ok || rec.Code != 400 {
		t.Error("over-max limit must 400")
	}
	if got, ok := ParseOffset(httptest.NewRecorder(), plainReq("/")); !ok || got != 0 {
		t.Error("blank offset must be 0")
	}
	if got, ok := ParseOffset(httptest.NewRecorder(), plainReq("/?offset=3")); !ok || got != 3 {
		t.Error("offset must parse")
	}
	rec = httptest.NewRecorder()
	if _, ok := ParseOffset(rec, plainReq("/?offset=-1")); ok || rec.Code != 400 {
		t.Error("negative offset must 400")
	}
	if NextOffset(0, 10, false) != nil || NextOffset(0, 10, true) != 10 {
		t.Error("NextOffset mismatch")
	}
	if full, ok := ParseCatalogView(httptest.NewRecorder(), plainReq("/")); !ok || full {
		t.Error("blank view must be compact")
	}
	if full, ok := ParseCatalogView(httptest.NewRecorder(), plainReq("/?view=full")); !ok || !full {
		t.Error("full view must parse")
	}
	rec = httptest.NewRecorder()
	if _, ok := ParseCatalogView(rec, plainReq("/?view=wide")); ok || rec.Code != 400 {
		t.Error("bad view must 400")
	}
}

func TestRequireContextOverview(t *testing.T) {
	SetCapabilitySupport("platform_impact.context_overview", CapabilitySupport{ProductionMax: levelPtr(TruthLevelExact)})
	rec := httptest.NewRecorder()
	if !RequireContextOverview(rec, plainReq("/"), ProfileProduction, "ctx") {
		t.Error("production must pass the context gate")
	}
	rec = httptest.NewRecorder()
	if RequireContextOverview(rec, envelopeReq("/"), ProfileLocalLightweight, "ctx") || rec.Code != http.StatusNotImplemented {
		t.Fatalf("lightweight must be gated, code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGraphReadErrorMapping(t *testing.T) {
	cases := []struct {
		err    error
		status int
	}{
		{ErrGraphUnavailable, http.StatusServiceUnavailable},
		{fmt.Errorf("wrap: %w", ErrReaderStale), http.StatusServiceUnavailable},
		{fmt.Errorf("wrap: %w: %w", ErrReaderUnavailable, context.DeadlineExceeded), http.StatusServiceUnavailable},
		{ErrGraphReadDeadline, http.StatusGatewayTimeout},
		{fmt.Errorf("wrap: %w", ErrSnapshotExportUnqualified), http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		status, env, ok := GraphReadErrorEnvelope(tc.err, "cap.x")
		if !ok || status != tc.status || env.Capability != "cap.x" {
			t.Errorf("GraphReadErrorEnvelope(%v) = %d, %+v, %v", tc.err, status, env, ok)
		}
		rec := httptest.NewRecorder()
		if !WriteGraphReadError(rec, plainReq("/"), tc.err, "cap.x") || rec.Code != tc.status {
			t.Errorf("WriteGraphReadError(%v) code = %d", tc.err, rec.Code)
		}
	}
	// Permanent snapshot refusal carries no Retry-After; retryable ones do.
	rec := httptest.NewRecorder()
	WriteGraphReadError(rec, plainReq("/"), ErrSnapshotExportUnqualified, "cap")
	if rec.Header().Get("Retry-After") != "" {
		t.Error("snapshot refusal must not carry Retry-After")
	}
	rec = httptest.NewRecorder()
	WriteGraphReadError(rec, plainReq("/"), ErrGraphUnavailable, "cap")
	if rec.Header().Get("Retry-After") != "2" {
		t.Error("graph unavailable must carry Retry-After 2")
	}
	// Unmapped errors pass through untouched.
	rec = httptest.NewRecorder()
	if WriteGraphReadError(rec, plainReq("/"), errors.New("boom"), "cap") {
		t.Error("unmapped error must not be claimed")
	}
	if _, _, ok := GraphReadErrorEnvelope(errors.New("boom"), "cap"); ok {
		t.Error("unmapped error must not produce an envelope")
	}
	if !IsSnapshotExportRefused(fmt.Errorf("w: %w", ErrSnapshotExportUnqualified)) || IsSnapshotExportRefused(ErrGraphUnavailable) {
		t.Error("IsSnapshotExportRefused mismatch")
	}
	if !ReaderRetryableEnvelope("cap").Retryable() {
		t.Error("ReaderRetryableEnvelope must be retryable")
	}
	// A non-timeout reader-unavailable is NOT a fence verdict.
	if _, _, ok := GraphReadErrorEnvelope(ErrReaderUnavailable, "cap"); ok {
		t.Error("bare ErrReaderUnavailable must not map to retryable 503")
	}
}

type rejectErr struct{ msg string }

func (e rejectErr) Error() string                      { return "driver: " + e.msg }
func (e rejectErr) StatementRejection() (string, bool) { return e.msg, true }

func TestGraphStatementRejectionAndClassify(t *testing.T) {
	if msg, ok := GraphStatementRejection(fmt.Errorf("w: %w", rejectErr{"bad cypher"})); !ok || msg != "bad cypher" {
		t.Errorf("GraphStatementRejection = %q, %v", msg, ok)
	}
	if _, ok := GraphStatementRejection(errors.New("x")); ok {
		t.Error("plain error must not be a rejection")
	}
	if _, ok := GraphStatementRejection(nil); ok {
		t.Error("nil must not be a rejection")
	}
	ctx := context.Background()
	if ClassifyBoundedGraphReadError(ctx, nil) != nil {
		t.Error("nil must stay nil")
	}
	plain := errors.New("boom")
	if got := ClassifyBoundedGraphReadError(ctx, plain); !errors.Is(got, plain) || errors.Is(got, ErrGraphReadDeadline) {
		t.Error("live-context error must pass through")
	}
	if got := ClassifyBoundedGraphReadError(ctx, fmt.Errorf("w: %w", context.DeadlineExceeded)); !errors.Is(got, ErrGraphReadDeadline) {
		t.Error("deadline error must classify")
	}
	expired, cancel := context.WithTimeout(ctx, time.Nanosecond)
	defer cancel()
	time.Sleep(2 * time.Millisecond)
	if got := ClassifyBoundedGraphReadError(expired, plain); !errors.Is(got, ErrGraphReadDeadline) {
		t.Error("expired ctx must classify")
	}
	canceled, cancel2 := context.WithCancel(ctx)
	cancel2()
	if got := ClassifyBoundedGraphReadError(canceled, plain); errors.Is(got, ErrGraphReadDeadline) {
		t.Error("canceled ctx must not classify as deadline")
	}
	stale := fmt.Errorf("w: %w", ErrReaderStale)
	if got := ClassifyBoundedGraphReadError(expired, stale); !errors.Is(got, ErrReaderStale) || errors.Is(got, ErrGraphReadDeadline) {
		t.Error("fence verdict must pass through unchanged")
	}
	if got := ClassifyBoundedGraphReadError(ctx, ErrGraphUnavailable); !errors.Is(got, ErrGraphUnavailable) {
		t.Error("graph sentinel must pass through")
	}
	// Non-retryable verdict through the reassigned mapper keeps Retry-After off.
	orig := mapGraphReadError
	defer func() { mapGraphReadError = orig }()
	mapGraphReadError = func(error) (graphReadHTTPError, bool) {
		return graphReadHTTPError{status: http.StatusServiceUnavailable, code: ErrorCodeBackendUnavailable, message: "perm"}, true
	}
	rec := httptest.NewRecorder()
	WriteGraphReadError(rec, plainReq("/"), errors.New("x"), "cap")
	if rec.Header().Get("Retry-After") != "" {
		t.Error("non-retryable 503 must not carry Retry-After")
	}
}

type fakePolicy struct {
	url, scope string
	ok         bool
}

func (p fakePolicy) OAuthChallenge(context.Context) (string, string, bool) {
	return p.url, p.scope, p.ok
}

func TestUnauthorizedAndIdentity(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteUnauthorized(rec, plainReq("/"))
	if rec.Code != 401 || rec.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("WriteUnauthorized = %d %q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
	var plainBody map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &plainBody); err != nil || plainBody["error_code"] != "unauthenticated" {
		t.Fatalf("plain 401 body = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r := envelopeReq("/")
	r.Header.Set("X-Correlation-ID", "corr-1")
	WriteUnauthorized(rec, r)
	if !strings.Contains(rec.Body.String(), "corr-1") {
		t.Fatalf("envelope 401 must carry correlation id: %s", rec.Body.String())
	}
	if DocumentationCorrelationID(plainReq("/")) == "" {
		t.Error("generated correlation id must be non-empty")
	}
	r2 := plainReq("/")
	r2.Header.Set("X-Request-ID", " req-9 ")
	if DocumentationCorrelationID(r2) != "req-9" {
		t.Error("X-Request-ID fallback must be trimmed")
	}
	// OAuth challenge variants.
	if got := OAuthWWWAuthenticateChallengeForRequest(context.Background()); got != "Bearer" {
		t.Errorf("no policy = %q", got)
	}
	ctx := context.WithValue(context.Background(), oauthChallengeContextKey{}, fakePolicy{"https://idp/meta", "read", true})
	if got := OAuthWWWAuthenticateChallengeForRequest(ctx); got != `Bearer resource_metadata="https://idp/meta", scope="read"` {
		t.Errorf("oauth challenge = %q", got)
	}
	ctx = context.WithValue(context.Background(), oauthChallengeContextKey{}, fakePolicy{"", "read", true})
	if got := OAuthWWWAuthenticateChallengeForRequest(ctx); got != "Bearer" {
		t.Errorf("empty metadata = %q", got)
	}
	ctx = context.WithValue(context.Background(), oauthChallengeContextKey{}, fakePolicy{"https://idp/meta", "", false})
	if got := OAuthWWWAuthenticateChallengeForRequest(ctx); got != "Bearer" {
		t.Errorf("disabled policy = %q", got)
	}
	ctx = context.WithValue(context.Background(), oauthChallengeContextKey{}, fakePolicy{"bad\"url", "", true})
	if got := OAuthWWWAuthenticateChallengeForRequest(ctx); got != "Bearer" {
		t.Errorf("delimiter url = %q", got)
	}
	base := plainReq("/")
	if RequestWithOAuthChallenge(base, nil) != base {
		t.Error("nil policy must return request unchanged")
	}
	wrapped := RequestWithOAuthChallenge(base, fakePolicy{"https://idp/m", "", true})
	if OAuthWWWAuthenticateChallengeForRequest(wrapped.Context()) != `Bearer resource_metadata="https://idp/m"` {
		t.Error("wrapped request must carry the policy")
	}
	// Identity-store 503.
	rec = httptest.NewRecorder()
	WriteIdentityStoreUnavailable(rec, plainReq("/"))
	if rec.Code != 503 || rec.Header().Get("Retry-After") != "2" || rec.Header().Get("WWW-Authenticate") != "" {
		t.Fatalf("identity 503 = %d retry=%q www=%q", rec.Code, rec.Header().Get("Retry-After"), rec.Header().Get("WWW-Authenticate"))
	}
	if !IdentityStoreUnavailableEnvelope().Retryable() {
		t.Error("identity envelope must be retryable")
	}
	// Permission denied.
	rec = httptest.NewRecorder()
	WritePermissionDenied(rec, "cap.y")
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "permission_denied") {
		t.Fatalf("WritePermissionDenied = %d %s", rec.Code, rec.Body.String())
	}
}
