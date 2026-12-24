// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"errors"
	"time"
)

// GraphConfiguredReader is the optional interface a GraphQuery
// implementation may satisfy to report whether it actually has a live
// driver or session factory wired, distinct from being merely non-nil.
// Declared as an optional interface, rather than adding the method to the
// GraphQuery port itself, so existing test fakes do not need to grow the
// method to keep compiling.
type GraphConfiguredReader interface {
	GraphConfigured() bool
}

// GraphConfigured reports whether reader is both non-nil and, when it
// opts into the GraphConfiguredReader interface, actually configured with
// a live driver or session factory. A reader that does not implement the
// interface is treated as configured whenever it is non-nil.
func GraphConfigured(reader GraphQuery) bool {
	if reader == nil {
		return false
	}
	if configurable, ok := reader.(GraphConfiguredReader); ok {
		return configurable.GraphConfigured()
	}
	return true
}

// graphQueryNameContextKey is the unexported context key carrying a
// bounded, low-cardinality caller name for the current graph read, so the
// bounded-read telemetry can name which query hit the deadline without
// adding a parameter to every GraphQuery call site.
type graphQueryNameContextKey struct{}

// DefaultGraphQueryName is what GraphQueryNameFromContext returns when no
// caller set a name, so the telemetry attribute is always present.
const DefaultGraphQueryName = "unnamed"

// WithGraphQueryName returns ctx wrapped with name attached, so the
// eventual graph read this context reaches can be attributed in telemetry.
// name should be a bounded, low-cardinality route/handler identifier, never
// raw Cypher text, an entity id, or other high-cardinality value.
func WithGraphQueryName(ctx context.Context, name string) context.Context {
	if name == "" {
		return ctx
	}
	return context.WithValue(ctx, graphQueryNameContextKey{}, name)
}

// GraphQueryNameFromContext returns the name WithGraphQueryName attached
// to ctx, or DefaultGraphQueryName when none was set.
func GraphQueryNameFromContext(ctx context.Context) string {
	if name, ok := ctx.Value(graphQueryNameContextKey{}).(string); ok && name != "" {
		return name
	}
	return DefaultGraphQueryName
}

// DefaultGraphReadTimeout is the bounded-read deadline a single graph
// statement gets. A caller that issues multiple sequential graph reads to
// answer one logical request must derive ONE shared deadline from this
// constant before the loop, never let each read claim its own fresh
// window.
const DefaultGraphReadTimeout = 10 * time.Second

// errBoundedGraphReadBudget is the context.WithTimeoutCause cause attached
// to the deadline WithBoundedGraphReadDeadline(For) creates, so a reader
// can tell that a context's deadline came from the graph-read policy's own
// shared budget rather than an ordinary caller-imposed deadline.
// context.Cause resolves to the innermost expired deadline's own cause, so
// it distinguishes the two.
var errBoundedGraphReadBudget = errors.New("bounded graph read budget expired")

// IsBoundedGraphReadDeadline reports whether ctx's deadline is the one
// WithBoundedGraphReadDeadline(For) created, as opposed to an ancestor
// caller deadline that happened to expire first.
func IsBoundedGraphReadDeadline(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errBoundedGraphReadBudget)
}

// WithBoundedGraphReadDeadline returns ctx wrapped with a deadline of
// DefaultGraphReadTimeout, and the cancel func the caller must defer.
// Wrapping an already-short-deadlined ctx keeps the shorter deadline — this
// call only ever tightens the budget, never extends it. Use this once
// before a loop of sequential graph reads that logically answer one
// request.
func WithBoundedGraphReadDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	return WithBoundedGraphReadDeadlineFor(ctx, DefaultGraphReadTimeout)
}

// WithBoundedGraphReadDeadlineFor is WithBoundedGraphReadDeadline with an
// explicit budget instead of the fixed DefaultGraphReadTimeout. Production
// code should call WithBoundedGraphReadDeadline; this variant exists so a
// test can reproduce the budget deterministically and fast.
func WithBoundedGraphReadDeadlineFor(ctx context.Context, budget time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeoutCause(ctx, budget, errBoundedGraphReadBudget)
}
