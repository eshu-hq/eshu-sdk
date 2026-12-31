// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"testing"
	"time"
)

func TestPinnedBoundaryConstants(t *testing.T) {
	if CoreReadContractsVersion != "v0" {
		t.Fatalf("CoreReadContractsVersion = %q, want v0", CoreReadContractsVersion)
	}
	// Byte-for-byte pin: this duplicates apicontract.EnvelopeMIMEType on purpose.
	if EnvelopeMIMEType != "application/eshu.envelope+json" {
		t.Fatalf("EnvelopeMIMEType = %q, want application/eshu.envelope+json", EnvelopeMIMEType)
	}
	if GitRepositoryScopePrefix != "git-repository-scope:" {
		t.Fatalf("GitRepositoryScopePrefix = %q", GitRepositoryScopePrefix)
	}
	if ReaderRetryAfterSeconds != 2 || BackendUnavailableRetryAfterSeconds != 2 {
		t.Fatalf("retry seconds = %d/%d, want 2/2", ReaderRetryAfterSeconds, BackendUnavailableRetryAfterSeconds)
	}
	if DefaultGraphReadTimeout != 10*time.Second || MaxEntityContentKeys != 101 || MaxScopeGrantInlineTerms != 128 {
		t.Fatal("bounded constants drifted")
	}
	if StatusClientClosedRequest != 499 || SnapshotExportUnqualifiedReason != "snapshot_export_unqualified" {
		t.Fatal("status/reason constants drifted")
	}
	if NoBackendReadSourceBackend != string(TruthBasisNoBackendRead) {
		t.Fatal("NoBackendReadSourceBackend must match TruthBasisNoBackendRead")
	}
	if HardcodedSecretCapability != "security.hardcoded_secrets" {
		t.Fatal("HardcodedSecretCapability drifted")
	}
}

func TestReaderSentinelMessages(t *testing.T) {
	want := map[error]string{
		ErrReaderStale:               "PostgreSQL reader has not reached writer checkpoint",
		ErrReaderUnavailable:         "PostgreSQL reader unavailable",
		ErrSnapshotExportUnqualified: "shared snapshot export refused: PostgreSQL reader build is not qualified",
		ErrGraphReadDeadline:         "graph query exceeded its deadline",
		ErrGraphUnavailable:          "graph temporarily unavailable; retry after graph health is restored",
		ErrGraphQueryFailed:          "graph query failed",
		ErrReaderRetryable:           "database read temporarily unavailable; retry shortly",
		ErrSnapshotExportRefused:     "shared-snapshot read refused: the PostgreSQL reader build is not qualified for snapshot export",
		ErrIdentityStoreUnavailable:  "identity store temporarily unavailable; retry shortly",
		ErrLimitBelowMinimum:         "limit must be >= 1",
	}
	for err, msg := range want {
		if err.Error() != msg {
			t.Errorf("sentinel = %q, want %q", err.Error(), msg)
		}
	}
	if ErrReaderStale == ErrReaderUnavailable || ErrSnapshotExportUnqualified == ErrSnapshotExportRefused {
		t.Error("reader sentinels must be distinct values")
	}
}

func TestBuildTruthEnvelope(t *testing.T) {
	RegisterCapabilities(CapabilityRegistration{Capability: "test.truth", Support: CapabilitySupport{
		LocalLightweightMax: levelPtr(TruthLevelDerived), RequiredProfile: ProfileLocalFullStack,
	}})
	got := BuildTruthEnvelope(ProfileLocalLightweight, "test.truth", TruthBasisAuthoritativeGraph, "why")
	if got.Level != TruthLevelDerived || got.Basis != TruthBasisHybrid || got.Freshness.State != FreshnessFresh {
		t.Fatalf("BuildTruthEnvelope = %+v", got)
	}
	got = BuildTruthEnvelope(ProfileProduction, "test.truth", TruthBasisContentIndex, "")
	if got.Level != TruthLevelDerived {
		t.Fatalf("production content_index level = %q", got.Level)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("BuildTruthEnvelope(unknown) did not panic")
			}
		}()
		BuildTruthEnvelope(ProfileProduction, "test.missing", TruthBasisHybrid, "")
	}()
}

func levelPtr(l TruthLevel) *TruthLevel { return &l }

func TestMinTruthLevelAndBasisLevel(t *testing.T) {
	if MinTruthLevel(TruthLevelExact, TruthLevelPartial) != TruthLevelPartial {
		t.Error("MinTruthLevel exact/partial")
	}
	if MinTruthLevel(TruthLevelFallback, TruthLevelExact) != TruthLevelFallback {
		t.Error("MinTruthLevel fallback/exact")
	}
	if MinTruthLevel("bogus", TruthLevelExact) != "bogus" {
		t.Error("unrecognized value must rank lowest")
	}
	for basis, want := range map[TruthBasis]TruthLevel{
		TruthBasisAuthoritativeGraph: TruthLevelExact,
		TruthBasisSemanticFacts:      TruthLevelExact,
		TruthBasisRuntimeState:       TruthLevelExact,
		TruthBasisContentIndex:       TruthLevelDerived,
		TruthBasisHybrid:             TruthLevelDerived,
		TruthBasisNoBackendRead:      TruthLevelFallback,
		TruthBasis("other"):          TruthLevelFallback,
	} {
		if got := basisLevel(basis); got != want {
			t.Errorf("basisLevel(%q) = %q, want %q", basis, got, want)
		}
	}
}

func TestFreshnessCause(t *testing.T) {
	for _, c := range []FreshnessCause{
		FreshnessCausePendingRepoGeneration, FreshnessCauseReducerBacklog,
		FreshnessCauseDeadLetteredDomain, FreshnessCauseMissingCollectorCompletion,
		FreshnessCauseContentCoverageUnavailable, FreshnessCauseUnsupportedProfile,
		FreshnessCauseRetentionExpired, FreshnessCausePendingSearchVector,
	} {
		if !ValidFreshnessCause(c) {
			t.Errorf("ValidFreshnessCause(%q) = false", c)
		}
		if _, ok := FreshnessCauseNextCheck(c); !ok {
			t.Errorf("FreshnessCauseNextCheck(%q) missing", c)
		}
	}
	if ValidFreshnessCause("nope") {
		t.Error("unknown cause must be invalid")
	}
	if _, ok := FreshnessCauseNextCheck("nope"); ok {
		t.Error("unknown cause must have no next check")
	}
	truth := &TruthEnvelope{Freshness: TruthFreshness{State: FreshnessStale}}
	WithFreshnessCause(truth, FreshnessCauseReducerBacklog)
	if truth.Freshness.Cause != FreshnessCauseReducerBacklog || truth.Freshness.NextCheck == nil {
		t.Fatalf("WithFreshnessCause = %+v", truth.Freshness)
	}
	fresh := &TruthEnvelope{Freshness: TruthFreshness{State: FreshnessFresh}}
	WithFreshnessCause(fresh, FreshnessCauseReducerBacklog)
	if fresh.Freshness.Cause != "" {
		t.Error("fresh envelope must not gain a cause")
	}
	WithFreshnessCause(nil, FreshnessCauseReducerBacklog)
	WithFreshnessCause(truth, "bogus")
	if truth.Freshness.Cause != FreshnessCauseReducerBacklog {
		t.Error("invalid cause must not overwrite")
	}
	if NullableRFC3339(time.Time{}) != nil {
		t.Error("zero time must be nil")
	}
	if got := NullableRFC3339(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)); got != "2026-01-02T03:04:05Z" {
		t.Errorf("NullableRFC3339 = %v", got)
	}
	if FormatCoverageTimestamp(time.Time{}) != "" {
		t.Error("zero coverage timestamp must be empty")
	}
	if FormatCoverageTimestamp(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) == "" {
		t.Error("coverage timestamp must render")
	}
}

func TestParseProfilesAndBackends(t *testing.T) {
	for raw, want := range map[string]QueryProfile{
		"": "", " local_lightweight ": ProfileLocalLightweight,
		"local_authoritative": ProfileLocalAuthoritative,
		"local_full_stack":    ProfileLocalFullStack, "production": ProfileProduction,
	} {
		got, err := ParseQueryProfile(raw)
		if err != nil || got != want {
			t.Errorf("ParseQueryProfile(%q) = %q, %v", raw, got, err)
		}
	}
	if _, err := ParseQueryProfile("bogus"); err == nil {
		t.Error("bogus profile must error")
	}
	if NormalizeQueryProfile("bogus") != "" || NormalizeQueryProfile("production") != ProfileProduction {
		t.Error("NormalizeQueryProfile mismatch")
	}
	for raw, want := range map[string]GraphBackend{
		"":         GraphBackendNeo4j,
		"   ":      GraphBackendNeo4j,
		"neo4j":    GraphBackendNeo4j,
		"nornicdb": GraphBackendNornicDB,
	} {
		got, err := ParseGraphBackend(raw)
		if err != nil || got != want {
			t.Errorf("ParseGraphBackend(%q) = %q, %v; want %q, nil", raw, got, err, want)
		}
	}
	if _, err := ParseGraphBackend("bogus"); err == nil {
		t.Error("bogus backend must error")
	}
}

func TestCapabilityRegistry(t *testing.T) {
	support := HardcodedSecretSupport()
	if *support.LocalLightweightMax != TruthLevelDerived || support.LocalLightweightMax == support.ProductionMax {
		t.Error("HardcodedSecretSupport ceilings must be distinct derived pointers")
	}
	*support.LocalLightweightMax = TruthLevelExact
	if *HardcodedSecretSupport().LocalLightweightMax != TruthLevelDerived {
		t.Error("HardcodedSecretSupport must allocate fresh ceilings per call")
	}
	RegisterCapabilities(CapabilityRegistration{Capability: "test.cap.a", Support: CapabilitySupport{RequiredProfile: ProfileProduction}})
	RegisterCapabilities(CapabilityRegistration{Capability: "test.cap.a", Support: CapabilitySupport{}})
	if got := DuplicateCapabilityRegistrations(); len(got) == 0 || got[len(got)-1] != "test.cap.a" {
		t.Fatalf("DuplicateCapabilityRegistrations = %v", got)
	}
	if _, ok := CapabilitySupportFor("test.cap.a"); !ok {
		t.Error("registered capability not found")
	}
	if _, ok := CapabilitySupportFor("test.cap.missing"); ok {
		t.Error("missing capability found")
	}
	SetCapabilitySupport("test.cap.b", CapabilitySupport{})
	found := false
	for _, reg := range CapabilityRegistrations() {
		if reg.Capability == "test.cap.b" {
			found = true
		}
	}
	if !found || len(CompatibilityCapabilityMatrix()) == 0 {
		t.Error("CapabilityRegistrations must include SetCapabilitySupport rows")
	}
	if RequiredProfile("test.cap.missing") != ProfileLocalFullStack {
		t.Error("RequiredProfile fallback must be local_full_stack")
	}
	all := CapabilityRegistrations()
	reversed := make([]string, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		reversed = append(reversed, all[i].Capability)
	}
	SetCapabilityOrder(reversed)
	regs := CapabilityRegistrations()
	if len(regs) != len(capabilityRegistry) || regs[0].Capability != reversed[0] {
		t.Fatalf("ordered registrations = %d, registry = %d", len(regs), len(capabilityRegistry))
	}
	SetCapabilityOrder(nil)
	SetCapabilityOrder([]string{"only-one"})
	func() {
		defer func() {
			if recover() == nil {
				t.Error("invalid capability order did not panic")
			}
		}()
		CapabilityRegistrations()
	}()
	SetCapabilityOrder(nil)
}

func TestMaxTruthLevelProfiles(t *testing.T) {
	exact, derived := TruthLevelExact, TruthLevelDerived
	SetCapabilitySupport("test.ceil", CapabilitySupport{
		LocalLightweightMax: &derived, LocalFullStackMax: &exact, ProductionMax: &exact,
	})
	if got := maxTruthLevel("test.ceil", ProfileLocalLightweight); got == nil || *got != derived {
		t.Error("lightweight ceiling")
	}
	if got := maxTruthLevel("test.ceil", ProfileLocalAuthoritative); got == nil || *got != derived {
		t.Error("authoritative must fall back to lightweight ceiling")
	}
	if got := maxTruthLevel("test.ceil", ProfileLocalFullStack); got == nil || *got != exact {
		t.Error("full-stack ceiling")
	}
	if got := maxTruthLevel("test.ceil", ProfileProduction); got == nil || *got != exact {
		t.Error("production ceiling")
	}
	if got := maxTruthLevel("test.ceil", ""); got == nil || *got != exact {
		t.Error("default profile must use production ceiling")
	}
	if maxTruthLevel("test.absent", ProfileProduction) != nil {
		t.Error("absent capability must have no ceiling")
	}
	if !CapabilityUnsupported(ProfileProduction, "test.absent") {
		t.Error("absent capability must be unsupported")
	}
	SetCapabilitySupport("test.ceil2", CapabilitySupport{LocalAuthoritativeMax: &exact, LocalLightweightMax: &derived})
	if got := maxTruthLevel("test.ceil2", ProfileLocalAuthoritative); got == nil || *got != exact {
		t.Error("authoritative ceiling must win when set")
	}
	if (&ErrorEnvelope{}).Retryable() {
		t.Error("hand-built envelope must not be retryable")
	}
	var nilEnv *ErrorEnvelope
	if nilEnv.Retryable() {
		t.Error("nil envelope must not be retryable")
	}
}
