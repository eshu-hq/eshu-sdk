// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// fanoutPack fans out /teams/{team_id}/members over the teams endpoint.
func fanoutPack() collectorpack.Pack {
	p := basePack()
	p.Endpoints = []collectorpack.Endpoint{
		{ID: "teams", Path: "/teams", ItemsPath: "teams"},
		{
			ID: "members", Path: "/teams/{team_id}/members", ItemsPath: "members",
			Fanout: &collectorpack.FanoutSpec{FromEndpoint: "teams", ItemPath: "id", Param: "team_id", Concurrency: 2},
		},
	}
	p.Mappings[0].Endpoint = "members"
	p.Mappings[0].Identity.Parts = []collectorpack.FieldSpec{{Path: "team_id"}, {Literal: "/"}, {Path: "id"}}
	p.Mappings[0].Fields["provider"] = collectorpack.FieldSpec{Path: "team_id"}
	return p
}

func TestFanoutSkipsUnsafeIDsAndKeepsOrder(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{
		"GET /base/teams":            {ok(`{"teams":[{"id":"t2"},{"id":"t1"},{"id":"t2"},{"id":"../etc"},{"id":"a b"},{"name":"none"}]}`)},
		"GET /base/teams/t1/members": {ok(`{"members":[{"id":"m1"}]}`)},
		"GET /base/teams/t2/members": {ok(`{"members":[{"id":"m1","team_id":"spoofed"},{"id":"m2"}]}`)},
	})
	result := mustRun(t, baseOpts(fanoutPack(), doer))
	var keys []string
	for _, f := range result.Facts {
		keys = append(keys, f.StableFactKey)
	}
	if want := []string{"spoofed/m1", "t1/m1", "t2/m2"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
	if result.Stats.FanoutTasks != 2 || result.Stats.FanoutSkipped != 3 || doer.count() != 3 {
		t.Fatalf("stats = %+v requests = %d", result.Stats, doer.count())
	}
	want := []Warning{{EndpointID: "members", Kind: collectorpack.WarningUnsafePathID, Detail: "2 fan-out values skipped: " + ErrUnsafePathID.Error()}}
	if !reflect.DeepEqual(result.Warnings, want) {
		t.Fatalf("warnings = %+v", result.Warnings)
	}
}

func TestFanoutFromConfigWithBodyBinding(t *testing.T) {
	t.Parallel()
	p := fanoutPack()
	p.Endpoints = p.Endpoints[1:]
	ep := &p.Endpoints[0]
	ep.Path = "/members"
	ep.Method = collectorpack.MethodPost
	ep.Body = map[string]any{"team": "{{item.team_id}}"}
	ep.Fanout = &collectorpack.FanoutSpec{FromConfig: "teams", Param: "team_id"}
	doer := newDoer(map[string][]reply{
		`POST /base/members {"team":"t1"}`: {ok(`{"members":[{"id":"m1"}]}`)},
		`POST /base/members {"team":"t2"}`: {ok(`{"members":[{"id":"m2"}]}`)},
	})
	opts := baseOpts(p, doer)
	opts.Config = map[string]any{"teams": []any{"t1", "t2", ""}}
	result := mustRun(t, opts)
	if len(result.Facts) != 2 || result.Stats.FanoutTasks != 2 || result.Stats.FanoutSkipped != 1 {
		t.Fatalf("result = %+v", result)
	}
	opts.Config = map[string]any{"teams": "t1"}
	runErr(t, opts, ErrMissingConfig)
}

func TestFanoutTaskErrorFailsRun(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{
		"GET /base/teams":            {ok(`{"teams":[{"id":"t1"},{"id":"t2"},{"id":"t3"}]}`)},
		"GET /base/teams/t1/members": {ok(`{"members":[{"id":"m1"}]}`)},
		"GET /base/teams/t3/members": {ok(`{"members":[{"id":"m3"}]}`)},
	})
	if _, err := Run(t.Context(), baseOpts(fanoutPack(), doer)); err == nil {
		t.Fatal("Run() error = nil, want the unrouted t2 failure")
	}
}

func TestFanoutDeadlineCutoff(t *testing.T) {
	t.Parallel()
	p := fanoutPack()
	p.Endpoints[1].Fanout.Concurrency = 1
	doer := newDoer(map[string][]reply{
		"GET /base/teams":            {ok(`{"teams":[{"id":"t1"},{"id":"t2"},{"id":"t3"},{"id":"t4"}]}`)},
		"GET /base/teams/t1/members": {ok(`{"members":[{"id":"m1"}]}`)},
		"GET /base/teams/t2/members": {ok(`{"members":[{"id":"m2"}]}`)},
	})
	var calls atomic.Int64
	opts := baseOpts(p, doer)
	// Each clock read advances 3s: start=0s, then dispatch checks at 3s, 6s, 9s.
	opts.Clock = func() time.Time { return testNow.Add(time.Duration(calls.Add(1)-1) * 3 * time.Second) }
	opts.Deadline = testNow.Add(10 * time.Second)
	result := mustRun(t, opts)
	want := []Warning{{EndpointID: "members", Kind: collectorpack.WarningDeadlineCutoff, Detail: "2 fan-out tasks not dispatched"}}
	if !reflect.DeepEqual(result.Warnings, want) || len(result.Facts) != 2 {
		t.Fatalf("result = %+v", result)
	}
	if result.Stats.FanoutTasks != 2 || result.Stats.FanoutSkipped != 2 {
		t.Fatalf("stats = %+v", result.Stats)
	}
}

func TestFanoutHonorsParentCancellation(t *testing.T) {
	t.Parallel()
	doer := newDoer(map[string][]reply{"GET /base/teams": {ok(`{"teams":[{"id":"t1"}]}`)}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Run(ctx, baseOpts(fanoutPack(), doer)); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v, want context.Canceled", err)
	}
}

func TestFirstErrorPrefersRootCause(t *testing.T) {
	t.Parallel()
	root := errors.New("root")
	if got := firstError([]error{nil, context.Canceled, root}); got != root {
		t.Fatalf("firstError = %v", got)
	}
	if got := firstError([]error{nil, context.Canceled}); got != context.Canceled {
		t.Fatalf("firstError = %v", got)
	}
	if firstError(nil) != nil {
		t.Fatal("firstError(nil) != nil")
	}
}

func TestScopeCursorStrategies(t *testing.T) {
	t.Parallel()
	body := `{"items":[{"id":"a","ts":"2026-01-02T00:00:00Z"},{"id":"b","ts":"2026-01-03T00:00:00.5Z"},{"id":"c","ts":"not-a-time"},{"id":"d","ts":"2026-01-01T00:00:00Z"},{"id":"e"}]}`
	cases := []struct {
		strategy collectorpack.CursorStrategy
		incoming string
		want     string
	}{
		{collectorpack.CursorMaxRFC3339, "", "2026-01-03T00:00:00.5Z"},
		{collectorpack.CursorMaxRFC3339, "2027-01-01T00:00:00Z", "2027-01-01T00:00:00Z"},
		{collectorpack.CursorMaxLex, "", "not-a-time"},
		{collectorpack.CursorLastValue, "old", "2026-01-01T00:00:00Z"},
	}
	for _, tc := range cases {
		t.Run(string(tc.strategy)+"/"+tc.incoming, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Endpoints[0].ScopeCursor = &collectorpack.ScopeCursorSpec{Field: "ts", Strategy: tc.strategy}
			opts := baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(body)}}))
			opts.ScopeCursor = tc.incoming
			if got := mustRun(t, opts).NextCursor; got != tc.want {
				t.Fatalf("NextCursor = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLookupCacheFeedsLookupTransform(t *testing.T) {
	t.Parallel()
	p := basePack()
	p.Endpoints = append([]collectorpack.Endpoint{{
		ID: "teams", Path: "/teams", ItemsPath: "teams",
		LookupCache: &collectorpack.LookupCacheSpec{Name: "team_names", KeyPath: "id", ValuePath: "name"},
	}}, p.Endpoints...)
	p.Mappings[0].Fields["name"] = collectorpack.FieldSpec{
		Path: "team", Transforms: []collectorpack.Transform{{Op: collectorpack.OpLookup, Cache: "team_names"}},
		Default: "unknown",
	}
	doer := newDoer(map[string][]reply{
		"GET /base/teams": {ok(`{"teams":[{"id":"t1","name":"Core"},{"id":"t1","name":"Dup"},{"id":"t2"},{"id":3,"name":"Num"}]}`)},
		"GET /base/items": {ok(`{"items":[{"id":"a","team":"t1"},{"id":"b","team":"t2"},{"id":"c","team":3},{"id":"d","team":{"x":1}}]}`)},
	})
	result := mustRun(t, baseOpts(p, doer))
	var names []any
	for _, f := range result.Facts {
		names = append(names, f.Payload["name"])
	}
	if want := []any{"Core", "unknown", "Num", "unknown"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
}
