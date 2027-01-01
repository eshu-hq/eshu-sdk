// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

func runWith(reduce ReduceFunc, fixtures ...Fixture) Report {
	return Run(Request{Manifest: testManifest(), Fixtures: fixtures, Reduce: reduce})
}

func TestRunPassesAnOrderIndependentReducer(t *testing.T) {
	t.Parallel()
	report := runWith(goodReduce, testFixtures()...)
	if !report.OK() || report.Status != StatusPassed {
		t.Fatalf("report = %+v", report)
	}
	s := report.Summary
	if s.FixtureCount != 1 || s.InputFactCount != 3 || s.IntentCount != 3 || s.PermutationCount < 3 ||
		!s.DeterminismChecked || !s.IdempotentReemissionChecked {
		t.Fatalf("summary = %+v", s)
	}
	if report.SchemaVersion != "eshu.extension.conformance.v1" || report.Mode != ModeFixture ||
		report.ComponentID != "example.reducer" || report.ComponentVersion != "0.1.0" {
		t.Fatalf("report identity = %+v", report)
	}
	raw, err := json.Marshal(report)
	if err != nil || !strings.Contains(string(raw), `"schema_version":"eshu.extension.conformance.v1"`) {
		t.Fatalf("report JSON: %s %v", raw, err)
	}
}

func TestRunRequestLevelFindings(t *testing.T) {
	t.Parallel()
	badManifest := testManifest()
	badManifest.Spec.ComponentType = "collector"
	tests := []struct {
		name string
		req  Request
		want FindingCode
	}{
		{"mode", Request{Manifest: testManifest(), Fixtures: testFixtures(), Reduce: goodReduce, Mode: "live"}, FindingUnsupportedMode},
		{"manifest", Request{Manifest: badManifest, Fixtures: testFixtures(), Reduce: goodReduce}, FindingManifestInvalid},
		{"no fixtures", Request{Manifest: testManifest(), Reduce: goodReduce}, FindingFixtureRequired},
		{"no reducer", Request{Manifest: testManifest(), Fixtures: testFixtures()}, FindingReducerRequired},
	}
	for _, tt := range tests {
		report := Run(tt.req)
		if report.OK() || !hasCode(report, tt.want) {
			t.Errorf("%s: %+v", tt.name, report)
		}
		if tt.want != FindingUnsupportedMode && report.ComponentID == "" {
			t.Errorf("%s: component id missing from the report", tt.name)
		}
	}
	if report := Run(Request{Manifest: testManifest(), Fixtures: testFixtures(), Reduce: goodReduce, Mode: ModeCompose}); !report.OK() || report.Mode != ModeCompose {
		t.Errorf("compose mode must be accepted and preserved: %+v", report)
	}
}

func TestRunFixtureRequestChecks(t *testing.T) {
	t.Parallel()
	mutations := map[string]func(*reducer.Request){
		"invalid request":    func(r *reducer.Request) { r.GrantID = "" },
		"contract drift":     func(r *reducer.Request) { r.Contract.Labels = []string{"Service"} },
		"contract version":   func(r *reducer.Request) { r.Contract.Facts[0].SchemaVersions = []string{"1.0.0", "1.1.0"} },
		"contract fact kind": func(r *reducer.Request) { r.Contract.Facts[0].Kind = "example.other" },
		"contract fact count": func(r *reducer.Request) {
			r.Contract.Facts = append(r.Contract.Facts, reducer.FactDeclaration{Kind: "x.y", SchemaVersions: []string{"1.0.0"}})
		},
		"facts quota":   func(r *reducer.Request) { r.Quotas.MaxFactsPerGeneration = 5000 },
		"intents quota": func(r *reducer.Request) { r.Quotas.MaxIntentsPerClaim = 5000 },
		"bytes quota":   func(r *reducer.Request) { r.Quotas.MaxBytesPerIntent = 65536 },
	}
	for name, mutate := range mutations {
		fixture := testFixtures()[0]
		mutate(&fixture.Request)
		report := runWith(goodReduce, fixture)
		if report.OK() || !hasCode(report, FindingFixtureContractFailed) {
			t.Errorf("%s: %+v", name, report)
		}
	}
	reordered := testFixtures()[0]
	reordered.Request.Contract.Labels = []string{"Workload", "Service"}
	if report := runWith(goodReduce, reordered); !report.OK() {
		t.Errorf("declaration order must not matter: %+v", report)
	}
}

func TestRunHandlerFailures(t *testing.T) {
	t.Parallel()
	failing := func(context.Context, reducer.Request) ([]reducer.Intent, error) {
		return nil, errors.New("password=hunter2 provider detail")
	}
	panicking := func(context.Context, reducer.Request) ([]reducer.Intent, error) { panic("token=abc") }
	for name, reduce := range map[string]ReduceFunc{"error": failing, "panic": panicking} {
		report := runWith(reduce, testFixtures()...)
		if report.OK() || !hasCode(report, FindingHandlerFailed) {
			t.Errorf("%s: %+v", name, report)
		}
		raw, _ := json.Marshal(report)
		if strings.Contains(string(raw), "hunter2") || strings.Contains(string(raw), "token=abc") {
			t.Errorf("%s: handler text leaked into the report: %s", name, raw)
		}
	}
	calls := 0
	failsLater := func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
		calls++
		if calls == 2 {
			return nil, errors.New("flaky")
		}
		return goodReduce(ctx, req)
	}
	if report := runWith(failsLater, testFixtures()...); !hasCode(report, FindingHandlerFailed) {
		t.Errorf("a failure on re-emission must be reported: %+v", report)
	}
	calls = 0
	failsOnPermutation := func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
		calls++
		if calls == 3 {
			return nil, errors.New("flaky")
		}
		return goodReduce(ctx, req)
	}
	if report := runWith(failsOnPermutation, testFixtures()...); !hasCode(report, FindingHandlerFailed) {
		t.Errorf("a failure on a permutation must be reported: %+v", report)
	}
}

func TestRunRejectsBadIntents(t *testing.T) {
	t.Parallel()
	mutate := func(edit func(*reducer.NodeIntent)) ReduceFunc {
		return func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
			intents, _ := goodReduce(ctx, req)
			node := intents[0].(reducer.NodeIntent)
			edit(&node)
			intents[0] = node
			return intents, nil
		}
	}
	tests := []struct {
		name   string
		reduce ReduceFunc
		want   FindingCode
	}{
		{"missing retraction key", mutate(func(n *reducer.NodeIntent) { n.RetractionKey = "" }), FindingIntentInvalid},
		{"missing truth layer", mutate(func(n *reducer.NodeIntent) { n.TruthLayer = "" }), FindingIntentInvalid},
		{"invalid truth layer", mutate(func(n *reducer.NodeIntent) { n.TruthLayer = "guess" }), FindingIntentInvalid},
		{"confidence above 1", mutate(func(n *reducer.NodeIntent) { n.Confidence = 1.5 }), FindingIntentInvalid},
		{"confidence below 0", mutate(func(n *reducer.NodeIntent) { n.Confidence = -0.1 }), FindingIntentInvalid},
		{"confidence nan", mutate(func(n *reducer.NodeIntent) { n.Confidence = math.NaN() }), FindingIntentInvalid},
		{"raw cypher", mutate(func(n *reducer.NodeIntent) { n.Properties = map[string]any{"note": "MATCH (n) DETACH DELETE n"} }), FindingUnsafeContent},
		{"raw sql", mutate(func(n *reducer.NodeIntent) { n.Identity = map[string]string{"name": "SELECT * FROM users"} }), FindingUnsafeContent},
		{"secret key", mutate(func(n *reducer.NodeIntent) { n.Properties = map[string]any{"api_key": "x"} }), FindingUnsafeContent},
		{"undeclared label", mutate(func(n *reducer.NodeIntent) { n.Label = "Database" }), FindingUndeclaredSurface},
		{"duplicate key", func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
			intents, _ := goodReduce(ctx, req)
			return append(intents, intents[0]), nil
		}, FindingDuplicateIdempotencyKey},
		{"undeclared edge", func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
			edge := reducer.EdgeIntent{
				Assertion: assertion("e1"), RelType: "OWNS",
				From: reducer.NodeRef{Label: "Service", Identity: map[string]string{"n": "a"}},
				To:   reducer.NodeRef{Label: "Workload", Identity: map[string]string{"n": "b"}},
			}
			return []reducer.Intent{edge}, nil
		}, FindingUndeclaredSurface},
		{"undeclared finding kind", func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
			finding := reducer.FindingIntent{
				Assertion: assertion("f1"), Kind: "other_kind",
				Subject:  reducer.NodeRef{Label: "Workload", Identity: map[string]string{"n": "b"}},
				Severity: reducer.SeverityLow,
			}
			return []reducer.Intent{finding}, nil
		}, FindingUndeclaredSurface},
		{"too many intents", func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
			var out []reducer.Intent
			for i := 0; i < 101; i++ {
				out = append(out, nodeFor("k"+strings.Repeat("a", i)))
			}
			return out, nil
		}, FindingQuotaExceeded},
		{"oversize intent", mutate(func(n *reducer.NodeIntent) { n.Properties = map[string]any{"blob": strings.Repeat("a", 5000)} }), FindingQuotaExceeded},
	}
	for _, tt := range tests {
		report := runWith(tt.reduce, testFixtures()...)
		if report.OK() || !hasCode(report, tt.want) {
			t.Errorf("%s: want %s, got %+v", tt.name, tt.want, report.Findings)
		}
	}
}

func TestRunCapsFindingsPerFixture(t *testing.T) {
	t.Parallel()
	flood := func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
		out := make([]reducer.Intent, 40)
		for i := range out {
			n := nodeFor("k" + strings.Repeat("a", i))
			n.Confidence = 2
			out[i] = n
		}
		return out, nil
	}
	report := runWith(flood, testFixtures()...)
	if len(report.Findings) != maxFindingsPerFixture {
		t.Fatalf("findings = %d, want capped at %d", len(report.Findings), maxFindingsPerFixture)
	}
}

func TestRunProvesOrderIndependence(t *testing.T) {
	t.Parallel()
	firstWins := func(_ context.Context, req reducer.Request) ([]reducer.Intent, error) {
		first := req.Facts[0].StableKey
		out := []reducer.Intent{nodeFor("summary")}
		node := out[0].(reducer.NodeIntent)
		node.Properties = map[string]any{"first": first}
		out[0] = node
		return out, nil
	}
	report := runWith(firstWins, testFixtures()...)
	if report.OK() || !hasCode(report, FindingNondeterministicOutput) {
		t.Fatalf("an order-dependent reducer must fail: %+v", report)
	}
	dropsLast := func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
		out, _ := goodReduce(ctx, req)
		return out[:len(out)-1], nil
	}
	if report := runWith(dropsLast, testFixtures()...); !hasCode(report, FindingNondeterministicOutput) {
		t.Fatalf("dropping an intent for some orders must fail: %+v", report)
	}
}

func TestRunProvesIdempotentReemission(t *testing.T) {
	t.Parallel()
	calls := 0
	counter := func(_ context.Context, req reducer.Request) ([]reducer.Intent, error) {
		calls++
		node := nodeFor("only")
		node.Properties = map[string]any{"call": calls}
		return []reducer.Intent{node}, nil
	}
	report := runWith(counter, testFixtures()...)
	if report.OK() || !hasCode(report, FindingReemissionMismatch) {
		t.Fatalf("a reducer whose output changes between runs must fail: %+v", report)
	}
}

func TestRunDoesNotLetTheReducerMutateFixtures(t *testing.T) {
	t.Parallel()
	mutating := func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error) {
		req.Facts[0].Payload["name"] = "mutated"
		return goodReduce(ctx, req)
	}
	fixtures := testFixtures()
	if report := runWith(mutating, fixtures...); !report.OK() {
		t.Fatalf("report = %+v", report)
	}
	if fixtures[0].Request.Facts[0].Payload["name"] != "svc-a" {
		t.Fatal("the harness must hand the reducer a deep copy")
	}
}

func TestRunWithOneFactIsAdvisory(t *testing.T) {
	t.Parallel()
	report := runWith(goodReduce, Fixture{Name: "one", Request: testRequest("only")})
	if !report.OK() || !hasCode(report, FindingDeterminismUnverified) {
		t.Fatalf("report = %+v", report)
	}
	if report.Summary.DeterminismChecked || !report.Summary.IdempotentReemissionChecked {
		t.Fatalf("summary = %+v", report.Summary)
	}
	if finding := report.Findings[0]; finding.BlocksPublication || finding.BlocksHostedActivation || finding.FixtureIndex == nil || *finding.FixtureIndex != 0 {
		t.Fatalf("finding = %+v", finding)
	}
}

func TestPermutations(t *testing.T) {
	t.Parallel()
	if len(permutations(0)) != 0 || len(permutations(1)) != 0 {
		t.Fatal("fewer than two facts has no reordering")
	}
	for n := 2; n <= 9; n++ {
		perms := permutations(n)
		if len(perms) == 0 {
			t.Fatalf("n=%d: no permutations", n)
		}
		seen := map[string]bool{}
		for _, p := range perms {
			if len(p.order) != n {
				t.Fatalf("n=%d %s: length %d", n, p.name, len(p.order))
			}
			covered := make([]bool, n)
			identity := true
			for i, from := range p.order {
				if from < 0 || from >= n || covered[from] {
					t.Fatalf("n=%d %s is not a permutation: %v", n, p.name, p.order)
				}
				covered[from] = true
				identity = identity && from == i
			}
			if identity {
				t.Fatalf("n=%d %s is the identity", n, p.name)
			}
			key := fmtOrder(p.order)
			if seen[key] {
				t.Fatalf("n=%d duplicate permutation %v", n, p.order)
			}
			seen[key] = true
		}
	}
}

func fmtOrder(order []int) string {
	raw, _ := json.Marshal(order)
	return string(raw)
}

func TestCloneRequestErrors(t *testing.T) {
	t.Parallel()
	req := testRequest("a")
	req.Facts[0].Payload["bad"] = math.NaN()
	if _, err := cloneRequest(req); err == nil {
		t.Fatal("a non-serializable request must fail to clone")
	}
	good, err := cloneRequest(testRequest("a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := good.Facts[0].Payload["replicas"].(json.Number); !ok {
		t.Fatalf("numbers must clone as json.Number like stream.Run, got %T", good.Facts[0].Payload["replicas"])
	}
}

func TestReorderDoesNotAliasTheFactSlice(t *testing.T) {
	t.Parallel()
	req := testRequest("a", "b")
	out := reorder(req, []int{1, 0})
	if out.Facts[0].StableKey != "b" || req.Facts[0].StableKey != "a" {
		t.Fatal("reorder must copy, not mutate the original")
	}
}

func TestCompareOrdersDescribesDifferences(t *testing.T) {
	t.Parallel()
	want, err := reducer.CanonicalOrder([]reducer.Intent{nodeFor("a"), nodeFor("b")})
	if err != nil {
		t.Fatal(err)
	}
	diff, err := compareOrders(want, []reducer.Intent{nodeFor("a"), nodeFor("c")})
	if err != nil || !strings.Contains(diff, "1 intents missing, 1 unexpected") {
		t.Fatalf("diff = %q, %v", diff, err)
	}
	if diff, err := compareOrders(want, []reducer.Intent{nodeFor("b"), nodeFor("a")}); diff != "" || err != nil {
		t.Fatalf("same set in another order must compare equal: %q %v", diff, err)
	}
	if _, err := compareOrders(want, []reducer.Intent{nil}); err == nil {
		t.Fatal("a nil intent must surface as an error")
	}
}

func TestRunReportsUncanonicalizableOutput(t *testing.T) {
	t.Parallel()
	nilIntent := func(context.Context, reducer.Request) ([]reducer.Intent, error) {
		return []reducer.Intent{nil}, nil
	}
	report := runWith(nilIntent, testFixtures()...)
	if report.OK() || !hasCode(report, FindingIntentInvalid) {
		t.Fatalf("report = %+v", report)
	}
}
