// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// drainLimit bounds how much of any unread response body is drained before
// Close so an HTTP/1.1 connection can be reused, without letting a hostile
// server stream an unbounded body.
const drainLimit = 1 << 20

// binding is one fan-out task's parameter value.
type binding struct {
	param string
	value string
}

// page is one successful decoded response.
type page struct {
	body     any
	header   http.Header
	url      *url.URL
	degraded bool
}

func (r *runner) resolver(b *binding) func(string) (string, error) {
	windowEnd := r.opts.WindowEnd
	if windowEnd.IsZero() {
		windowEnd = r.now
	}
	start := r.opts.WindowStart
	window := map[string]func(time.Time) string{
		"start_rfc3339": func(time.Time) string {
			return formatOrEmpty(start, func(t time.Time) string { return t.UTC().Format(time.RFC3339) })
		},
		"start_unix_nano": func(time.Time) string {
			return formatOrEmpty(start, func(t time.Time) string { return strconv.FormatInt(t.UnixNano(), 10) })
		},
		"start_unix": func(time.Time) string {
			return formatOrEmpty(start, func(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) })
		},
		"end_rfc3339":   func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
		"end_unix_nano": func(t time.Time) string { return strconv.FormatInt(t.UnixNano(), 10) },
		"end_unix":      func(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) },
	}
	return func(expr string) (string, error) {
		switch {
		case expr == collectorpack.VarCursor:
			return r.opts.ScopeCursor, nil
		case strings.HasPrefix(expr, "window."):
			if f, ok := window[strings.TrimPrefix(expr, "window.")]; ok {
				return f(windowEnd), nil
			}
		case strings.HasPrefix(expr, collectorpack.VarConfigPrefix):
			key := strings.TrimPrefix(expr, collectorpack.VarConfigPrefix)
			if s, ok := toString(r.config[key]); ok {
				return s, nil
			}
			return "", fmt.Errorf("%w: config key %s", ErrMissingConfig, key)
		case b != nil && expr == collectorpack.VarItemPrefix+b.param:
			return b.value, nil
		}
		return "", fmt.Errorf("%w: unknown template variable", ErrInvalidOptions)
	}
}

func formatOrEmpty(t time.Time, f func(time.Time) string) string {
	if t.IsZero() {
		return ""
	}
	return f(t)
}

// buildURL resolves the endpoint path and ordered query. A templated query
// value that expands to "" is omitted so an absent cursor or window start is
// never sent as an empty filter.
func (r *runner) buildURL(ep collectorpack.Endpoint, b *binding, extra [][2]string) (*url.URL, error) {
	path, err := collectorpack.ExpandPath(ep.Path, func(param string) (string, error) {
		if b != nil && param == b.param {
			return url.PathEscape(b.value), nil
		}
		return "", fmt.Errorf("%w: unbound path parameter", ErrInvalidOptions)
	})
	if err != nil {
		return nil, err
	}
	resolve := r.resolver(b)
	var parts []string
	add := func(name, value string) {
		parts = append(parts, url.QueryEscape(name)+"="+url.QueryEscape(value))
	}
	for _, q := range ep.Query {
		values := q.Values
		if len(values) == 0 {
			values = []string{q.Value}
		}
		for _, raw := range values {
			value, err := collectorpack.ExpandTemplate(raw, resolve)
			if err != nil {
				return nil, err
			}
			if value == "" && strings.Contains(raw, "{{") {
				continue
			}
			add(q.Name, value)
		}
	}
	for _, kv := range extra {
		add(kv[0], kv[1])
	}
	u := *r.base
	u.Path = strings.TrimRight(r.base.Path, "/") + r.pack.Connection.PathPrefix + path
	u.RawPath = ""
	u.RawQuery = strings.Join(parts, "&")
	return &u, nil
}

// expandBody deep-copies a body template, expanding every string.
func expandBody(v any, resolve func(string) (string, error)) (any, error) {
	switch t := v.(type) {
	case string:
		return collectorpack.ExpandTemplate(t, resolve)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, child := range t {
			expanded, err := expandBody(child, resolve)
			if err != nil {
				return nil, err
			}
			out[k] = expanded
		}
		return out, nil
	case []any:
		out := make([]any, len(t))
		for i, child := range t {
			expanded, err := expandBody(child, resolve)
			if err != nil {
				return nil, err
			}
			out[i] = expanded
		}
		return out, nil
	}
	return v, nil
}

// setBodyPath writes value at a dotted object path, creating objects.
func setBodyPath(body map[string]any, path string, value any) {
	segments := strings.Split(path, ".")
	node := body
	for _, segment := range segments[:len(segments)-1] {
		child, ok := node[segment].(map[string]any)
		if !ok {
			child = map[string]any{}
			node[segment] = child
		}
		node = child
	}
	node[segments[len(segments)-1]] = value
}

// do sends one logical request with degrade-before-retry handling: a status
// matched by a degrade rule returns immediately as a degraded page, and only
// unmatched retryable statuses or transient transport errors are retried.
func (r *runner) do(ctx context.Context, ep collectorpack.Endpoint, u *url.URL, body []byte) (page, error) {
	for attempt := 0; ; attempt++ {
		var reader io.Reader
		if body != nil {
			reader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, string(ep.Method), u.String(), reader)
		if err != nil {
			return page{}, fmt.Errorf("endpoint %s: build request: %w", ep.ID, err)
		}
		req.Header = r.headers.Clone()
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		r.count(func(s *Stats) { s.RequestsExecuted++ })
		resp, err := r.client.Do(req)
		canRetry := attempt < ep.MaxRetries
		if err != nil {
			if canRetry && transport.IsTransientTransportError(ctx, err) {
				if err := r.sleep(ctx, r.backoff(attempt)); err != nil {
					return page{}, err
				}
				continue
			}
			return page{}, fmt.Errorf("endpoint %s: request failed: %w", ep.ID, err)
		}
		result, delay, err := r.handle(ep, resp, canRetry, attempt)
		if err != nil || delay == 0 {
			result.url = u
			return result, err
		}
		if err := r.sleep(ctx, delay); err != nil {
			return page{}, err
		}
	}
}

// handle consumes one response. A positive delay asks do to retry. Every
// path drains the unread body up to drainLimit before closing it.
func (r *runner) handle(ep collectorpack.Endpoint, resp *http.Response, canRetry bool, attempt int) (page, time.Duration, error) {
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, drainLimit))
		_ = resp.Body.Close()
	}()
	status := resp.StatusCode
	for _, rule := range ep.Degrade {
		if rule.Status == status {
			r.addWarning(Warning{EndpointID: ep.ID, Kind: rule.Warning, StatusCode: status, Detail: "degraded status"})
			return page{degraded: true}, 0, nil
		}
	}
	if status < 200 || status > 299 {
		if canRetry && transport.ShouldRetryStatus(status) {
			maxDelay := time.Duration(r.pack.Limits.MaxRetryAfterSeconds) * time.Second
			if delay, ok := transport.ParseRetryAfterHeaderWithMax(resp.Header, r.clock(), maxDelay); ok {
				return page{}, delay, nil
			}
			return page{}, r.backoff(attempt), nil
		}
		return page{}, 0, transport.HTTPError{
			Provider: r.pack.Metadata.SourceSystem, StatusCode: status,
			Message: "unexpected status", Operation: ep.ID,
		}
	}
	limit := r.pack.Limits.MaxResponseBytes
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return page{}, 0, fmt.Errorf("endpoint %s: read body: %w", ep.ID, err)
	}
	if int64(len(data)) > limit {
		return page{}, 0, fmt.Errorf("endpoint %s: %w", ep.ID, transport.ErrResponseTooLarge)
	}
	decoded, err := decodeBody(ep.Format, data)
	if err != nil {
		return page{}, 0, fmt.Errorf("endpoint %s: %w", ep.ID, err)
	}
	if err := checkEnvelope(ep.Envelope, decoded); err != nil {
		return page{}, 0, fmt.Errorf("endpoint %s: %w", ep.ID, err)
	}
	return page{body: decoded, header: resp.Header}, 0, nil
}

// backoff is 1s, 2s, 4s, ... capped at limits.max_retry_after_seconds.
func (r *runner) backoff(attempt int) time.Duration {
	ceiling := time.Duration(r.pack.Limits.MaxRetryAfterSeconds) * time.Second
	delay := time.Second << min(attempt, 10)
	return min(delay, ceiling)
}

func checkEnvelope(spec *collectorpack.EnvelopeSpec, body any) error {
	if spec == nil {
		return nil
	}
	if spec.StatusField != "" {
		if value, ok := lookupString(body, spec.StatusField); !ok || value != spec.SuccessValue {
			return fmt.Errorf("%w: status field is not the success value", ErrEnvelopeError)
		}
	}
	if spec.ErrorField != "" {
		if value, ok := lookupPath(body, spec.ErrorField); ok && !isEmpty(value) {
			return fmt.Errorf("%w: error field is set", ErrEnvelopeError)
		}
	}
	return nil
}

func isEmpty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case bool:
		return !t
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}

func marshalBody(body any) ([]byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%w: body is not JSON serializable", ErrInvalidOptions)
	}
	return data, nil
}
