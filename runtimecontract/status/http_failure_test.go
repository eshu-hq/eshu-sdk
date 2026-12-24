// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package status

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// renderFailureCanary is backend-style text a renderer error could carry. It
// must reach the operator log and never the response body.
const renderFailureCanary = "pq: password authentication failed for user eshu_admin at db.internal:5432"

// emptySnapshotReader is the smallest Reader that lets LoadReport succeed so
// the request reaches the render step.
type emptySnapshotReader struct{}

func (emptySnapshotReader) ReadStatusSnapshot(context.Context, time.Time) (RawSnapshot, error) {
	return RawSnapshot{}, nil
}

func (emptySnapshotReader) ReadStatusSnapshotFiltered(
	context.Context,
	time.Time,
	SnapshotSelection,
) (RawSnapshot, error) {
	return RawSnapshot{}, nil
}

// TestServeHTTPRenderFailureHidesBackendText drives the real HTTP handler
// through the unexported render seam. The renderer branch in serveHTTP is not
// reachable through data at runtimecontract v0.1.0-rc.1 (issue #152), so the
// seam is the only way to prove the response never carries renderer error
// text while the error still reaches the server-side log.
//
// It swaps the process default logger, so it must not run in parallel.
func TestServeHTTPRenderFailureHidesBackendText(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	handler, err := NewHTTPHandler(emptySnapshotReader{}, HTTPHandlerOptions{
		Now: func() time.Time { return time.Date(2026, 4, 12, 16, 0, 0, 0, time.UTC) },
		render: func(Report, string) ([]byte, string, error) {
			return nil, "", errors.New(renderFailureCanary)
		},
	})
	if err != nil {
		t.Fatalf("NewHTTPHandler() error = %v, want nil", err)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/admin/status?format=json", nil))

	if got, want := recorder.Code, http.StatusInternalServerError; got != want {
		t.Fatalf("ServeHTTP() status = %d, want %d", got, want)
	}
	// WriteReadFailure writes through http.Error: the fixed message plus one
	// newline, as text/plain.
	if got, want := recorder.Body.String(), RenderFailureMessage+"\n"; got != want {
		t.Fatalf("ServeHTTP() body = %q, want %q", got, want)
	}
	if strings.Contains(recorder.Body.String(), renderFailureCanary) ||
		strings.Contains(recorder.Body.String(), "password") {
		t.Fatalf("ServeHTTP() body = %q leaks renderer error text", recorder.Body.String())
	}
	logged := logs.String()
	if !strings.Contains(logged, RenderFailureMessage) {
		t.Errorf("server log = %q, want the %q message", logged, RenderFailureMessage)
	}
	if !strings.Contains(logged, "password authentication failed") {
		t.Errorf("server log = %q, want the renderer error kept server-side", logged)
	}
	if !strings.Contains(logged, "/admin/status") {
		t.Errorf("server log = %q, want the request path", logged)
	}
}
