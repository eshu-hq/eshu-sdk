// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema"
)

// Sentinel errors. Run wraps them so callers branch with errors.Is; no error
// text ever carries a secret value, a response body, or a fan-out path value.
var (
	// ErrMaxFactsExceeded fails a run whose emitted fact count exceeds
	// limits.max_facts, so a silent truncation can never look complete.
	ErrMaxFactsExceeded = errors.New("emitted fact count exceeds pack limits.max_facts")
	// ErrMaxPagesExceeded names the max_pages bound. Reaching it stops paging
	// with a max_pages_reached warning rather than failing the run.
	ErrMaxPagesExceeded = errors.New("fetched page count exceeds pack limits.max_pages")
	// ErrMissingSecret fails a run whose auth environment variable is unset
	// or empty in RunOptions.EnvLookup.
	ErrMissingSecret = errors.New("required auth environment variable is unset")
	// ErrMissingConfig fails a run that references an unset runtime config
	// key from a template, fan-out source, or required tenant header.
	ErrMissingConfig = errors.New("required runtime config value is unset")
	// ErrSecretLeak fails a run whose facts, warnings, or cursor contain a
	// secret value read through EnvLookup.
	ErrSecretLeak = errors.New("emitted output contains raw secret canary")
	// ErrUnsafePathID marks a fan-out value rejected by the path-ID guard. The
	// engine reports it as an unsafe_path_id warning, never as a run failure.
	ErrUnsafePathID = errors.New("fanout path parameter failed safety validation")
	// ErrCrossOriginLink marks a next_link that leaves the base origin. The
	// engine reports it as a cross_origin_link warning and stops paging.
	ErrCrossOriginLink = errors.New("pagination next_link points to a different origin")
	// ErrEnvelopeError fails a response whose envelope status is not the
	// success value or whose error field is non-empty.
	ErrEnvelopeError = errors.New("response envelope reported an error")
	// ErrInvalidResponse fails a response that cannot be decoded or whose
	// items are not the declared shape.
	ErrInvalidResponse = errors.New("response does not match the endpoint shape")
	// ErrInvalidPayload fails a mapped fact whose payload breaks SDK
	// share-safe key rules or the factschema JSON Schema for its kind.
	ErrInvalidPayload = errors.New("mapped fact payload is invalid")
	// ErrInvalidOptions fails a run with missing or unsafe RunOptions.
	ErrInvalidOptions = errors.New("invalid engine run options")
)

// RunOptions carries one run's pack, destination, credentials, and clock.
type RunOptions struct {
	// Pack is validated before any request; an invalid pack fails with
	// collectorpack.ErrInvalid.
	Pack collectorpack.Pack
	// BaseURL must be HTTPS and on Pack.Connection.AllowedHosts.
	BaseURL *url.URL
	// HTTPClient is required. Production callers pass
	// transport.NewSafeHTTPClient; tests pass a cassette or fake doer.
	HTTPClient transport.HTTPDoer
	// EnvLookup resolves auth environment variables. Nil denies every lookup;
	// the engine never reads the process environment on its own.
	EnvLookup func(string) (string, bool)
	// Config holds non-secret runtime values for {{config.<key>}},
	// fanout.from_config, field config sources, and tenant_header.config_key.
	Config map[string]any
	// ScopeID and GenerationID are stamped on every emitted envelope.
	ScopeID      string
	GenerationID string
	// Now is the observation time stamped on facts. Zero means time.Now().
	Now time.Time
	// WindowStart and WindowEnd feed {{window.*}} templates. A zero start
	// expands to "", and a zero end defaults to Now.
	WindowStart time.Time
	WindowEnd   time.Time
	// Deadline, when set, drives the fan-out deadline_ratio cutoff.
	Deadline time.Time
	// ScopeCursor is the incoming watermark for {{cursor}} and scope_cursor.
	ScopeCursor string
	// Clock reads elapsed time for the fan-out deadline check. Nil means
	// time.Now.
	Clock func() time.Time
	// Sleep waits between retries. Nil waits on a timer bound to ctx.
	Sleep func(ctx context.Context, d time.Duration) error
}

// Warning is one bounded, low-cardinality note about partial coverage.
type Warning struct {
	EndpointID string                    `json:"endpoint_id"`
	Kind       collectorpack.WarningKind `json:"kind"`
	StatusCode int                       `json:"status_code,omitempty"`
	// Detail is fixed engine text plus counts. It never echoes a secret, a
	// URL, a response body, or a fan-out value.
	Detail string `json:"detail,omitempty"`
}

// Stats counts the work one run performed.
type Stats struct {
	RequestsExecuted int `json:"requests_executed"`
	PagesFetched     int `json:"pages_fetched"`
	ItemsExtracted   int `json:"items_extracted"`
	FactsEmitted     int `json:"facts_emitted"`
	FactsSuppressed  int `json:"facts_suppressed"`
	FanoutTasks      int `json:"fanout_tasks"`
	FanoutSkipped    int `json:"fanout_skipped"`
	WarningsCount    int `json:"warnings_count"`
}

// RunResult is one run's canonical, deterministic output.
type RunResult struct {
	Facts      []factschema.Envelope `json:"facts"`
	Warnings   []Warning             `json:"warnings,omitempty"`
	NextCursor string                `json:"next_cursor,omitempty"`
	Stats      Stats                 `json:"stats"`
}
