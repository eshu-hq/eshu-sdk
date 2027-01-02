// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/transport"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/collectorpack/engine"
)

const (
	probeBaseURL = "https://probe.example.com"
	probeEnv     = "PROBE_TOKEN"
)

// probe is one embedded pack plus cassette that proves an engine bound.
type probe struct {
	name     string
	pack     collectorpack.Pack
	cassette Cassette
	clock    func() time.Time
	check    func(out caseRun) error
}

// probePack is a minimal valid pack reading /items into
// observability.source_instance facts keyed by item id.
func probePack(mutate func(*collectorpack.Pack)) collectorpack.Pack {
	p := collectorpack.Pack{
		APIVersion: collectorpack.APIVersion,
		Metadata: collectorpack.Metadata{
			Name: "conformance-probe", Version: "1.0.0", SourceSystem: "conformance", CollectorKind: "http_pack",
		},
		Connection: collectorpack.Connection{AllowedHosts: []string{"probe.example.com"}},
		Auth:       collectorpack.Auth{Type: collectorpack.AuthBearer, SecretEnv: probeEnv},
		Limits: collectorpack.Limits{
			MaxPages: 5, MaxFacts: 50, MaxResponseBytes: 4096, MaxRetryAfterSeconds: 1,
			MaxFanoutConcurrency: 2, MaxEndpoints: 4,
		},
		Endpoints: []collectorpack.Endpoint{{ID: "items", Path: "/items", ItemsPath: "items"}},
		Mappings: []collectorpack.Mapping{{
			ID: "item", Endpoint: "items", Kind: "observability.source_instance",
			Identity: collectorpack.IdentitySpec{
				Mode: collectorpack.IdentityTemplate, Parts: []collectorpack.FieldSpec{{Literal: "probe:"}, {Path: "id"}},
			},
			Fields: map[string]collectorpack.FieldSpec{
				"source_instance_id": {Path: "id"},
				"name":               {Path: "name", OmitEmpty: true},
			},
		}},
	}
	if mutate != nil {
		mutate(&p)
	}
	return p.Normalized()
}

func ex(method, path, query, body string) Exchange {
	return Exchange{Method: method, Path: path, Query: query, Body: body}
}

func withLink(e Exchange, target string) Exchange {
	e.Headers = map[string]string{"Link": "<" + target + `>; rel="next"`}
	return e
}

func itemsBody(ids ...string) string {
	items := make([]map[string]string, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]string{"id": id})
	}
	data, _ := json.Marshal(map[string]any{"items": items})
	return string(data)
}

func probeCassette(exchanges ...Exchange) Cassette {
	return Cassette{BaseURL: probeBaseURL, Env: map[string]string{probeEnv: canary(probeEnv)}, Exchanges: exchanges}
}

func paginate(spec collectorpack.PaginationSpec) func(*collectorpack.Pack) {
	return func(p *collectorpack.Pack) { p.Endpoints[0].Pagination = &spec }
}

// expectRun asserts a successful run with exactly facts facts, exactly the
// listed warning kinds, and exactly requests HTTP requests.
func expectRun(facts, requests int, warnings ...collectorpack.WarningKind) func(caseRun) error {
	return func(out caseRun) error {
		if out.err != nil {
			return fmt.Errorf("run failed: %w", out.err)
		}
		if len(out.result.Facts) != facts {
			return fmt.Errorf("emitted %d facts, want %d", len(out.result.Facts), facts)
		}
		if got := len(out.doer.requests()); got != requests {
			return fmt.Errorf("sent %d requests, want %d", got, requests)
		}
		if want, have := warningSet(warnings), warningKinds(out.result.Warnings); !slices.Equal(want, have) {
			return fmt.Errorf("warnings %v, want %v", have, want)
		}
		return nil
	}
}

func expectErr(target error) func(caseRun) error {
	return func(out caseRun) error {
		if !errors.Is(out.err, target) {
			return fmt.Errorf("run error %v, want %v", out.err, target)
		}
		return nil
	}
}

func fanoutPack(ids []any, concurrency int) (collectorpack.Pack, map[string]any) {
	pack := probePack(func(p *collectorpack.Pack) {
		p.Endpoints[0] = collectorpack.Endpoint{
			ID: "items", Path: "/children/{id}", ItemsPath: "items",
			Fanout: &collectorpack.FanoutSpec{FromConfig: "ids", Param: "id", Concurrency: concurrency},
		}
	})
	return pack, map[string]any{"ids": ids}
}

// steppingClock returns start on its first read and advances by step on
// every later read, so a fan-out deadline cutoff is deterministic.
func steppingClock(start time.Time, step time.Duration) func() time.Time {
	var (
		mu sync.Mutex
		n  int
	)
	return func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		t := start.Add(time.Duration(n) * step)
		n++
		return t
	}
}

// boundsProbes covers every pagination mode, loop and origin guards, the
// max_pages, max_facts, and max_response_bytes bounds, the fan-out path-ID
// guard, and the fan-out deadline cutoff.
func boundsProbes() []probe {
	get := func(query, body string) Exchange { return ex("GET", "/items", query, body) }
	page := collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage, PageParam: "page", PerPageParam: "per_page", PageSize: 2}
	cursor := collectorpack.PaginationSpec{Mode: collectorpack.PaginationCursor, CursorParam: "cursor", NextCursorPath: "next"}
	unsafePack, unsafeConfig := fanoutPack([]any{"ok-1", "../etc", "a/b", "", strings.Repeat("a", 65)}, 2)
	unsafeCassette := probeCassette(ex("GET", "/children/ok-1", "", itemsBody("child-1")))
	unsafeCassette.Config = unsafeConfig
	deadlinePack, deadlineConfig := fanoutPack([]any{"c1", "c2", "c3", "c4", "c5"}, 1)
	deadlineCassette := probeCassette()
	for _, id := range []string{"c1", "c2", "c3", "c4", "c5"} {
		deadlineCassette.Exchanges = append(deadlineCassette.Exchanges, ex("GET", "/children/"+id, "", itemsBody(id)))
	}
	deadlineCassette.Config, deadlineCassette.DeadlineSeconds = deadlineConfig, 10
	return []probe{
		{
			name: "page", pack: probePack(paginate(page)),
			cassette: probeCassette(get("page=1&per_page=2", itemsBody("a", "b")), get("page=2&per_page=2", itemsBody("c"))),
			check:    expectRun(3, 2),
		},
		{
			name: "offset-total",
			pack: probePack(paginate(collectorpack.PaginationSpec{
				Mode: collectorpack.PaginationOffset, OffsetParam: "offset", LimitParam: "limit", PageSize: 2, TotalPath: "total",
			})),
			cassette: probeCassette(
				get("offset=0&limit=2", `{"items":[{"id":"a"},{"id":"b"}],"total":3}`),
				get("offset=2&limit=2", `{"items":[{"id":"c"}],"total":3}`),
			),
			check: expectRun(3, 2),
		},
		{
			name: "cursor-query", pack: probePack(paginate(cursor)),
			cassette: probeCassette(get("", `{"items":[{"id":"a"}],"next":"c2"}`), get("cursor=c2", `{"items":[{"id":"b"}],"next":""}`)),
			check:    expectRun(2, 2),
		},
		{
			name: "cursor-body",
			pack: probePack(func(p *collectorpack.Pack) {
				p.Endpoints[0].Method = collectorpack.MethodPost
				p.Endpoints[0].Body = map[string]any{"page": map[string]any{"after": ""}}
				p.Endpoints[0].Pagination = &collectorpack.PaginationSpec{
					Mode: collectorpack.PaginationCursor, CursorBodyPath: "page.after", NextCursorPath: "next",
				}
			}),
			cassette: probeCassette(
				Exchange{Method: "POST", Path: "/items", BodyContains: `"after":""`, Body: `{"items":[{"id":"a"}],"next":"c2"}`},
				Exchange{Method: "POST", Path: "/items", BodyContains: `"after":"c2"`, Body: `{"items":[{"id":"b"}]}`},
			),
			check: expectRun(2, 2),
		},
		{
			name: "next-link", pack: probePack(paginate(collectorpack.PaginationSpec{Mode: collectorpack.PaginationNextLink})),
			cassette: probeCassette(withLink(get("", itemsBody("a")), probeBaseURL+"/items?page=2"), get("page=2", itemsBody("b"))),
			check:    expectRun(2, 2),
		},
		{
			name: "cursor-loop", pack: probePack(paginate(cursor)),
			cassette: probeCassette(get("", `{"items":[{"id":"a"}],"next":"c2"}`), get("cursor=c2", `{"items":[{"id":"b"}],"next":"c2"}`)),
			check:    expectRun(2, 2, collectorpack.WarningDuplicateCursorLoop),
		},
		{
			name: "link-loop", pack: probePack(paginate(collectorpack.PaginationSpec{Mode: collectorpack.PaginationNextLink})),
			cassette: probeCassette(
				withLink(get("", itemsBody("a")), probeBaseURL+"/items?page=2"),
				withLink(get("page=2", itemsBody("b")), probeBaseURL+"/items?page=2"),
			),
			check: expectRun(2, 2, collectorpack.WarningDuplicateCursorLoop),
		},
		{
			name: "cross-origin-link", pack: probePack(paginate(collectorpack.PaginationSpec{Mode: collectorpack.PaginationNextLink})),
			cassette: probeCassette(withLink(get("", itemsBody("a")), "https://elsewhere.example.net/items?page=2")),
			check:    expectRun(1, 1, collectorpack.WarningCrossOriginLink),
		},
		{
			name: "max-pages", pack: probePack(func(p *collectorpack.Pack) { p.Limits.MaxPages = 2; paginate(page)(p) }),
			cassette: probeCassette(
				get("page=1&per_page=2", itemsBody("a", "b")), get("page=2&per_page=2", itemsBody("c", "d")),
				get("page=3&per_page=2", itemsBody("e", "f")),
			),
			check: expectRun(4, 2, collectorpack.WarningMaxPagesReached),
		},
		{
			name: "max-facts", pack: probePack(func(p *collectorpack.Pack) { p.Limits.MaxFacts = 2 }),
			cassette: probeCassette(get("", itemsBody("a", "b", "c"))),
			check:    expectErr(engine.ErrMaxFactsExceeded),
		},
		{
			name: "max-response-bytes", pack: probePack(func(p *collectorpack.Pack) { p.Limits.MaxResponseBytes = 1024 }),
			cassette: probeCassette(get("", `{"items":[{"id":"a","name":"`+strings.Repeat("x", 2048)+`"}]}`)),
			check:    expectErr(transport.ErrResponseTooLarge),
		},
		{
			name: "unsafe-path-ids", pack: unsafePack, cassette: unsafeCassette,
			check: expectRun(1, 1, collectorpack.WarningUnsafePathID),
		},
		{
			name: "deadline-cutoff", pack: deadlinePack, cassette: deadlineCassette,
			clock: steppingClock(defaultNow, 3*time.Second),
			check: expectRun(2, 2, collectorpack.WarningDeadlineCutoff),
		},
	}
}
