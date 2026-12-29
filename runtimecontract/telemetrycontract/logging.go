// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Structured JSON logging with trace correlation, ported from core
// go/internal/telemetry/logging.go.
package telemetrycontract

import (
	"context"
	"io"
	"log/slog"
	"os"
	"slices"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// unifiedReplaceAttr renames the built-in slog keys to match the platform's
// canonical Go logging schema.
func unifiedReplaceAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}
	switch a.Key {
	case slog.TimeKey:
		a.Key = "timestamp"
		if t, ok := a.Value.Any().(time.Time); ok {
			a.Value = slog.StringValue(t.UTC().Format(time.RFC3339Nano))
		}
	case slog.LevelKey:
		a.Key = "severity_text"
	case slog.MessageKey:
		a.Key = "message"
	}
	return a
}

// NewLogger creates a JSON logger with base service attributes following the
// unified logging standard.
func NewLogger(b Bootstrap, component, runtimeRole string) *slog.Logger {
	return NewLoggerWithWriter(b, component, runtimeRole, os.Stderr)
}

// NewLoggerWithWriter creates a JSON logger with base service attributes and
// writes records to the provided destination.
func NewLoggerWithWriter(b Bootstrap, component, runtimeRole string, writer io.Writer) *slog.Logger {
	output := io.Writer(os.Stderr)
	if writer != nil {
		output = writer
	}

	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: unifiedReplaceAttr,
	})

	tracingHandler := &TraceHandler{inner: handler}

	logger := slog.New(tracingHandler).With(
		slog.String("service_name", b.ServiceName),
		slog.String("service_namespace", b.ServiceNamespace),
		slog.String("component", component),
		slog.String("runtime_role", runtimeRole),
	)

	return logger
}

// EventAttr returns an event_name attribute for structured logging.
func EventAttr(name string) slog.Attr {
	return slog.String("event_name", name)
}

// severityNumber maps slog levels to OTEL severity numbers.
func severityNumber(level slog.Level) int {
	switch {
	case level < slog.LevelInfo:
		return 5 // DEBUG
	case level < slog.LevelWarn:
		return 9 // INFO
	case level < slog.LevelError:
		return 13 // WARN
	default:
		return 17 // ERROR
	}
}

// traceAttrNode forms an immutable parent-linked chain of WithAttrs and
// WithGroup scopes. Keeping groups out of inner ensures trace_id, span_id, and
// severity_number are always emitted at the top level of canonical JSON records,
// while cloning attrs per node prevents sibling child loggers from aliasing
// backing arrays.
type traceAttrNode struct {
	parent *traceAttrNode
	group  string
	attrs  []slog.Attr
}

// TraceHandler wraps an slog.Handler and injects trace_id, span_id, and
// severity_number at the top level of every log record when an OTEL span
// context is active, even when WithGroup is used.
type TraceHandler struct {
	inner slog.Handler
	node  *traceAttrNode
}

// Enabled reports whether the handler handles records at the given level.
func (h *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

// Handle processes a log record, injecting trace context and severity number
// at the top level when a valid span is active, and nesting any WithGroup
// scopes and attributes beneath their respective group keys.
func (h *TraceHandler) Handle(ctx context.Context, record slog.Record) error {
	current := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(a slog.Attr) bool {
		if !a.Equal(slog.Attr{}) {
			current = append(current, a)
		}
		return true
	})

	for n := h.node; n != nil; n = n.parent {
		if n.group != "" {
			if len(current) > 0 {
				current = []slog.Attr{{
					Key:   n.group,
					Value: slog.GroupValue(current...),
				}}
			}
			continue
		}
		if len(n.attrs) > 0 {
			merged := make([]slog.Attr, 0, len(n.attrs)+len(current))
			merged = append(merged, n.attrs...)
			merged = append(merged, current...)
			current = merged
		}
	}

	out := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	spanCtx := trace.SpanContextFromContext(ctx)
	if spanCtx.IsValid() {
		out.AddAttrs(
			slog.String("trace_id", spanCtx.TraceID().String()),
			slog.String("span_id", spanCtx.SpanID().String()),
			slog.Int("severity_number", severityNumber(record.Level)),
		)
	}
	if len(current) > 0 {
		out.AddAttrs(current...)
	}

	return h.inner.Handle(ctx, out)
}

// WithAttrs returns a new handler with a cloned copy of the given attributes
// added at the current group depth.
func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	cloned := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		if !a.Equal(slog.Attr{}) {
			cloned = append(cloned, a)
		}
	}
	if len(cloned) == 0 {
		return h
	}
	return &TraceHandler{
		inner: h.inner,
		node: &traceAttrNode{
			parent: h.node,
			attrs:  slices.Clip(cloned),
		},
	}
}

// WithGroup returns a new handler that nests subsequent attributes and record
// fields under name while keeping trace_id, span_id, and severity_number at the
// top level.
func (h *TraceHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	return &TraceHandler{
		inner: h.inner,
		node: &traceAttrNode{
			parent: h.node,
			group:  name,
		},
	}
}

// ScopeAttrs returns common scope attributes for structured logging.
func ScopeAttrs(scopeID, generationID, sourceSystem string) []slog.Attr {
	return []slog.Attr{
		slog.String(LogKeyScopeID, scopeID),
		slog.String(LogKeyGenerationID, generationID),
		slog.String(LogKeySourceSystem, sourceSystem),
	}
}

// DomainAttrs returns domain attributes for structured logging.
func DomainAttrs(domain, partitionKey string) []slog.Attr {
	return []slog.Attr{
		slog.String(LogKeyDomain, domain),
		slog.String(LogKeyPartitionKey, partitionKey),
	}
}

// AcceptanceAttrs returns acceptance-specific structured logging attributes.
func AcceptanceAttrs(scopeID, unitID, sourceRunID, generationID string) []slog.Attr {
	return []slog.Attr{
		slog.String(LogKeyAcceptanceScopeID, scopeID),
		slog.String(LogKeyAcceptanceUnitID, unitID),
		slog.String(LogKeyAcceptanceSourceRunID, sourceRunID),
		slog.String(LogKeyAcceptanceGenerationID, generationID),
	}
}

// GitHub Actions reaper diagnostics aggregate bounded transition counts.
// Neither key carries delivery or repository identity.
const (
	// LogKeyCICDActionsRequeued counts expired leases returned to the queue.
	LogKeyCICDActionsRequeued = "ci_cd_run.actions_reap_requeued"
	// LogKeyCICDActionsExhausted counts claims failed after the attempt budget.
	LogKeyCICDActionsExhausted = "ci_cd_run.actions_reap_exhausted"
)

// File-group diagnostic keys are emitted only by the opt-in NornicDB
// files-phase probe. IDs and indices correlate attempts within one process;
// template IDs and outcomes use closed vocabularies. None carries query text,
// parameters, file paths, or raw driver errors.
const (
	// LogKeyFileGroupCallID correlates one process-local ExecuteGroup call.
	LogKeyFileGroupCallID = "group_call_id"
	// LogKeyFileGroupAttempt counts managed transaction callback invocations.
	LogKeyFileGroupAttempt = "attempt"
	// LogKeyFileGroupStatementIndex is the one-based position in a callback.
	LogKeyFileGroupStatementIndex = "statement_index"
	// LogKeyFileGroupStatementCount is the fixed group size.
	LogKeyFileGroupStatementCount = "statement_count"
	// LogKeyFileGroupTemplateID names one of six fixed File Cypher templates.
	LogKeyFileGroupTemplateID = "template_id"
	// LogKeyFileGroupRowCount is the number of rows passed to one statement.
	LogKeyFileGroupRowCount = "row_count"
	// LogKeyFileGroupRunDuration measures tx.Run wall time in seconds.
	LogKeyFileGroupRunDuration = "run_duration_s"
	// LogKeyFileGroupConsumeDuration measures Result.Consume wall time when called.
	LogKeyFileGroupConsumeDuration = "consume_duration_s"
	// LogKeyFileGroupOutcome is a closed statement or group result.
	LogKeyFileGroupOutcome = "outcome"
	// LogKeyFileGroupAttempts counts callbacks observed before ExecuteWrite returned.
	LogKeyFileGroupAttempts = "attempts"
	// LogKeyFileGroupDuration measures the whole ExecuteWrite call in seconds.
	LogKeyFileGroupDuration = "duration_s"
	// LogKeyFileGroupPostCallbackDuration measures time after a successful callback.
	LogKeyFileGroupPostCallbackDuration = "post_callback_duration_s"
)

// Pipeline phase constants for structured log correlation across the full
// ingestion pipeline. Every log line should carry one of these so operators
// can filter by phase when tracing end-to-end.
const (
	PhaseDiscovery  = "discovery"  // repo selection and scope assignment
	PhaseParsing    = "parsing"    // file parse, snapshot, content extraction
	PhaseEmission   = "emission"   // fact envelope creation and durable commit
	PhaseProjection = "projection" // fact-to-graph/content projection
	PhaseReduction  = "reduction"  // reducer intent execution
	PhaseShared     = "shared"     // shared projection partition processing
	PhaseQuery      = "query"      // read-path query operations
	PhaseServe      = "serve"      // API/MCP request handling
)

// PhaseAttr returns a pipeline_phase attribute for structured logging.
func PhaseAttr(phase string) slog.Attr {
	return slog.String(LogKeyPipelinePhase, phase)
}

// FailureClassAttr returns a failure_class attribute for structured logging.
func FailureClassAttr(class string) slog.Attr {
	return slog.String(LogKeyFailureClass, class)
}

// LogDroppedLeaseRenewalError records a partition lease renewal error that a
// heartbeat drops because it stopped while the renewal was in flight.
// The error changes no lease state, so the line is INFO and counts no missed
// heartbeat. A refused renewal is not an error and must not be passed here. A
// nil logger logs nothing.
func LogDroppedLeaseRenewalError(
	ctx context.Context,
	logger *slog.Logger,
	phase string,
	domain string,
	partitionID int,
	partitionCount int,
	leaseOwner string,
	err error,
) {
	if logger == nil {
		return
	}
	logger.InfoContext(
		ctx,
		"dropped late partition lease renewal error after heartbeat stop",
		slog.String(LogKeyDomain, domain),
		slog.Int("partition_id", partitionID),
		slog.Int("partition_count", partitionCount),
		slog.String("lease_owner", leaseOwner),
		slog.Any("error", err),
		PhaseAttr(phase),
	)
}

// AcceptanceStaleCountAttr returns a stale count for acceptance logs: the
// stale intents the shared-projection lane filtered out, or (from the
// acceptance writer) the acceptance writes the advance-only upsert
// skipped because the stored generation was newer.
func AcceptanceStaleCountAttr(count int) slog.Attr {
	return slog.Int(LogKeyAcceptanceStaleCount, count)
}

// LogKeyFencingToken is the database-issued fencing token a supply-chain impact
// pass drew before its evidence load. It is an integer ordering value
// that carries no repository, package or customer data; operators compare it with
// the highest token in supply_chain_impact_write_admission to diagnose a
// persistently superseded scope.
const LogKeyFencingToken = "fencing_token"

// LogKeyRefreshSkipReason is the closed reason the ingestion store skipped a
// refresh without storing a generation: one of RefreshSkipReasons. It
// accompanies LogKeyRefreshSkipped on the skip log line.
const LogKeyRefreshSkipReason = "refresh_skip_reason"

// LogKeySkipRetract reports whether a reducer materializer skipped its
// scope-wide retract before rewriting its edges. It is also the span
// attribute key the materializer sets for the same decision.
const LogKeySkipRetract = "skip_retract"

// LogKeySkipRetractReason is the closed reason behind LogKeySkipRetract: one
// of the reducer contract's RetractReasons (first_generation,
// prior_generation, retry_attempt, check_unwired, recommit, already_committed).
// Only the RUNS_IMAGE and CAN_PERFORM handlers record it, and on those it is
// never empty; other materializers log LogKeySkipRetract without a reason
// until they migrate to reducercontract.DecideFirstGenerationRetract. It is
// also the span attribute key, and its bounded set keeps it safe as a label
// .
const LogKeySkipRetractReason = "skip_retract_reason"
