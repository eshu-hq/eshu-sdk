// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package semantic

import (
	"strings"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/status/shared"
)

// Added for the SDK port (eshu-sdk#143): core covers this package through
// the status root render goldens; the SDK tests the normalization,
// profile-derivation, rendering, and JSON contract directly.

func richObservability() (ExtractionQueueSnapshot, ExtractionBudgetSnapshot, ExtractionAuditSnapshot) {
	queue := ExtractionQueueSnapshot{
		Total: -1, Pending: 2, Claimed: 1, Retrying: 3, Succeeded: 4,
		DeadLetter: 5, Skipped: 1, NoProvider: 1, PolicyDenied: 1,
		BudgetExhausted: 6, Unsafe: 1, ProviderUnavailable: 1,
		Unchanged: 1, Stale: 1,
		StatusCounts:       []shared.NamedCount{{Name: " pending ", Count: 2}, {Name: "", Count: 9}, {Name: "pending", Count: 1}, {Name: "zero", Count: 0}},
		SourceClassCounts:  []shared.NamedCount{{Name: "code", Count: 1}},
		FailureClassCounts: []shared.NamedCount{{Name: "boom", Count: 1}},
		ProviderProfileCounts: []ExtractionProviderProfileQueueCount{
			{ProviderKind: " openai ", ProviderProfileID: " p1 ", ProviderProfileClass: " c ", Count: 2},
			{ProviderKind: "openai", ProviderProfileID: "p1", ProviderProfileClass: "c", Count: 1},
			{Count: 5},
			{ProviderProfileID: "p0", Count: -1},
		},
		PolicyDecisionCounts: []ExtractionDecisionCount{
			{State: " allow ", Reason: " ok ", Count: 2},
			{State: "allow", Reason: "ok", Count: 1},
			{State: "", Count: 3},
		},
		GuardDecisionCounts: []ExtractionDecisionCount{{State: "deny", Reason: "policy", Count: 1}},
	}
	budget := ExtractionBudgetSnapshot{
		EstimatedInputTokens: -5, EstimatedOutputTokens: 10, EstimatedCostMicros: 100,
		ActualInputTokens: 8, ActualOutputTokens: 4, ActualCostMicros: 90,
		RemainingTokens: 100, RemainingCostMicros: 50, Exhausted: 1,
		DecisionCounts: []ExtractionBudgetDecisionCount{
			{State: " allow ", Reason: " ok ", BudgetUnit: " tokens ", Count: 2},
			{State: "allow", Reason: "ok", BudgetUnit: "tokens", Count: 1},
			{Count: 4},
		},
	}
	audit := ExtractionAuditSnapshot{
		ActorClassCounts: []shared.NamedCount{{Name: "operator", Count: 2}},
		ACLStateCounts:   []shared.NamedCount{{Name: "granted", Count: 1}},
		LastProcessedAt:  time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600)),
	}
	return queue, budget, audit
}

func TestExtractionSupportedStatesAreCloned(t *testing.T) {
	t.Parallel()

	states := ExtractionSupportedStates()
	states[0] = "mutated"
	if ExtractionSupportedStates()[0] == "mutated" || len(ExtractionSupportedStates()) != 5 {
		t.Fatal("ExtractionSupportedStates must return a fresh copy of the 5 states")
	}
	profiles := ProviderProfileSupportedStates()
	profiles[0] = "mutated"
	if ProviderProfileSupportedStates()[0] == "mutated" || len(profiles) != 4 {
		t.Fatal("ProviderProfileSupportedStates must return a fresh copy of the 4 states")
	}
}

func TestDefaultExtractionStatus(t *testing.T) {
	t.Parallel()

	got := DefaultExtractionStatus()
	if got.State != ExtractionUnavailable || got.Reason != ExtractionReasonProviderNotConfigured ||
		got.ProviderConfigured || got.DeterministicPathsAffected || got.Detail == "" {
		t.Fatalf("DefaultExtractionStatus = %+v", got)
	}
	// Empty state with no profiles normalizes to the default.
	norm := NormalizeExtractionStatus(ExtractionStatus{})
	if norm.State != ExtractionUnavailable || norm.Reason != ExtractionReasonProviderNotConfigured {
		t.Fatalf("Normalize(empty) = %+v", norm)
	}
}

func TestNormalizeExtractionStatusInvalidState(t *testing.T) {
	t.Parallel()

	got := NormalizeExtractionStatus(ExtractionStatus{State: "bogus", UpdatedAt: time.Unix(10, 0)})
	if got.State != ExtractionUnavailable || got.Reason != ExtractionReasonInvalidState ||
		!strings.Contains(got.Detail, `"bogus"`) || got.UpdatedAt.Unix() != 10 {
		t.Fatalf("Normalize(invalid) = %+v", got)
	}
}

func TestNormalizeExtractionStatusExplicitStates(t *testing.T) {
	t.Parallel()

	queue, budget, audit := richObservability()
	for _, state := range ExtractionSupportedStates() {
		got := NormalizeExtractionStatus(ExtractionStatus{
			State: " " + state + " ", Queue: queue, Budget: budget, Audit: audit,
			DocumentationObservationsEnabled: true, CodeHintsEnabled: true,
			Detail: "carries a secret token value",
		})
		if got.State != state || got.Reason == "" || got.Detail == "" {
			t.Errorf("state %s: got %+v", state, got)
		}
		if strings.Contains(got.Detail, "secret") {
			t.Errorf("state %s: unsafe detail survived: %q", state, got.Detail)
		}
		if got.DeterministicPathsAffected {
			t.Errorf("state %s: deterministic paths must never be affected", state)
		}
		if state != ExtractionAvailable && (got.CodeHintsEnabled || got.DocumentationObservationsEnabled) {
			t.Errorf("state %s: enablement must be forced off", state)
		}
		if state == ExtractionUnavailable && got.ProviderConfigured {
			t.Error("unavailable must report no configured provider")
		}
		if got.Queue.Total != 0 || got.Queue.Pending != 2 || len(got.Queue.StatusCounts) != 1 ||
			got.Queue.StatusCounts[0].Count != 3 {
			t.Errorf("state %s: queue not normalized: %+v", state, got.Queue)
		}
		if got.Budget.EstimatedInputTokens != 0 || len(got.Budget.DecisionCounts) != 1 ||
			got.Budget.DecisionCounts[0].Count != 3 {
			t.Errorf("state %s: budget not normalized: %+v", state, got.Budget)
		}
	}
	// Safe detail and explicit reason survive.
	got := NormalizeExtractionStatus(ExtractionStatus{
		State: ExtractionAvailable, Reason: " custom ", Detail: " all good ",
	})
	if got.Reason != "custom" || got.Detail != "all good" || !got.ProviderConfigured {
		t.Fatalf("Normalize(available) = %+v", got)
	}
	for _, unsafe := range []string{"the Prompt was", "a Response body", "Credential leak", "an api key here"} {
		got := NormalizeExtractionStatus(ExtractionStatus{State: ExtractionAvailable, Detail: unsafe})
		if got.Detail == unsafe || got.Detail == "" {
			t.Errorf("unsafe detail %q produced %q, want default detail", unsafe, got.Detail)
		}
	}
}

func TestNormalizeExtractionStatusFromProfiles(t *testing.T) {
	t.Parallel()

	unhealthy := NormalizeExtractionStatus(ExtractionStatus{ProviderProfiles: []ProviderProfileStatus{
		{ProfileID: "p", State: ProviderProfileUnhealthy, CredentialConfigured: true},
	}})
	if unhealthy.State != ExtractionProviderUnhealthy {
		t.Errorf("unhealthy profile -> %+v", unhealthy)
	}

	unconfigured := NormalizeExtractionStatus(ExtractionStatus{ProviderProfiles: []ProviderProfileStatus{
		{ProfileID: "p"},
	}})
	if unconfigured.State != ExtractionUnavailable {
		t.Errorf("unconfigured profile -> %+v", unconfigured)
	}

	noPolicy := NormalizeExtractionStatus(ExtractionStatus{ProviderProfiles: []ProviderProfileStatus{
		{ProfileID: "p", CredentialConfigured: true},
	}})
	if noPolicy.State != ExtractionDisabledByPolicy {
		t.Errorf("no source policy -> %+v", noPolicy)
	}

	available := NormalizeExtractionStatus(ExtractionStatus{ProviderProfiles: []ProviderProfileStatus{
		{
			ProfileID: "p", CredentialConfigured: true, SourcePolicyConfigured: true,
			SourceClasses: []string{"documentation", "code_hints"},
		},
	}})
	if available.State != ExtractionAvailable || !available.CodeHintsEnabled ||
		!available.DocumentationObservationsEnabled {
		t.Errorf("configured+policy+sources -> %+v", available)
	}

	scopeDisabled := NormalizeExtractionStatus(ExtractionStatus{ProviderProfiles: []ProviderProfileStatus{
		{
			ProfileID: "p", CredentialConfigured: true, SourcePolicyConfigured: true,
			SourceClasses: []string{"other"},
		},
	}})
	if scopeDisabled.State != ExtractionAvailableButDisabledForScope {
		t.Errorf("configured+policy, no matching source -> %+v", scopeDisabled)
	}

	// Explicit state still folds in profile-derived enablement.
	explicit := NormalizeExtractionStatus(ExtractionStatus{
		State: ExtractionAvailable,
		ProviderProfiles: []ProviderProfileStatus{
			{
				ProfileID: "p", CredentialConfigured: true, SourcePolicyConfigured: true,
				SourceClasses: []string{"documentation"},
			},
		},
	})
	if !explicit.DocumentationObservationsEnabled || explicit.CodeHintsEnabled {
		t.Errorf("explicit available with documentation profile -> %+v", explicit)
	}
}

func TestCloneProviderProfiles(t *testing.T) {
	t.Parallel()

	if CloneProviderProfiles(nil) != nil {
		t.Fatal("empty input must clone to nil")
	}
	got := CloneProviderProfiles([]ProviderProfileStatus{
		{ProfileID: " b ", SourceClasses: []string{" code_hints ", "documentation", "code_hints", ""}},
		{ProfileID: "  "},
		{ProfileID: "a", CredentialConfigured: true, State: "bogus"},
		{ProfileID: "c", State: ProviderProfileHealthy},
		{ProfileID: "d", State: ProviderProfileUnhealthy},
		{ProfileID: "e", State: ProviderProfileConfigured, SourcePolicyConfigured: true},
	})
	if len(got) != 5 || got[0].ProfileID != "a" || got[4].ProfileID != "e" {
		t.Fatalf("CloneProviderProfiles = %+v, want sorted a..e without blank ids", got)
	}
	if got[0].State != ProviderProfileConfigured || got[0].Reason != "source_policy_not_configured" {
		t.Errorf("credential profile with bogus state = %+v", got[0])
	}
	if got[1].State != ProviderProfileUnconfigured || got[1].Reason != "credential_not_configured" ||
		len(got[1].SourceClasses) != 2 || got[1].SourceClasses[0] != "code_hints" {
		t.Errorf("unconfigured profile = %+v", got[1])
	}
	if got[2].Reason != "provider_profile_healthy" || got[3].Reason != "provider_profile_unhealthy" ||
		got[4].Reason != "provider_profile_configured" {
		t.Errorf("default reasons = %+v", got[2:])
	}
}

func TestRenderExtractionLineAndJSON(t *testing.T) {
	t.Parallel()

	queue, budget, audit := richObservability()
	status := ExtractionStatus{
		State: ExtractionAvailable, Queue: queue, Budget: budget, Audit: audit,
		UpdatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ProviderProfiles: []ProviderProfileStatus{
			{
				ProfileID: "p1", ProviderKind: "openai", CredentialSourceKind: "env",
				CredentialConfigured: true, SourcePolicyConfigured: true,
				SourceClasses: []string{"documentation", "code_hints"},
			},
		},
	}
	line := RenderExtractionLine(status)
	for _, want := range []string{
		"Semantic extraction: state=available", "code_hints=enabled",
		"deterministic_paths=unaffected", "provider_profiles=1",
		"profile=p1 provider=openai", "semantic_queue_pending=2",
		"semantic_actual_cost_micros=90", "semantic_audit_actor_classes=",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q missing %q", line, want)
		}
	}
	bare := RenderExtractionLine(ExtractionStatus{})
	if !strings.Contains(bare, "state=unavailable") || strings.Contains(bare, "semantic_queue") {
		t.Errorf("bare line = %q", bare)
	}

	out := ExtractionStatusJSON(status)
	if out.State != ExtractionAvailable || out.UpdatedAt != "2026-01-02T03:04:05Z" ||
		out.Queue == nil || out.Budget == nil || out.Audit == nil ||
		len(out.ProviderProfiles) != 1 || len(out.SupportedStates) != 5 ||
		len(out.SupportedProviderProfileStates) != 4 {
		t.Fatalf("ExtractionStatusJSON = %+v", out)
	}
	empty := ExtractionStatusJSON(ExtractionStatus{})
	if empty.Queue != nil || empty.Budget != nil || empty.Audit != nil || empty.UpdatedAt != "" {
		t.Fatalf("empty JSON must omit observability sections: %+v", empty)
	}
	if got := ProviderProfilesJSON(nil); len(got) != 0 {
		t.Fatalf("ProviderProfilesJSON(nil) = %v", got)
	}
}
