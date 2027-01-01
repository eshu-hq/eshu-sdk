// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRequestValidate(t *testing.T) {
	t.Parallel()
	if err := validRequest().Validate(); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Request)
		want   error
	}{
		{"protocol", func(r *Request) { r.ProtocolVersion = "reducer-sdk/v9" }, ErrUnsupportedProtocol},
		{"contract protocol", func(r *Request) { r.Contract.ProtocolVersion = "x" }, ErrInvalidRequest},
		{"blank grant", func(r *Request) { r.GrantID = " " }, ErrInvalidRequest},
		{"control grant", func(r *Request) { r.GrantID = "a\nb" }, ErrInvalidRequest},
		{"claim attempt", func(r *Request) { r.Claim.Attempt = 0 }, ErrInvalidClaim},
		{"claim deadline", func(r *Request) { r.Claim.Deadline = time.Time{} }, ErrInvalidClaim},
		{"claim domain", func(r *Request) { r.Claim.Domain = "Bad Domain" }, ErrInvalidClaim},
		{"claim blank scope", func(r *Request) { r.Claim.Scope.Kind = "" }, ErrInvalidClaim},
		{"claim fencing", func(r *Request) { r.Claim.FencingToken = "" }, ErrInvalidClaim},
		{"quota zero", func(r *Request) { r.Quotas.MaxIntentsPerClaim = 0 }, ErrInvalidQuota},
		{"quota ceiling", func(r *Request) { r.Quotas.MaxBytesPerIntent = MaxBytesPerIntentCeiling + 1 }, ErrInvalidQuota},
		{"contract no facts", func(r *Request) { r.Contract.Facts = nil }, ErrInvalidContract},
		{"too many facts", func(r *Request) { r.Quotas.MaxFactsPerGeneration = 1 }, ErrQuotaExceeded},
		{"undeclared kind", func(r *Request) { r.Facts[0].Kind = "other.kind" }, ErrInvalidFact},
		{"undeclared version", func(r *Request) { r.Facts[0].SchemaVersion = "9.9.9" }, ErrInvalidFact},
		{"blank stable key", func(r *Request) { r.Facts[0].StableKey = "" }, ErrInvalidFact},
		{"zero observed", func(r *Request) { r.Facts[0].ObservedAt = time.Time{} }, ErrInvalidFact},
		{"nil payload", func(r *Request) { r.Facts[0].Payload = nil }, ErrInvalidFact},
		{"secret payload key", func(r *Request) { r.Facts[0].Payload["password"] = "x" }, ErrInvalidFact},
		{"credential url", func(r *Request) { r.Facts[0].Payload["u"] = "postgres://u:p@h/db" }, ErrInvalidFact},
		{"duplicate fact", func(r *Request) { r.Facts[1] = r.Facts[0] }, ErrInvalidFact},
	}
	for _, tt := range tests {
		req := validRequest()
		tt.mutate(&req)
		if err := req.Validate(); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestContractValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func(*Contract)
	}{
		{"protocol", func(c *Contract) { c.ProtocolVersion = "" }},
		{"no facts", func(c *Contract) { c.Facts = nil }},
		{"bad kind", func(c *Contract) { c.Facts[0].Kind = "Bad Kind" }},
		{"duplicate kind", func(c *Contract) { c.Facts[1].Kind = c.Facts[0].Kind }},
		{"no versions", func(c *Contract) { c.Facts[0].SchemaVersions = nil }},
		{"bad version", func(c *Contract) { c.Facts[0].SchemaVersions = []string{"one"} }},
		{"no surface", func(c *Contract) { c.Labels, c.EdgeTypes, c.FindingKinds = nil, nil, nil }},
		{"bad label", func(c *Contract) { c.Labels = []string{"Bad) DETACH DELETE (n"} }},
		{"duplicate label", func(c *Contract) { c.Labels = []string{"A", "A"} }},
		{"bad edge", func(c *Contract) { c.EdgeTypes = []string{"has space"} }},
		{"bad finding", func(c *Contract) { c.FindingKinds = []string{"Upper"} }},
	}
	for _, tt := range tests {
		c := validContract()
		tt.mutate(&c)
		if err := c.Validate(); !errors.Is(err, ErrInvalidContract) && !errors.Is(err, ErrUnsupportedProtocol) {
			t.Errorf("%s: err = %v, want ErrInvalidContract", tt.name, err)
		}
	}
	c := validContract()
	if !c.AllowsLabel("Service") || c.AllowsLabel("Nope") || !c.AllowsEdgeType("DEPLOYS_TO") ||
		c.AllowsEdgeType("X") || !c.AllowsFindingKind("orphaned_workload") || c.AllowsFindingKind("x") {
		t.Fatal("Allows* helpers disagree with the declared surface")
	}
}

func TestRequestStrictJSONRoundTrip(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(validRequest())
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	var back Request
	if err := decoder.Decode(&back); err != nil {
		t.Fatalf("strict decode: %v", err)
	}
	if err := back.Validate(); err != nil {
		t.Fatalf("round-tripped request invalid: %v", err)
	}
	withExtra := strings.Replace(string(raw), `"grant_id"`, `"dsn":"x","grant_id"`, 1)
	decoder = json.NewDecoder(strings.NewReader(withExtra))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&back); err == nil {
		t.Fatal("unknown field must be rejected by the strict decoder")
	}
}

func TestQuotasValidateBounds(t *testing.T) {
	t.Parallel()
	ok := Quotas{MaxFactsPerGeneration: MaxFactsPerGenerationCeiling, MaxIntentsPerClaim: 1, MaxBytesPerIntent: 1}
	if err := ok.Validate(); err != nil {
		t.Fatalf("boundary quotas rejected: %v", err)
	}
	for _, q := range []Quotas{
		{MaxFactsPerGeneration: MaxFactsPerGenerationCeiling + 1, MaxIntentsPerClaim: 1, MaxBytesPerIntent: 1},
		{MaxFactsPerGeneration: 1, MaxIntentsPerClaim: MaxIntentsPerClaimCeiling + 1, MaxBytesPerIntent: 1},
		{MaxFactsPerGeneration: -1, MaxIntentsPerClaim: 1, MaxBytesPerIntent: 1},
	} {
		if err := q.Validate(); !errors.Is(err, ErrInvalidQuota) {
			t.Errorf("quotas %+v: err = %v, want ErrInvalidQuota", q, err)
		}
	}
}

func TestStateValid(t *testing.T) {
	t.Parallel()
	for _, s := range []State{StateComplete, StateRetryable, StateTerminal} {
		if !s.Valid() {
			t.Errorf("%s should be valid", s)
		}
	}
	if State("partial").Valid() || State("").Valid() {
		t.Error("unknown states must be invalid")
	}
}

func TestStatusValidate(t *testing.T) {
	t.Parallel()
	good := []Status{
		{Class: StatusProgress, IntentCount: 2},
		{Class: StatusWarning, WarningCount: 1, Partial: true},
		{Class: StatusFailure, FailureClass: "source_unavailable", RetryAfterSeconds: 30},
		{Class: StatusComplete, LatencyMS: 5},
	}
	for _, s := range good {
		if err := s.Validate(); err != nil {
			t.Errorf("%+v: %v", s, err)
		}
	}
	bad := []Status{
		{Class: "bogus"},
		{Class: StatusFailure},
		{Class: StatusProgress, IntentCount: -1},
		{Class: StatusProgress, RetryAfterSeconds: -1},
		{Class: StatusProgress, FailureClass: "bad\nclass"},
	}
	for _, s := range bad {
		if err := s.Validate(); !errors.Is(err, ErrInvalidStatus) {
			t.Errorf("%+v: err = %v, want ErrInvalidStatus", s, err)
		}
	}
}
