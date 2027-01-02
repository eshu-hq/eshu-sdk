// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// Endpoint indexes in testdata/full.yaml.
const (
	epTeams = iota
	epServices
	epIntegrations
	epSearch
	epRules
)

func ratio(v float64) *float64 { return &v }

func TestValidateRejectsEndpointShapes(t *testing.T) {
	t.Parallel()
	runMutations(t, []mutation{
		{"no endpoints", func(p *collectorpack.Pack) { p.Endpoints = nil }, "endpoints must not be empty"},
		{"bad id", func(p *collectorpack.Pack) { p.Endpoints[epTeams].ID = "Teams" }, "endpoints[0].id"},
		{"duplicate id", func(p *collectorpack.Pack) { p.Endpoints[epRules].ID = "teams" }, "duplicate endpoint id"},
		{"two scope cursors", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].ScopeCursor = &collectorpack.ScopeCursorSpec{Field: "x", Strategy: "max_lex"}
		}, "at most one endpoint"},
		{"duplicate cache", func(p *collectorpack.Pack) {
			p.Endpoints[epRules].LookupCache = &collectorpack.LookupCacheSpec{Name: "team_names", KeyPath: "a", ValuePath: "b"}
		}, "duplicate lookup_cache"},
		{"method", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Method = "DELETE" }, "GET or POST"},
		{"format", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Format = "xml" }, "json or yaml"},
		{"items mode", func(p *collectorpack.Pack) { p.Endpoints[epTeams].ItemsMode = "tree" }, "items_mode"},
		{"retries", func(p *collectorpack.Pack) { p.Endpoints[epTeams].MaxRetries = 6 }, "max_retries"},
		{"relative path", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Path = "teams" }, "absolute path"},
		{"traversal path", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Path = "/a/../b" }, "absolute path"},
		{"foreign placeholder", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Path = "/teams/{team}" }, "not the endpoint's fanout param"},
		{"stray brace", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Path = "/teams/{" }, "path:"},
		{"query name", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[0].Name = "a b" }, "query name"},
		{"query both", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[0].Value = "x" }, "exactly one of value"},
		{"query neither", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[0].Values = nil }, "exactly one of value"},
		{"query too many values", func(p *collectorpack.Pack) {
			p.Endpoints[epServices].Query[0].Values = make([]string, 33)
		}, "exceeds 32 values"},
		{"too many query params", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Query = make([]collectorpack.QueryParam, 33)
		}, "exceeds 32 params"},
		{"unknown template var", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[1].Value = "{{env.HOME}}" }, "unknown template"},
		{"item var off fanout", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[1].Value = "{{item.service_id}}" }, "unknown template"},
		{"bad config var", func(p *collectorpack.Pack) { p.Endpoints[epServices].Query[1].Value = "{{config.Bad}}" }, "unknown template"},
		{"long template", func(p *collectorpack.Pack) {
			p.Endpoints[epServices].Query[1].Value = strings.Repeat("x", 513)
		}, "longer than"},
		{"body on GET", func(p *collectorpack.Pack) { p.Endpoints[epTeams].Body = map[string]any{"a": "b"} }, "only for POST"},
		{"body not object", func(p *collectorpack.Pack) { p.Endpoints[epSearch].Body = []any{"a"} }, "JSON object"},
		{"body bad template", func(p *collectorpack.Pack) {
			p.Endpoints[epSearch].Body = map[string]any{"q": []any{"{{nope}}"}}
		}, "body:"},
		{"body bad type", func(p *collectorpack.Pack) {
			p.Endpoints[epSearch].Body = map[string]any{"q": struct{}{}}
		}, "unsupported value type"},
		{"body too deep", func(p *collectorpack.Pack) {
			var node any = "x"
			for range 10 {
				node = map[string]any{"n": node}
			}
			p.Endpoints[epSearch].Body = node
		}, "nesting exceeds"},
		{"envelope empty", func(p *collectorpack.Pack) { p.Endpoints[epSearch].Envelope = &collectorpack.EnvelopeSpec{} }, "status_field or error_field"},
		{"envelope half status", func(p *collectorpack.Pack) {
			p.Endpoints[epSearch].Envelope = &collectorpack.EnvelopeSpec{StatusField: "status"}
		}, "go together"},
		{"envelope bad path", func(p *collectorpack.Pack) {
			p.Endpoints[epSearch].Envelope = &collectorpack.EnvelopeSpec{ErrorField: "a..b"}
		}, "envelope.error_field"},
		{"items path", func(p *collectorpack.Pack) { p.Endpoints[epTeams].ItemsPath = "a b" }, "items_path"},
		{"unwind depth", func(p *collectorpack.Pack) {
			p.Endpoints[epRules].Unwind = append(p.Endpoints[epRules].Unwind, collectorpack.UnwindStep{Path: "x"})
		}, "unwind exceeds"},
		{"unwind path", func(p *collectorpack.Pack) { p.Endpoints[epRules].Unwind[0].Path = "" }, "unwind[0].path"},
		{"unwind carry key", func(p *collectorpack.Pack) {
			p.Endpoints[epRules].Unwind[0].CarryKeys = map[string]string{"Bad": "key"}
		}, "carry_keys key"},
		{"unwind carry path", func(p *collectorpack.Pack) {
			p.Endpoints[epRules].Unwind[0].CarryKeys = map[string]string{"ok": ""}
		}, "carry_keys path"},
		{"cursor strategy", func(p *collectorpack.Pack) { p.Endpoints[epServices].ScopeCursor.Strategy = "min" }, "scope_cursor.strategy"},
		{"cursor field", func(p *collectorpack.Pack) { p.Endpoints[epServices].ScopeCursor.Field = "" }, "scope_cursor.field"},
		{"cache name", func(p *collectorpack.Pack) { p.Endpoints[epTeams].LookupCache.Name = "Bad" }, "lookup_cache.name"},
		{"cache key path", func(p *collectorpack.Pack) { p.Endpoints[epTeams].LookupCache.KeyPath = "" }, "lookup_cache.key_path"},
		{"degrade count", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Degrade = make([]collectorpack.DegradeRule, 17)
		}, "degrade exceeds"},
		{"degrade status", func(p *collectorpack.Pack) { p.Endpoints[epServices].Degrade[0].Status = 302 }, "degrade status"},
		{"degrade duplicate", func(p *collectorpack.Pack) { p.Endpoints[epServices].Degrade[1].Status = 403 }, "duplicate degrade"},
		{"degrade engine warning", func(p *collectorpack.Pack) {
			p.Endpoints[epServices].Degrade[0].Warning = collectorpack.WarningDeadlineCutoff
		}, "not a degrade warning"},
		{"unused endpoint", func(p *collectorpack.Pack) { p.Endpoints[epTeams].LookupCache = nil; removeLookups(p) }, "is unused"},
	})
}

func removeLookups(p *collectorpack.Pack) {
	f := p.Mappings[0].Fields["team"]
	f.Transforms = nil
	p.Mappings[0].Fields["team"] = f
}

func TestValidateRejectsFanout(t *testing.T) {
	t.Parallel()
	runMutations(t, []mutation{
		{"param", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.Param = "ID" }, "fanout.param"},
		{"no source", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.FromEndpoint = "" }, "exactly one of from_endpoint"},
		{"both sources", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.FromConfig = "ids" }, "exactly one of from_endpoint"},
		{"missing parent", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.FromEndpoint = "ghost" }, "not a declared endpoint"},
		{"self parent", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.FromEndpoint = "integrations" }, "endpoint itself"},
		{"nested fanout", func(p *collectorpack.Pack) {
			p.Endpoints[epRules].Path = "/rules/{rid}"
			p.Endpoints[epRules].Pagination = &collectorpack.PaginationSpec{Mode: collectorpack.PaginationNone}
			p.Endpoints[epRules].Fanout = &collectorpack.FanoutSpec{
				FromEndpoint: "integrations", ItemPath: "id", Param: "rid", DeadlineRatio: ratio(0.8),
			}
		}, "one level deep"},
		{"item path", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.ItemPath = "" }, "fanout.item_path"},
		{"config name", func(p *collectorpack.Pack) {
			p.Endpoints[epIntegrations].Fanout = &collectorpack.FanoutSpec{FromConfig: "IDs", Param: "service_id", DeadlineRatio: ratio(0.8)}
		}, "fanout.from_config"},
		{"config with item path", func(p *collectorpack.Pack) {
			p.Endpoints[epIntegrations].Fanout = &collectorpack.FanoutSpec{
				FromConfig: "ids", ItemPath: "id", Param: "service_id", DeadlineRatio: ratio(0.8),
			}
		}, "only valid with from_endpoint"},
		{"concurrency", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.Concurrency = 17 }, "fanout.concurrency"},
		{"ratio zero", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.DeadlineRatio = ratio(0) }, "deadline_ratio"},
		{"ratio high", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Fanout.DeadlineRatio = ratio(0.99) }, "deadline_ratio"},
		{"param unused", func(p *collectorpack.Pack) { p.Endpoints[epIntegrations].Path = "/integrations" }, "is not used"},
	})
	for name, mutate := range map[string]func(ep *collectorpack.Endpoint){
		"query": func(ep *collectorpack.Endpoint) {
			ep.Path = "/integrations"
			ep.Query = []collectorpack.QueryParam{{Name: "service", Values: []string{"{{item.service_id}}"}}}
		},
		"body": func(ep *collectorpack.Endpoint) {
			ep.Path, ep.Method = "/integrations", collectorpack.MethodPost
			ep.Body = map[string]any{"filter": map[string]any{"ids": []any{"{{item.service_id}}"}}}
		},
	} {
		p := decodeFull(t)
		mutate(&p.Endpoints[epIntegrations])
		if err := p.Validate(); err != nil {
			t.Errorf("fan-out param in %s: Validate() = %v", name, err)
		}
	}
}

func TestValidateRejectsPagination(t *testing.T) {
	t.Parallel()
	pg := func(p *collectorpack.Pack, i int) *collectorpack.PaginationSpec { return p.Endpoints[i].Pagination }
	runMutations(t, []mutation{
		{"mode", func(p *collectorpack.Pack) { pg(p, epServices).Mode = "link" }, "pagination.mode"},
		{"foreign field", func(p *collectorpack.Pack) { pg(p, epServices).CursorParam = "c" }, "not valid for mode offset"},
		{"none with field", func(p *collectorpack.Pack) { pg(p, epTeams).PageParam = "page" }, "not valid for mode none"},
		{"page size range", func(p *collectorpack.Pack) { pg(p, epServices).PageSize = 10001 }, "page_size"},
		{"offset both stops", func(p *collectorpack.Pack) { pg(p, epServices).TotalPath = "total" }, "at most one of more_path"},
		{"offset missing", func(p *collectorpack.Pack) { pg(p, epServices).LimitParam = "" }, "requires offset_param"},
		{"param name", func(p *collectorpack.Pack) { pg(p, epServices).OffsetParam = "o f" }, "pagination parameter"},
		{"path", func(p *collectorpack.Pack) { pg(p, epServices).MorePath = "a..b" }, "pagination.more_path"},
		{"page no param", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Pagination = &collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, StartPage: 1}
		}, "page_param is required"},
		{"page negative", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Pagination = &collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "p", StartPage: -1}
		}, "start_page"},
		{"per page alone", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Pagination = &collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "p", StartPage: 1, PerPageParam: "n"}
		}, "go together"},
		{"cursor no next", func(p *collectorpack.Pack) { pg(p, epSearch).NextCursorPath = "" }, "next_cursor_path is required"},
		{"cursor both", func(p *collectorpack.Pack) { pg(p, epSearch).CursorParam = "after" }, "exactly one of cursor_param"},
		{"cursor body on GET", func(p *collectorpack.Pack) {
			p.Endpoints[epTeams].Pagination = &collectorpack.PaginationSpec{
				Mode: collectorpack.PaginationCursor, CursorBodyPath: "after", NextCursorPath: "next",
			}
		}, "requires method POST"},
		{"cursor body deep", func(p *collectorpack.Pack) { pg(p, epSearch).CursorBodyPath = "a.b.c.d.e.f.g.h.i" }, "nests deeper"},
	})
	p := decodeFull(t)
	p.Endpoints[epTeams].Pagination = &collectorpack.PaginationSpec{
		Mode: collectorpack.PaginationCursor, CursorParam: "cursor", NextCursorPath: "meta.next",
		PerPageParam: "limit", PageSize: 100,
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("query cursor pagination: Validate() = %v", err)
	}
}
