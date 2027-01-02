// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func pagedPack(pg collectorpack.PaginationSpec) collectorpack.Pack {
	p := basePack()
	p.Endpoints[0].Pagination = &pg
	return p
}

func TestPagePagination(t *testing.T) {
	t.Parallel()
	t.Run("has more path", func(t *testing.T) {
		t.Parallel()
		p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page", HasMorePath: "more"})
		doer := newDoer(map[string][]reply{
			"GET /base/items?page=1": {ok(`{"items":[{"id":"a"}],"more":true}`)},
			"GET /base/items?page=2": {ok(`{"items":[{"id":"b"}],"more":"false"}`)},
		})
		result := mustRun(t, baseOpts(p, doer))
		if got := payloadIDs(result); !reflect.DeepEqual(got, []string{"a", "b"}) || result.Stats.PagesFetched != 2 {
			t.Fatalf("ids = %v stats = %+v", got, result.Stats)
		}
	})
	t.Run("short page", func(t *testing.T) {
		t.Parallel()
		p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "p", StartPage: 0, PerPageParam: "size", PageSize: 2})
		doer := newDoer(map[string][]reply{
			"GET /base/items?p=1&size=2": {ok(`{"items":[{"id":"a"},{"id":"b"}]}`)},
			"GET /base/items?p=2&size=2": {ok(`{"items":[{"id":"c"}]}`)},
		})
		if got := payloadIDs(mustRun(t, baseOpts(p, doer))); len(got) != 3 || doer.count() != 2 {
			t.Fatalf("ids = %v after %d requests", got, doer.count())
		}
	})
	t.Run("empty page", func(t *testing.T) {
		t.Parallel()
		p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page"})
		doer := newDoer(map[string][]reply{
			"GET /base/items?page=1": {ok(`{"items":[{"id":"a"}]}`)},
			"GET /base/items?page=2": {ok(`{"items":[]}`)},
		})
		if got := payloadIDs(mustRun(t, baseOpts(p, doer))); len(got) != 1 || doer.count() != 2 {
			t.Fatalf("ids = %v after %d requests", got, doer.count())
		}
	})
}

func TestOffsetPaginationAdvancesByLocalCount(t *testing.T) {
	t.Parallel()
	base := collectorpack.PaginationSpec{Mode: collectorpack.PaginationOffset, OffsetParam: "offset", LimitParam: "limit", PageSize: 3}
	cases := map[string]struct {
		spec   func(collectorpack.PaginationSpec) collectorpack.PaginationSpec
		routes map[string][]reply
		ids    int
	}{
		"more path": {
			func(s collectorpack.PaginationSpec) collectorpack.PaginationSpec { s.MorePath = "more"; return s },
			map[string][]reply{
				// The server returns fewer than limit items; the next offset uses the local count.
				"GET /base/items?offset=0&limit=3": {ok(`{"items":[{"id":"a"},{"id":"b"}],"more":true}`)},
				"GET /base/items?offset=2&limit=3": {ok(`{"items":[{"id":"c"}],"more":false}`)},
			},
			3,
		},
		"total path": {
			func(s collectorpack.PaginationSpec) collectorpack.PaginationSpec {
				s.TotalPath = "meta.total"
				return s
			},
			map[string][]reply{
				"GET /base/items?offset=0&limit=3": {ok(`{"items":[{"id":"a"},{"id":"b"},{"id":"c"}],"meta":{"total":"4"}}`)},
				"GET /base/items?offset=3&limit=3": {ok(`{"items":[{"id":"d"}],"meta":{"total":4}}`)},
			},
			4,
		},
		"total path missing": {
			func(s collectorpack.PaginationSpec) collectorpack.PaginationSpec { s.TotalPath = "total"; return s },
			map[string][]reply{"GET /base/items?offset=0&limit=3": {ok(`{"items":[{"id":"a"},{"id":"b"},{"id":"c"}],"total":1e20}`)}},
			3,
		},
		"short page": {
			func(s collectorpack.PaginationSpec) collectorpack.PaginationSpec { return s },
			map[string][]reply{
				"GET /base/items?offset=0&limit=3": {ok(`{"items":[{"id":"a"},{"id":"b"},{"id":"c"}]}`)},
				"GET /base/items?offset=3&limit=3": {ok(`{"items":[]}`)},
			},
			3,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doer := newDoer(tc.routes)
			result := mustRun(t, baseOpts(pagedPack(tc.spec(base)), doer))
			if len(result.Facts) != tc.ids || doer.count() != len(tc.routes) {
				t.Fatalf("facts = %d requests = %d", len(result.Facts), doer.count())
			}
		})
	}
}

func TestCursorPaginationQueryAndLoopDetection(t *testing.T) {
	t.Parallel()
	p := pagedPack(collectorpack.PaginationSpec{
		Mode: collectorpack.PaginationCursor, CursorParam: "cursor", NextCursorPath: "meta.next",
		HasMorePath: "meta.more", PerPageParam: "limit", PageSize: 50,
	})
	doer := newDoer(map[string][]reply{
		"GET /base/items?limit=50":           {ok(`{"items":[{"id":"a"}],"meta":{"next":"c1","more":true}}`)},
		"GET /base/items?limit=50&cursor=c1": {ok(`{"items":[{"id":"b"}],"meta":{"next":"c2","more":true}}`)},
		"GET /base/items?limit=50&cursor=c2": {ok(`{"items":[{"id":"c"}],"meta":{"next":"c1","more":true}}`)},
	})
	result := mustRun(t, baseOpts(p, doer))
	if len(result.Facts) != 3 || !hasWarning(result, collectorpack.WarningDuplicateCursorLoop) || doer.count() != 3 {
		t.Fatalf("result = %+v", result)
	}
	// has_more false ends the sequence even with a cursor.
	doer = newDoer(map[string][]reply{"GET /base/items?limit=50": {ok(`{"items":[{"id":"a"}],"meta":{"next":"c1","more":false}}`)}})
	if result := mustRun(t, baseOpts(p, doer)); len(result.Warnings) != 0 || doer.count() != 1 {
		t.Fatalf("result = %+v", result)
	}
}

func TestCursorPaginationInPostBody(t *testing.T) {
	t.Parallel()
	p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationCursor, CursorBodyPath: "page.cursor", NextCursorPath: "data.page.after"})
	p.Endpoints[0].Method = collectorpack.MethodPost
	p.Endpoints[0].ItemsPath = "data.nodes"
	p.Endpoints[0].Envelope = &collectorpack.EnvelopeSpec{ErrorField: "errors"}
	p.Endpoints[0].Body = map[string]any{"query": "{ nodes }"}
	doer := newDoer(map[string][]reply{
		`POST /base/items {"query":"{ nodes }"}`:                          {ok(`{"data":{"nodes":[{"id":"a"}],"page":{"after":"x1"}}}`)},
		`POST /base/items {"page":{"cursor":"x1"},"query":"{ nodes }"}`:   {ok(`{"data":{"nodes":[{"id":"b"}],"page":{"after":""}}}`)},
		`POST /base/items {"page":{"cursor":"bad"},"query":"{ nodes }"}`:  {ok(`{"errors":[{"message":"x"}]}`)},
		`POST /base/items {"page":{"cursor":"bad2"},"query":"{ nodes }"}`: {ok(`{}`)},
	})
	if got := payloadIDs(mustRun(t, baseOpts(p, doer))); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("ids = %v", got)
	}
	// A GraphQL errors array fails closed.
	doer = newDoer(map[string][]reply{`POST /base/items {"query":"{ nodes }"}`: {ok(`{"data":null,"errors":[{"message":"denied"}]}`)}})
	runErr(t, baseOpts(p, doer), ErrEnvelopeError)
}

func TestNextLinkPagination(t *testing.T) {
	t.Parallel()
	link := func(v string) http.Header { return http.Header{"Link": {v}} }
	p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationNextLink, PerPageParam: "per_page", PageSize: 10, RequireResultsTrue: true})
	t.Run("follows relative and absolute links", func(t *testing.T) {
		t.Parallel()
		doer := newDoer(map[string][]reply{
			"GET /base/items?per_page=10": {{status: 200, body: `{"items":[{"id":"a"}]}`, header: link(`</base/items?page=2>; rel="next"; results="true", </base/items?page=9>; rel="last"`)}},
			"GET /base/items?page=2":      {{status: 200, body: `{"items":[{"id":"b"}]}`, header: link(`<https://API.example.com:443/base/items?page=3>; rel="prev next"; results=true`)}},
			"GET /base/items?page=3":      {{status: 200, body: `{"items":[{"id":"c"}]}`, header: link(`</base/items?page=4>; rel=next; results="false"`)}},
		})
		result := mustRun(t, baseOpts(p, doer))
		if got := payloadIDs(result); !reflect.DeepEqual(got, []string{"a", "b", "c"}) || len(result.Warnings) != 0 {
			t.Fatalf("ids = %v warnings = %v", got, result.Warnings)
		}
	})
	for name, header := range map[string]string{
		"cross origin host":   `<https://evil.example.net/items>; rel="next"; results="true"`,
		"cross origin scheme": `<http://api.example.com/items>; rel="next"; results="true"`,
		"cross origin port":   `<https://api.example.com:8443/items>; rel="next"; results="true"`,
		"userinfo":            `<https://user@api.example.com/items>; rel="next"; results="true"`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			doer := newDoer(map[string][]reply{"GET /base/items?per_page=10": {{status: 200, body: `{"items":[{"id":"a"}]}`, header: link(header)}}})
			result := mustRun(t, baseOpts(p, doer))
			if !hasWarning(result, collectorpack.WarningCrossOriginLink) || doer.count() != 1 || len(result.Facts) != 1 {
				t.Fatalf("result = %+v requests = %d", result, doer.count())
			}
		})
	}
	t.Run("repeated link", func(t *testing.T) {
		t.Parallel()
		doer := newDoer(map[string][]reply{
			"GET /base/items?per_page=10": {{status: 200, body: `{"items":[{"id":"a"}]}`, header: link(`</base/items?per_page=10>; rel="next"; results="true"`)}},
		})
		if result := mustRun(t, baseOpts(p, doer)); !hasWarning(result, collectorpack.WarningDuplicateCursorLoop) || doer.count() != 1 {
			t.Fatalf("result = %+v", result)
		}
	})
	t.Run("malformed links are ignored", func(t *testing.T) {
		t.Parallel()
		doer := newDoer(map[string][]reply{
			"GET /base/items?per_page=10": {{status: 200, body: `{"items":[]}`, header: link(`garbage, <%zz>; rel="next", </x>; rel="next"`)}},
		})
		if result := mustRun(t, baseOpts(p, doer)); doer.count() != 1 || len(result.Warnings) != 0 {
			t.Fatalf("result = %+v", result)
		}
	})
}

func TestMaxPagesStopsWithWarning(t *testing.T) {
	t.Parallel()
	p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page"})
	p.Limits.MaxPages = 2
	doer := newDoer(map[string][]reply{
		"GET /base/items?page=1": {ok(`{"items":[{"id":"a"}]}`)},
		"GET /base/items?page=2": {ok(`{"items":[{"id":"b"}]}`)},
	})
	result := mustRun(t, baseOpts(p, doer))
	want := []Warning{{EndpointID: "items", Kind: collectorpack.WarningMaxPagesReached, Detail: "stopped at limits.max_pages"}}
	if !reflect.DeepEqual(result.Warnings, want) || len(result.Facts) != 2 || doer.count() != 2 {
		t.Fatalf("result = %+v", result)
	}
}

func TestDegradeMidSequenceKeepsEarlierPages(t *testing.T) {
	t.Parallel()
	p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page"})
	p.Endpoints[0].Degrade = []collectorpack.DegradeRule{{Status: 429, Warning: collectorpack.WarningRateLimited}}
	doer := newDoer(map[string][]reply{
		"GET /base/items?page=1": {ok(`{"items":[{"id":"a"}]}`)},
		"GET /base/items?page=2": {{status: 429}},
	})
	result := mustRun(t, baseOpts(p, doer))
	if len(result.Facts) != 1 || !hasWarning(result, collectorpack.WarningRateLimited) {
		t.Fatalf("result = %+v", result)
	}
}

func TestTruthyAcceptsNumericOne(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		value any
		want  bool
	}{
		"bool true": {true, true}, "bool false": {false, false},
		"string true": {"TRUE", true}, "string false": {"false", false},
		"float one": {float64(1), true}, "float zero": {float64(0), false},
		"int one": {1, true}, "int zero": {0, false},
		"int64 one": {int64(1), true}, "int64 zero": {int64(0), false},
		"number one": {json.Number("1"), true}, "number zero": {json.Number("0"), false},
		"other number": {int64(2), false}, "nil": {nil, false},
	}
	for name, tc := range cases {
		if got := truthy(map[string]any{"more": tc.value}, "more"); got != tc.want {
			t.Errorf("%s: truthy(%#v) = %v, want %v", name, tc.value, got, tc.want)
		}
	}
	if truthy(map[string]any{}, "more") {
		t.Error("a missing flag must be falsy")
	}
	p := pagedPack(collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page", HasMorePath: "more"})
	doer := newDoer(map[string][]reply{
		"GET /base/items?page=1": {ok(`{"items":[{"id":"a"}],"more":1}`)},
		"GET /base/items?page=2": {ok(`{"items":[{"id":"b"}],"more":0}`)},
	})
	if got := payloadIDs(mustRun(t, baseOpts(p, doer))); !reflect.DeepEqual(got, []string{"a", "b"}) || doer.count() != 2 {
		t.Fatalf("ids = %v after %d requests", got, doer.count())
	}
}
