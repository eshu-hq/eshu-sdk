// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// pager holds one pagination sequence's position.
type pager struct {
	ep      collectorpack.Endpoint
	page    int
	offset  int
	cursor  string
	next    *url.URL
	seen    map[string]bool
	pages   int
	stopped bool
}

// fetchEndpoint reads every page of one endpoint invocation (one fan-out
// task, or the whole endpoint when b is nil), then unwinds the items. Paging
// stops on an empty page, an exhausted more/total/has-more signal, a repeated
// cursor or link, a cross-origin link, a degraded status, or limits.max_pages.
func (r *runner) fetchEndpoint(ctx context.Context, ep collectorpack.Endpoint, b *binding) ([]any, error) {
	var bodyTemplate map[string]any
	if ep.Method == collectorpack.MethodPost {
		source := ep.Body
		if source == nil {
			source = map[string]any{}
		}
		expanded, err := expandBody(source, r.resolver(b))
		if err != nil {
			return nil, fmt.Errorf("endpoint %s: body: %w", ep.ID, err)
		}
		bodyTemplate, _ = expanded.(map[string]any)
	}
	p := &pager{ep: ep, page: ep.Pagination.StartPage, seen: map[string]bool{}}
	var items []any
	for !p.stopped {
		if p.pages == r.pack.Limits.MaxPages {
			r.addWarning(Warning{EndpointID: ep.ID, Kind: collectorpack.WarningMaxPagesReached, Detail: "stopped at limits.max_pages"})
			break
		}
		u := p.next
		if u == nil {
			built, err := r.buildURL(ep, b, p.params())
			if err != nil {
				return nil, fmt.Errorf("endpoint %s: %w", ep.ID, err)
			}
			u = built
		}
		var body []byte
		if bodyTemplate != nil {
			payload := bodyTemplate
			if p.cursor != "" && ep.Pagination.CursorBodyPath != "" {
				payload = cloneValue(bodyTemplate).(map[string]any)
				setBodyPath(payload, ep.Pagination.CursorBodyPath, p.cursor)
			}
			data, err := marshalBody(payload)
			if err != nil {
				return nil, err
			}
			body = data
		}
		if p.pages == 0 {
			p.seen[u.String()] = true
		}
		resp, err := r.do(ctx, ep, u, body)
		if err != nil {
			return nil, err
		}
		if resp.degraded {
			break
		}
		p.pages++
		r.count(func(s *Stats) { s.PagesFetched++ })
		raw, err := extractItems(ep, resp.body)
		if err != nil {
			return nil, err
		}
		items = append(items, raw...)
		r.advance(p, resp, len(raw))
	}
	items = unwind(ep.Unwind, items)
	if b != nil {
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				if _, exists := m[b.param]; !exists {
					m[b.param] = b.value
				}
			}
		}
	}
	r.count(func(s *Stats) { s.ItemsExtracted += len(items) })
	return items, nil
}

// params returns the pagination query parameters for the next built URL.
func (p *pager) params() [][2]string {
	pg := p.ep.Pagination
	var out [][2]string
	add := func(name, value string) {
		if name != "" {
			out = append(out, [2]string{name, value})
		}
	}
	size := strconv.Itoa(pg.PageSize)
	switch pg.Mode {
	case collectorpack.PaginationPage:
		add(pg.PageParam, strconv.Itoa(p.page))
		add(pg.PerPageParam, size)
	case collectorpack.PaginationOffset:
		add(pg.OffsetParam, strconv.Itoa(p.offset))
		add(pg.LimitParam, size)
	case collectorpack.PaginationCursor:
		add(pg.PerPageParam, size)
		if p.cursor != "" {
			add(pg.CursorParam, p.cursor)
		}
	case collectorpack.PaginationNextLink:
		add(pg.PerPageParam, size)
	}
	return out
}

// advance decides whether another page exists and moves the position.
func (r *runner) advance(p *pager, resp page, count int) {
	pg := p.ep.Pagination
	p.stopped = true
	switch pg.Mode {
	case collectorpack.PaginationPage:
		if count == 0 || !moreSignal(resp.body, pg.HasMorePath, count, pg.PageSize) {
			return
		}
		p.page++
	case collectorpack.PaginationOffset:
		if count == 0 {
			return
		}
		p.offset += count
		switch {
		case pg.MorePath != "":
			if !truthy(resp.body, pg.MorePath) {
				return
			}
		case pg.TotalPath != "":
			total, ok := lookupInt(resp.body, pg.TotalPath)
			if !ok || p.offset >= total {
				return
			}
		case count < pg.PageSize:
			return
		}
	case collectorpack.PaginationCursor:
		next, ok := lookupString(resp.body, pg.NextCursorPath)
		if !ok || next == "" || (pg.HasMorePath != "" && !truthy(resp.body, pg.HasMorePath)) {
			return
		}
		if p.seen["cursor:"+next] {
			r.addWarning(Warning{EndpointID: p.ep.ID, Kind: collectorpack.WarningDuplicateCursorLoop, Detail: "repeated pagination cursor"})
			return
		}
		p.seen["cursor:"+next] = true
		p.cursor = next
	case collectorpack.PaginationNextLink:
		link, ok := nextLink(resp.header.Values("Link"), pg.RequireResultsTrue)
		if !ok {
			return
		}
		resolved := resp.url.ResolveReference(link)
		if !sameOrigin(r.base, resolved) {
			r.addWarning(Warning{EndpointID: p.ep.ID, Kind: collectorpack.WarningCrossOriginLink, Detail: ErrCrossOriginLink.Error()})
			return
		}
		if p.seen[resolved.String()] {
			r.addWarning(Warning{EndpointID: p.ep.ID, Kind: collectorpack.WarningDuplicateCursorLoop, Detail: "repeated next link"})
			return
		}
		p.seen[resolved.String()] = true
		p.next = resolved
	default:
		return
	}
	p.stopped = false
}

// moreSignal reads an explicit has-more flag when declared; otherwise a
// short page ends the sequence.
func moreSignal(body any, path string, count, pageSize int) bool {
	if path != "" {
		return truthy(body, path)
	}
	return pageSize == 0 || count >= pageSize
}

// truthy reports whether the flag at path is boolean true, the string "true"
// in any case, or the number 1. A missing flag, 0, and any other value are
// false.
func truthy(body any, path string) bool {
	value, ok := lookupPath(body, path)
	if !ok {
		return false
	}
	switch t := value.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(t, "true")
	case int:
		return t == 1
	case int64:
		return t == 1
	case float64:
		return t == 1
	case json.Number:
		return t.String() == "1"
	}
	return false
}

func lookupInt(body any, path string) (int, bool) {
	value, ok := lookupPath(body, path)
	if !ok {
		return 0, false
	}
	switch t := value.(type) {
	case int64:
		return int(t), true
	case float64:
		if t >= 0 && t <= math.MaxInt32 {
			return int(t), true
		}
	case string:
		n, err := strconv.Atoi(t)
		return n, err == nil
	}
	return 0, false
}

// sameOrigin compares scheme, host, and effective port, and rejects links
// carrying userinfo.
func sameOrigin(base, link *url.URL) bool {
	if link.User != nil {
		return false
	}
	return strings.EqualFold(base.Scheme, link.Scheme) &&
		strings.EqualFold(base.Hostname(), link.Hostname()) &&
		effectivePort(base) == effectivePort(link)
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if strings.EqualFold(u.Scheme, "http") {
		return "80"
	}
	return "443"
}
