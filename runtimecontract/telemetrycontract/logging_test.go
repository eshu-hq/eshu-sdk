// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

func TestNewLoggerOutputsJSON(t *testing.T) {
	var buf bytes.Buffer

	b, err := NewBootstrap("test-service")
	require.NoError(t, err)

	logger := NewLoggerWithWriter(b, "api", "api", &buf)

	logger.Info("test message", slog.String("key", "value"))

	output := buf.String()
	require.NotEmpty(t, output)

	// Parse as JSON
	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(output), &logEntry)
	require.NoError(t, err, "output should be valid JSON")

	// Verify unified field names
	assert.Equal(t, "test-service", logEntry["service_name"])
	assert.Equal(t, "eshu", logEntry["service_namespace"])
	assert.Equal(t, "test message", logEntry["message"])
	assert.Equal(t, "value", logEntry["key"])

	// Verify renamed fields are absent
	_, hasMsg := logEntry["msg"]
	assert.False(t, hasMsg, "legacy 'msg' key should not be present")
	_, hasLevel := logEntry["level"]
	assert.False(t, hasLevel, "legacy 'level' key should not be present")
	_, hasTime := logEntry["time"]
	assert.False(t, hasTime, "legacy 'time' key should not be present")

	// Verify unified field names are present
	assert.NotEmpty(t, logEntry["timestamp"], "timestamp should be present")
	assert.Equal(t, "INFO", logEntry["severity_text"])
	assert.Equal(t, "api", logEntry["component"])
	assert.Equal(t, "api", logEntry["runtime_role"])
}

func TestTraceHandlerInjectsTraceIDAndSeverityNumber(t *testing.T) {
	var buf bytes.Buffer

	b, err := NewBootstrap("test-service")
	require.NoError(t, err)
	logger := NewLoggerWithWriter(b, "collector", "ingester", &buf)

	// Create mock span context
	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	require.NoError(t, err)
	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	require.NoError(t, err)

	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), spanCtx)

	logger.InfoContext(ctx, "test with trace")

	output := buf.String()
	require.NotEmpty(t, output)

	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(output), &logEntry)
	require.NoError(t, err)

	// Verify trace context was injected
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", logEntry["trace_id"])
	assert.Equal(t, "00f067aa0ba902b7", logEntry["span_id"])

	// Verify severity_number is injected when span context is active
	assert.Equal(t, float64(9), logEntry["severity_number"], "INFO should map to severity_number 9")
}

func TestTraceHandlerNoSpanOmitsTraceID(t *testing.T) {
	var buf bytes.Buffer

	b, err := NewBootstrap("test-service")
	require.NoError(t, err)
	logger := NewLoggerWithWriter(b, "api", "api", &buf)

	// Log without span context
	logger.InfoContext(context.Background(), "test without trace")

	output := buf.String()
	require.NotEmpty(t, output)

	var logEntry map[string]interface{}
	err = json.Unmarshal([]byte(output), &logEntry)
	require.NoError(t, err)

	// Verify trace fields are absent
	_, hasTraceID := logEntry["trace_id"]
	_, hasSpanID := logEntry["span_id"]
	assert.False(t, hasTraceID, "trace_id should not be present without span context")
	assert.False(t, hasSpanID, "span_id should not be present without span context")
}

func TestSeverityNumberMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		logFn    func(*slog.Logger, context.Context)
		expected float64
	}{
		{"DEBUG maps to 5", func(l *slog.Logger, ctx context.Context) { l.DebugContext(ctx, "d") }, 5},
		{"INFO maps to 9", func(l *slog.Logger, ctx context.Context) { l.InfoContext(ctx, "i") }, 9},
		{"WARN maps to 13", func(l *slog.Logger, ctx context.Context) { l.WarnContext(ctx, "w") }, 13},
		{"ERROR maps to 17", func(l *slog.Logger, ctx context.Context) { l.ErrorContext(ctx, "e") }, 17},
	}

	// Create a valid span context so severity_number is injected.
	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), spanCtx)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			b, err := NewBootstrap("test-service")
			require.NoError(t, err)

			handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
				Level:       slog.LevelDebug,
				ReplaceAttr: unifiedReplaceAttr,
			})
			tracingHandler := &TraceHandler{inner: handler}
			logger := slog.New(tracingHandler)
			_ = b // bootstrap not needed for this sub-test

			tc.logFn(logger, ctx)

			var logEntry map[string]interface{}
			err = json.Unmarshal(buf.Bytes(), &logEntry)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, logEntry["severity_number"])
		})
	}
}

func TestEventAttr(t *testing.T) {
	t.Parallel()

	attr := EventAttr("http.request.completed")
	assert.Equal(t, "event_name", attr.Key)
	assert.Equal(t, "http.request.completed", attr.Value.String())
}

func TestNewPhaseConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "query", PhaseQuery)
	assert.Equal(t, "serve", PhaseServe)
}

func TestScopeAttrs(t *testing.T) {
	attrs := ScopeAttrs("scope-123", "gen-456", "git")

	require.Len(t, attrs, 3)

	// Convert to map for easier assertion
	attrMap := make(map[string]string)
	for _, attr := range attrs {
		attrMap[attr.Key] = attr.Value.String()
	}

	assert.Equal(t, "scope-123", attrMap[LogKeyScopeID])
	assert.Equal(t, "gen-456", attrMap[LogKeyGenerationID])
	assert.Equal(t, "git", attrMap[LogKeySourceSystem])
}

func TestDomainAttrs(t *testing.T) {
	attrs := DomainAttrs("repository", "org/repo")

	require.Len(t, attrs, 2)

	// Convert to map for easier assertion
	attrMap := make(map[string]string)
	for _, attr := range attrs {
		attrMap[attr.Key] = attr.Value.String()
	}

	assert.Equal(t, "repository", attrMap[LogKeyDomain])
	assert.Equal(t, "org/repo", attrMap[LogKeyPartitionKey])
}

func TestAcceptanceAttrs(t *testing.T) {
	attrs := AcceptanceAttrs("scope-1", "unit-2", "run-3", "gen-4")

	require.Len(t, attrs, 4)

	attrMap := make(map[string]string)
	for _, attr := range attrs {
		attrMap[attr.Key] = attr.Value.String()
	}

	assert.Equal(t, "scope-1", attrMap[LogKeyAcceptanceScopeID])
	assert.Equal(t, "unit-2", attrMap[LogKeyAcceptanceUnitID])
	assert.Equal(t, "run-3", attrMap[LogKeyAcceptanceSourceRunID])
	assert.Equal(t, "gen-4", attrMap[LogKeyAcceptanceGenerationID])
}

func TestAcceptanceStaleCountAttr(t *testing.T) {
	attr := AcceptanceStaleCountAttr(7)
	assert.Equal(t, LogKeyAcceptanceStaleCount, attr.Key)
	assert.Equal(t, int64(7), attr.Value.Int64())
}

func TestTraceHandlerWithAttrs(t *testing.T) {
	var buf bytes.Buffer

	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: unifiedReplaceAttr,
	})
	tracingHandler := &TraceHandler{inner: handler}

	// Add attributes via WithAttrs
	withAttrs := tracingHandler.WithAttrs([]slog.Attr{
		slog.String("request_id", "req-123"),
	})

	logger := slog.New(withAttrs)
	logger.Info("test message")

	output := buf.String()
	var logEntry map[string]interface{}
	err := json.Unmarshal([]byte(output), &logEntry)
	require.NoError(t, err)

	assert.Equal(t, "req-123", logEntry["request_id"])
}

func TestPhaseAttr(t *testing.T) {
	t.Parallel()

	phases := []string{
		PhaseDiscovery,
		PhaseParsing,
		PhaseEmission,
		PhaseProjection,
		PhaseReduction,
		PhaseShared,
		PhaseQuery,
		PhaseServe,
	}

	for _, phase := range phases {
		attr := PhaseAttr(phase)
		assert.Equal(t, LogKeyPipelinePhase, attr.Key)
		assert.Equal(t, phase, attr.Value.String())
	}
}

func TestFailureClassAttr(t *testing.T) {
	t.Parallel()

	attr := FailureClassAttr("commit_failure")
	assert.Equal(t, LogKeyFailureClass, attr.Key)
	assert.Equal(t, "commit_failure", attr.Value.String())
}

func TestTraceHandlerWithGroup(t *testing.T) {
	var buf bytes.Buffer

	handler := slog.NewJSONHandler(&buf, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: unifiedReplaceAttr,
	})
	tracingHandler := &TraceHandler{inner: handler}

	grouped := tracingHandler.WithGroup("test_group")
	logger := slog.New(grouped)
	logger.Info("test message", slog.String("inner_key", "inner_value"))

	output := buf.String()
	require.NotEmpty(t, output)

	// Verify output contains grouped structure
	assert.True(t, strings.Contains(output, "test_group"))
}

func TestTraceHandlerWithAttrsDoesNotAliasSiblings(t *testing.T) {
	t.Parallel()

	// Build a parent handler whose internal attrs slice has spare capacity
	// (3 elements via chained WithAttrs grows capacity past len) so an
	// unclamped append in WithAttrs overwrites sibling child attributes.
	var bufA, bufB bytes.Buffer
	base := &TraceHandler{
		inner: slog.NewJSONHandler(&bufA, &slog.HandlerOptions{Level: slog.LevelInfo, ReplaceAttr: unifiedReplaceAttr}),
	}
	parentA := base.
		WithAttrs([]slog.Attr{slog.String("a", "1")}).
		WithAttrs([]slog.Attr{slog.String("b", "2"), slog.String("c", "3")})
	childA1 := parentA.WithAttrs([]slog.Attr{slog.String("sibling", "first")})
	childA2 := parentA.WithAttrs([]slog.Attr{slog.String("sibling", "second")})

	slog.New(childA1).Info("from first")
	var entry1 map[string]any
	require.NoError(t, json.Unmarshal(bufA.Bytes(), &entry1))
	assert.Equal(t, "1", entry1["a"])
	assert.Equal(t, "2", entry1["b"])
	assert.Equal(t, "3", entry1["c"])
	assert.Equal(t, "first", entry1["sibling"])

	bufA.Reset()
	slog.New(childA2).Info("from second")
	var entry2 map[string]any
	require.NoError(t, json.Unmarshal(bufA.Bytes(), &entry2))
	assert.Equal(t, "second", entry2["sibling"])

	// Mutating the caller's slice after WithAttrs must not leak into handlers.
	callerAttrs := []slog.Attr{slog.String("service", "eshu")}
	bufB.Reset()
	fromCaller := (&TraceHandler{
		inner: slog.NewJSONHandler(&bufB, &slog.HandlerOptions{Level: slog.LevelInfo, ReplaceAttr: unifiedReplaceAttr}),
	}).WithAttrs(callerAttrs)
	callerAttrs[0] = slog.String("service", "mutated")
	slog.New(fromCaller).Info("after caller mutation")
	var entryCaller map[string]any
	require.NoError(t, json.Unmarshal(bufB.Bytes(), &entryCaller))
	assert.Equal(t, "eshu", entryCaller["service"])

	// Separate children derived via NewLoggerWithWriter.With must also stay isolated.
	bufB.Reset()
	b, err := NewBootstrap("test-service")
	require.NoError(t, err)
	root := NewLoggerWithWriter(b, "api", "api", &bufB).With(slog.String("k1", "v1"))
	logger1 := root.With(slog.String("worker", "alpha"))
	logger2 := root.With(slog.String("worker", "beta"))

	logger1.Info("msg1")
	var line1 map[string]any
	require.NoError(t, json.Unmarshal(bufB.Bytes(), &line1))
	assert.Equal(t, "alpha", line1["worker"])

	bufB.Reset()
	logger2.Info("msg2")
	var line2 map[string]any
	require.NoError(t, json.Unmarshal(bufB.Bytes(), &line2))
	assert.Equal(t, "beta", line2["worker"])
}

func TestTraceHandlerWithGroupEmitsTopLevelTraceFields(t *testing.T) {
	t.Parallel()

	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	require.NoError(t, err)
	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	require.NoError(t, err)
	ctx := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	}))

	b, err := NewBootstrap("test-service")
	require.NoError(t, err)

	t.Run("single group keeps trace and base attrs top-level", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := NewLoggerWithWriter(b, "collector", "ingester", &buf)
		grouped := logger.WithGroup("http").With(slog.String("method", "GET"))
		grouped.InfoContext(ctx, "request handled", slog.Int("status", 200))

		var entry map[string]any
		require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

		assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", entry["trace_id"])
		assert.Equal(t, "00f067aa0ba902b7", entry["span_id"])
		assert.Equal(t, float64(9), entry["severity_number"])
		assert.Equal(t, "test-service", entry["service_name"])
		assert.Equal(t, "eshu", entry["service_namespace"])
		assert.Equal(t, "collector", entry["component"])
		assert.Equal(t, "ingester", entry["runtime_role"])

		httpGroup, ok := entry["http"].(map[string]any)
		require.True(t, ok, "expected http group object, got %T (%v)", entry["http"], entry)
		assert.Equal(t, "GET", httpGroup["method"])
		assert.Equal(t, float64(200), httpGroup["status"])
		assert.NotContains(t, httpGroup, "trace_id")
		assert.NotContains(t, httpGroup, "span_id")
		assert.NotContains(t, httpGroup, "severity_number")
		assert.NotContains(t, httpGroup, "service_name")
	})

	t.Run("nested groups preserve hierarchy and top-level trace fields", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := NewLoggerWithWriter(b, "api", "serve", &buf)
		nested := logger.
			WithGroup("http").
			With(slog.String("method", "POST")).
			WithGroup("tls").
			With(slog.String("version", "1.3"))
		nested.WarnContext(ctx, "tls detail", slog.Bool("resumed", true))

		var entry map[string]any
		require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

		assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", entry["trace_id"])
		assert.Equal(t, "00f067aa0ba902b7", entry["span_id"])
		assert.Equal(t, float64(13), entry["severity_number"])
		assert.Equal(t, "test-service", entry["service_name"])

		httpGroup, ok := entry["http"].(map[string]any)
		require.True(t, ok, "expected http group")
		assert.Equal(t, "POST", httpGroup["method"])
		assert.NotContains(t, httpGroup, "trace_id")

		tlsGroup, ok := httpGroup["tls"].(map[string]any)
		require.True(t, ok, "expected nested tls group")
		assert.Equal(t, "1.3", tlsGroup["version"])
		assert.Equal(t, true, tlsGroup["resumed"])
		assert.NotContains(t, tlsGroup, "trace_id")
		assert.NotContains(t, tlsGroup, "span_id")
		assert.NotContains(t, tlsGroup, "severity_number")
	})

	t.Run("empty group omits group key while emitting top-level trace fields", func(t *testing.T) {
		t.Parallel()
		var buf bytes.Buffer
		logger := NewLoggerWithWriter(b, "api", "serve", &buf)
		logger.WithGroup("empty").InfoContext(ctx, "no group attrs")

		var entry map[string]any
		require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))

		assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", entry["trace_id"])
		assert.Equal(t, "00f067aa0ba902b7", entry["span_id"])
		assert.Equal(t, float64(9), entry["severity_number"])
		assert.NotContains(t, entry, "empty")
	})
}

func TestTraceHandlerConcurrentUseRaceFree(t *testing.T) {
	t.Parallel()
	b, err := NewBootstrap("test-service")
	require.NoError(t, err)
	root := NewLoggerWithWriter(b, "api", "serve", io.Discard)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			child := root.With("worker", id).WithGroup("req").With("idx", id)
			child.InfoContext(context.Background(), "concurrent")
		}(i)
	}
	wg.Wait()
}
