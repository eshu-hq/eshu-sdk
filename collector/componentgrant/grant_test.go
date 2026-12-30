// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant

import (
	"testing"
	"time"
)

const (
	testProducerID = "dev.eshu.collector.document_import"
	testVersion    = "0.1.0"
	testScope      = "documentation"
)

func baseGrant(now time.Time) ProducerGrant {
	return ProducerGrant{
		ProducerID:     testProducerID,
		Version:        testVersion,
		Kind:           "documentation_document",
		SchemaVersions: []string{"1.0.0"},
		Scope:          testScope,
		ExpiresAt:      now.Add(time.Hour),
	}
}

func sectionGrant(now time.Time) ProducerGrant {
	return ProducerGrant{
		ProducerID:     testProducerID,
		Version:        testVersion,
		Kind:           "documentation_section",
		SchemaVersions: []string{"1.1.0"},
		Scope:          testScope,
		ExpiresAt:      now.Add(time.Hour),
	}
}

func mutateGrant(now time.Time, mutate func(*ProducerGrant)) []ProducerGrant {
	grant := baseGrant(now)
	mutate(&grant)
	return []ProducerGrant{grant}
}

func TestReasonConstantsPinned(t *testing.T) {
	t.Parallel()

	pinned := map[string]string{
		"ReasonGranted":          ReasonGranted,
		"ReasonNoMatchingGrant":  ReasonNoMatchingGrant,
		"ReasonRevoked":          ReasonRevoked,
		"ReasonExpired":          ReasonExpired,
		"ReasonScopeMismatch":    ReasonScopeMismatch,
		"ReasonSchemaNotCovered": ReasonSchemaNotCovered,
		"ReasonGrantsUnreadable": ReasonGrantsUnreadable,
	}
	want := map[string]string{
		"ReasonGranted":          "granted",
		"ReasonNoMatchingGrant":  "no_matching_grant",
		"ReasonRevoked":          "revoked",
		"ReasonExpired":          "expired",
		"ReasonScopeMismatch":    "scope_mismatch",
		"ReasonSchemaNotCovered": "schema_not_covered",
		"ReasonGrantsUnreadable": "grants_unreadable",
	}
	for name, got := range pinned {
		if got != want[name] {
			t.Errorf("%s = %q, want %q", name, got, want[name])
		}
	}
}

func TestDocumentationGovernedKinds(t *testing.T) {
	t.Parallel()

	got := DocumentationGovernedKinds()
	want := []GovernedKind{
		{Kind: "documentation_document", SchemaVersion: "1.0.0"},
		{Kind: "documentation_section", SchemaVersion: "1.1.0"},
	}
	if len(got) != len(want) {
		t.Fatalf("DocumentationGovernedKinds = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("DocumentationGovernedKinds[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
	got[0].SchemaVersion = "9.9.9"
	if fresh := DocumentationGovernedKinds(); fresh[0].SchemaVersion != "1.0.0" {
		t.Fatalf("mutating a returned slice poisoned a later call: %+v", fresh)
	}

	if version, ok := GovernedSchemaVersion(want, " documentation_section "); !ok || version != "1.1.0" {
		t.Fatalf("GovernedSchemaVersion(trimmed) = (%q, %v), want (1.1.0, true)", version, ok)
	}
	if _, ok := GovernedSchemaVersion(want, "dev.example.custom"); ok {
		t.Fatal("GovernedSchemaVersion admitted a kind outside the set")
	}
	if _, ok := GovernedSchemaVersion(nil, "documentation_document"); ok {
		t.Fatal("GovernedSchemaVersion admitted a kind with an empty governed set")
	}
	if _, ok := GovernedSchemaVersion([]GovernedKind{{Kind: "", SchemaVersion: ""}}, ""); ok {
		t.Fatal("GovernedSchemaVersion admitted a blank kind")
	}
	if _, ok := GovernedSchemaVersion([]GovernedKind{{Kind: "documentation_document", SchemaVersion: ""}}, "documentation_document"); ok {
		t.Fatal("GovernedSchemaVersion admitted an entry with blank schema version")
	}
}

func TestNormalizeGrantVersion(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"0.1.0":   "v0.1.0",
		"v0.1.0":  "v0.1.0",
		" 1.2.3 ": "v1.2.3",
		"":        "v",
	} {
		if got := NormalizeGrantVersion(in); got != want {
			t.Errorf("NormalizeGrantVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEvaluateEmissionMatrix(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	governed := DocumentationGovernedKinds()

	tests := []struct {
		name          string
		grants        []ProducerGrant
		governed      []GovernedKind
		producerID    string
		version       string
		kind          string
		schemaVersion string
		scopes        []string
		wantAllowed   bool
		wantGoverned  bool
		wantReason    string
	}{
		{
			name: "live grant allows exact match", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
		{
			name: "whitespace kind matches after trim", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: " documentation_document ",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
		{
			name: "padded schema version denied exact-byte", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: " 1.0.0 ", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonSchemaNotCovered,
		},
		{
			name:       "padded grant scope denied exact-byte",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.Scope = " " + testScope + " " }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonScopeMismatch,
		},
		{
			name:       "revoked grant denied",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.Revoked = true }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonRevoked,
		},
		{
			name:       "expired grant denied",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.ExpiresAt = now.Add(-time.Second) }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonExpired,
		},
		{
			name:       "zero expires_at is expired",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.ExpiresAt = time.Time{} }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonExpired,
		},
		{
			name:       "boundary equality now == expires_at is expired",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.ExpiresAt = now }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonExpired,
		},
		{
			name:       "v prefix on grant version matches bare manifest version",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.Version = "v0.1.0" }),
			producerID: testProducerID, version: "0.1.0", kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
		{
			name: "v prefix on manifest version matches bare grant version", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: "v0.1.0", kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
		{
			name: "wrong producer id denied", grants: []ProducerGrant{baseGrant(now)},
			producerID: "dev.eshu.collector.other", version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonNoMatchingGrant,
		},
		{
			name: "padded producer id denied byte-equal", grants: []ProducerGrant{baseGrant(now)},
			producerID: " " + testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonNoMatchingGrant,
		},
		{
			name: "wrong version denied", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: "0.2.0", kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonNoMatchingGrant,
		},
		{
			name: "wrong scope denied", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{"git"},
			wantGoverned: true, wantReason: ReasonScopeMismatch,
		},
		{
			name:       "empty grant scope never matches",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.Scope = "" }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{"", "   "},
			wantGoverned: true, wantReason: ReasonScopeMismatch,
		},
		{
			name: "governed kind without a grant for it denied", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_section",
			schemaVersion: "1.1.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonNoMatchingGrant,
		},
		{
			name:       "grant schema list missing governed version denied",
			grants:     mutateGrant(now, func(g *ProducerGrant) { g.SchemaVersions = []string{"0.9.0"} }),
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonSchemaNotCovered,
		},
		{
			name: "wrong schema version denied", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "2.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonSchemaNotCovered,
		},
		{
			name: "schema version is exact string with no v normalization", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "v1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonSchemaNotCovered,
		},
		{
			name: "non-governed custom kind denied fail-closed", grants: []ProducerGrant{baseGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "dev.example.custom",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: false, wantReason: ReasonSchemaNotCovered,
		},
		{
			name: "empty governed set denied fail-closed", grants: []ProducerGrant{baseGrant(now)},
			governed:   []GovernedKind{},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonSchemaNotCovered,
		},
		{
			name: "nil grants are unreadable", grants: nil,
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonGrantsUnreadable,
		},
		{
			name: "empty grants have no matching grant", grants: []ProducerGrant{},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantGoverned: true, wantReason: ReasonNoMatchingGrant,
		},
		{
			name:       "union across grants covers the section kind",
			grants:     []ProducerGrant{baseGrant(now), sectionGrant(now)},
			producerID: testProducerID, version: testVersion, kind: "documentation_section",
			schemaVersion: "1.1.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
		{
			name: "revoked grant does not shadow a live one",
			grants: []ProducerGrant{
				mutateGrant(now, func(g *ProducerGrant) { g.Revoked = true })[0],
				baseGrant(now),
			},
			producerID: testProducerID, version: testVersion, kind: "documentation_document",
			schemaVersion: "1.0.0", scopes: []string{testScope},
			wantAllowed: true, wantGoverned: true, wantReason: ReasonGranted,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			set := governed
			if tc.governed != nil {
				set = tc.governed
			}
			allowed, isGoverned, reason := EvaluateEmissionReason(
				tc.grants, set, tc.producerID, tc.version, tc.kind, tc.schemaVersion, tc.scopes, now,
			)
			if allowed != tc.wantAllowed || isGoverned != tc.wantGoverned || reason != tc.wantReason {
				t.Fatalf("EvaluateEmissionReason = (%v, %v, %q), want (%v, %v, %q)",
					allowed, isGoverned, reason, tc.wantAllowed, tc.wantGoverned, tc.wantReason)
			}
			boolAllowed, boolGoverned := EvaluateEmission(
				tc.grants, set, tc.producerID, tc.version, tc.kind, tc.schemaVersion, tc.scopes, now,
			)
			if boolAllowed != allowed || boolGoverned != isGoverned {
				t.Fatalf("EvaluateEmission = (%v, %v), want parity with (%v, %v)",
					boolAllowed, boolGoverned, allowed, isGoverned)
			}
		})
	}
}

func TestGovernedVersionDeniesNonGovernedSchemaEvenWhenGrantCoversIt(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	grants := mutateGrant(now, func(g *ProducerGrant) { g.SchemaVersions = []string{"9.9.9"} })
	allowed, isGoverned, reason := EvaluateEmissionReason(
		grants, DocumentationGovernedKinds(), testProducerID, testVersion,
		"documentation_document", "9.9.9", []string{testScope}, now,
	)
	if allowed || !isGoverned || reason != ReasonSchemaNotCovered {
		t.Fatalf("EvaluateEmissionReason(9.9.9 with covering grant) = (%v, %v, %q), want (false, true, schema_not_covered)",
			allowed, isGoverned, reason)
	}
	if a, g, r := EvaluateEmissionReason([]ProducerGrant{baseGrant(now)}, DocumentationGovernedKinds(), testProducerID, testVersion, "documentation_document", "1.0.0", []string{testScope}, time.Time{}); a || !g || r != ReasonExpired {
		t.Fatalf("EvaluateEmissionReason(zero now) = (%v, %v, %q), want (false, true, expired)", a, g, r)
	}
}

func TestEvaluateEmissionCallerSuppliedGovernedSet(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	custom := []GovernedKind{{Kind: "acme.widget", SchemaVersion: "3.2.1"}}
	grants := []ProducerGrant{{
		ProducerID: "dev.acme.widget", Version: "1.0.0", Kind: "acme.widget",
		SchemaVersions: []string{"3.2.1"}, Scope: "widgets", ExpiresAt: now.Add(time.Hour),
	}}
	allowed, isGoverned, reason := EvaluateEmissionReason(
		grants, custom, "dev.acme.widget", "1.0.0", "acme.widget", "3.2.1", []string{"widgets"}, now,
	)
	if !allowed || !isGoverned || reason != ReasonGranted {
		t.Fatalf("custom governed set = (%v, %v, %q), want (true, true, granted)", allowed, isGoverned, reason)
	}
	// The documentation kinds are not governed by the custom set.
	allowed, isGoverned, _ = EvaluateEmissionReason(
		grants, custom, "dev.acme.widget", "1.0.0", "documentation_document", "1.0.0", []string{"widgets"}, now,
	)
	if allowed || isGoverned {
		t.Fatalf("documentation kind under custom set = (%v, %v), want (false, false)", allowed, isGoverned)
	}
}
