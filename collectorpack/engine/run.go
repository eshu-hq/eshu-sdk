// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema"
)

// userAgent is sent when the pack's default headers do not set one.
const userAgent = "eshu-collector-pack"

// runner is one run's private state. Fields below mu are shared with fan-out
// workers; everything else is written before workers start.
type runner struct {
	pack    collectorpack.Pack
	opts    RunOptions
	base    *url.URL
	client  transport.HTTPDoer
	headers http.Header
	secrets []string
	config  map[string]any
	now     time.Time
	start   time.Time
	clock   func() time.Time
	sleep   func(context.Context, time.Duration) error
	items   map[string][]any
	caches  map[string]map[string]any
	cursor  string

	mu       sync.Mutex
	stats    Stats
	warnings []Warning
}

// Run executes opts.Pack against opts.BaseURL and returns canonical facts,
// warnings, and the next scope cursor. It validates the pack and base URL
// before any request, injects credentials only from opts.EnvLookup, and fails
// closed on oversized responses, envelope errors, unsafe payloads, fact-count
// overflow, and secret leaks. On error the result is empty.
func Run(ctx context.Context, opts RunOptions) (RunResult, error) {
	r, err := newRunner(opts)
	if err != nil {
		return RunResult{}, err
	}
	if err := r.fetchAll(ctx); err != nil {
		return RunResult{}, r.redactError(err)
	}
	facts, err := r.emit()
	if err != nil {
		return RunResult{}, r.redactError(err)
	}
	result := r.result(facts)
	if err := scanSecrets(result, r.secrets); err != nil {
		return RunResult{}, err
	}
	return result, nil
}

func newRunner(opts RunOptions) (*runner, error) {
	pack := opts.Pack.Normalized()
	if err := pack.Validate(); err != nil {
		return nil, err
	}
	if opts.BaseURL == nil || opts.HTTPClient == nil {
		return nil, fmt.Errorf("%w: base URL and HTTP client are required", ErrInvalidOptions)
	}
	policy, err := transport.NewSSRFPolicy(pack.Connection.AllowedHosts)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidOptions, err)
	}
	base, err := policy.ParseBaseURL(pack.Metadata.SourceSystem, opts.BaseURL.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidOptions, err)
	}
	if base.RawQuery != "" || base.Fragment != "" {
		return nil, fmt.Errorf("%w: base URL must not carry a query or fragment", ErrInvalidOptions)
	}
	config, err := normalize(anyMap(opts.Config))
	if err != nil {
		return nil, fmt.Errorf("%w: config: %w", ErrInvalidOptions, err)
	}
	r := &runner{
		pack: pack, opts: opts, base: base, client: opts.HTTPClient,
		config: config.(map[string]any), clock: opts.Clock, sleep: opts.Sleep,
		items: map[string][]any{}, caches: map[string]map[string]any{}, cursor: opts.ScopeCursor,
	}
	r.now = opts.Now
	if r.now.IsZero() {
		r.now = time.Now()
	}
	r.now = r.now.UTC()
	if r.clock == nil {
		r.clock = time.Now
	}
	if r.sleep == nil {
		r.sleep = sleepContext
	}
	r.start = r.clock()
	if err := r.buildHeaders(); err != nil {
		return nil, err
	}
	return r, nil
}

func anyMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// secret reads one auth environment variable. Only EnvLookup is consulted; a
// nil lookup denies every name.
func (r *runner) secret(name string) (string, error) {
	if r.opts.EnvLookup != nil {
		if value, ok := r.opts.EnvLookup(name); ok && value != "" {
			r.secrets = append(r.secrets, value)
			return value, nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrMissingSecret, name)
}

func (r *runner) buildHeaders() error {
	h := http.Header{}
	for _, name := range slices.Sorted(mapKeys(r.pack.Connection.DefaultHeaders)) {
		h.Set(name, r.pack.Connection.DefaultHeaders[name])
	}
	if h.Get("User-Agent") == "" {
		h.Set("User-Agent", userAgent)
	}
	auth := r.pack.Auth
	switch auth.Type {
	case collectorpack.AuthBearer:
		token, err := r.secret(auth.SecretEnv)
		if err != nil {
			return err
		}
		h.Set("Authorization", "Bearer "+token)
	case collectorpack.AuthBasic:
		user, err := r.secret(auth.UsernameEnv)
		if err != nil {
			return err
		}
		pass, err := r.secret(auth.PasswordEnv)
		if err != nil {
			return err
		}
		encoded := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		r.secrets = append(r.secrets, encoded)
		h.Set("Authorization", "Basic "+encoded)
	case collectorpack.AuthHeader:
		token, err := r.secret(auth.SecretEnv)
		if err != nil {
			return err
		}
		h.Set(auth.HeaderName, auth.Prefix+token)
	case collectorpack.AuthHeaders:
		for _, name := range slices.Sorted(mapKeys(auth.Headers)) {
			value, err := r.secret(auth.Headers[name])
			if err != nil {
				return err
			}
			h.Set(name, value)
		}
	}
	if err := r.tenantHeader(h); err != nil {
		return err
	}
	r.headers = h
	return nil
}

func (r *runner) tenantHeader(h http.Header) error {
	th := r.pack.Auth.TenantHeader
	if th == nil {
		return nil
	}
	var value string
	if th.ConfigKey != "" {
		if v, ok := r.config[th.ConfigKey]; ok {
			value, _ = toString(v)
		}
	} else if r.opts.EnvLookup != nil {
		value, _ = r.opts.EnvLookup(th.Env)
		if value != "" {
			r.secrets = append(r.secrets, value)
		}
	}
	switch {
	case value != "":
		h.Set(th.HeaderName, value)
	case th.Required && th.ConfigKey != "":
		return fmt.Errorf("%w: tenant_header config key %s", ErrMissingConfig, th.ConfigKey)
	case th.Required:
		return fmt.Errorf("%w: %s", ErrMissingSecret, th.Env)
	}
	return nil
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// fetchAll reads every plain endpoint in declared order, then every fan-out
// endpoint, whose parents are always plain endpoints.
func (r *runner) fetchAll(ctx context.Context) error {
	for _, fanout := range []bool{false, true} {
		for _, ep := range r.pack.Endpoints {
			if (ep.Fanout != nil) != fanout {
				continue
			}
			var items []any
			var err error
			if fanout {
				items, err = r.runFanout(ctx, ep)
			} else {
				items, err = r.fetchEndpoint(ctx, ep, nil)
			}
			if err != nil {
				return err
			}
			r.items[ep.ID] = items
			r.buildCache(ep, items)
			r.advanceCursor(ep, items)
		}
	}
	return nil
}

func (r *runner) addWarning(w Warning) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.warnings = append(r.warnings, w)
}

func (r *runner) count(update func(*Stats)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	update(&r.stats)
}

func (r *runner) buildCache(ep collectorpack.Endpoint, items []any) {
	lc := ep.LookupCache
	if lc == nil {
		return
	}
	cache := map[string]any{}
	for _, item := range items {
		key, ok := lookupString(item, lc.KeyPath)
		value, found := lookupPath(item, lc.ValuePath)
		if !ok || !found || value == nil {
			continue
		}
		if _, dup := cache[key]; dup {
			continue
		}
		if len(cache) >= collectorpack.HardMaxLookupEntries {
			r.addWarning(Warning{EndpointID: ep.ID, Kind: collectorpack.WarningPartialCoverage, Detail: "lookup_cache entry cap reached"})
			break
		}
		cache[key] = value
	}
	r.caches[lc.Name] = cache
}

// advanceCursor folds the endpoint's scope_cursor field into the watermark.
// max_* strategies never move it backwards; last_value keeps the incoming
// cursor when no item carries the field.
func (r *runner) advanceCursor(ep collectorpack.Endpoint, items []any) {
	sc := ep.ScopeCursor
	if sc == nil {
		return
	}
	for _, item := range items {
		value, ok := lookupString(item, sc.Field)
		if !ok || value == "" {
			continue
		}
		switch sc.Strategy {
		case collectorpack.CursorLastValue:
			r.cursor = value
		case collectorpack.CursorMaxLex:
			if value > r.cursor {
				r.cursor = value
			}
		case collectorpack.CursorMaxRFC3339:
			next, err := time.Parse(time.RFC3339Nano, value)
			if err != nil {
				continue
			}
			current, err := time.Parse(time.RFC3339Nano, r.cursor)
			if err != nil || next.After(current) {
				r.cursor = value
			}
		}
	}
}

func (r *runner) result(facts []factschema.Envelope) RunResult {
	out := RunResult{Facts: facts, NextCursor: r.cursor, Stats: r.stats}
	if out.Facts == nil {
		out.Facts = []factschema.Envelope{}
	}
	out.Warnings = sortWarnings(r.warnings)
	out.Stats.FactsEmitted = len(out.Facts)
	out.Stats.WarningsCount = len(out.Warnings)
	return out
}
