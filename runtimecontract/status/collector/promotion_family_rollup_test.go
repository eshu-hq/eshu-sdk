// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector_test

import (
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/status/collector"
)

func TestRollupFamilyProofsIgnoresDisabledSiblingsRegardlessOfOrder(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	older := now.Add(-24 * time.Hour)
	healthy := collector.PromotionProof{
		CollectorKind:   "aws",
		InstanceID:      "ext-aws",
		DisplayName:     "AWS Cloud",
		PromotionState:  collector.PromotionImplemented,
		Health:          "observed",
		ClaimState:      collector.CollectorClaimDriven,
		ReducerReadback: collector.ReadbackAvailable,
		LastObservedAt:  now,
	}
	disabled := collector.PromotionProof{
		CollectorKind:   "aws",
		InstanceID:      "collector-aws",
		DisplayName:     "AWS Cloud",
		PromotionState:  collector.PromotionDisabled,
		Health:          "disabled",
		ClaimState:      collector.CollectorClaimRegistration,
		ReducerReadback: collector.ReadbackUnavailable,
		Blockers:        []string{"collector disabled or deactivated"},
		LastObservedAt:  older,
		UpdatedAt:       older,
	}

	for _, order := range [][]collector.PromotionProof{
		{healthy, disabled},
		{disabled, healthy},
	} {
		families := collector.RollupFamilyProofs(order)
		if len(families) != 1 {
			t.Fatalf("len(families) = %d, want 1", len(families))
		}
		fam := families[0]
		if fam.PromotionState != collector.PromotionImplemented {
			t.Fatalf("PromotionState = %q, want implemented (blockers=%v)", fam.PromotionState, fam.Blockers)
		}
		if fam.Health != "observed" || fam.ClaimState != collector.CollectorClaimDriven || fam.ReducerReadback != collector.ReadbackAvailable {
			t.Fatalf("family runtime fields = %+v, want active fields", fam)
		}
		if len(fam.Blockers) != 0 {
			t.Fatalf("Blockers = %v, want empty", fam.Blockers)
		}
		if !fam.LastObservedAt.Equal(now) {
			t.Fatalf("LastObservedAt = %v, want %v", fam.LastObservedAt, now)
		}
		if len(fam.RetiredDisabledInstances) != 1 || fam.RetiredDisabledInstances[0].InstanceID != "collector-aws" {
			t.Fatalf("RetiredDisabledInstances = %#v, want [collector-aws]", fam.RetiredDisabledInstances)
		}
	}
}

func TestPromotionProofsAllDisabledWithHistoricalFactsPreservesDisabled(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	retiredA := now.Add(-48 * time.Hour)
	retiredB := now.Add(-24 * time.Hour)

	cases := []struct {
		name      string
		catalog   []collector.CatalogEntry
		evidence  collector.Evidence
		wantCount int
	}{
		{
			name:    "two disabled aws instances with unattributed reducer_facts",
			catalog: awsCatalog(),
			evidence: collector.Evidence{
				AsOf: now,
				Instances: []collector.InstanceSummary{
					{
						InstanceID:     "collector-aws-a",
						CollectorKind:  "aws",
						Mode:           "claim",
						Enabled:        false,
						ClaimsEnabled:  false,
						DeactivatedAt:  retiredA,
						LastObservedAt: retiredA,
						UpdatedAt:      retiredA,
					},
					{
						InstanceID:     "collector-aws-b",
						CollectorKind:  "aws",
						Mode:           "claim",
						Enabled:        false,
						ClaimsEnabled:  false,
						DeactivatedAt:  retiredB,
						LastObservedAt: retiredB,
						UpdatedAt:      retiredB,
					},
				},
				FactEvidence: []collector.FactEvidence{{
					CollectorKind:    "aws",
					EvidenceSource:   "reducer_facts",
					SourceSystems:    []string{"aws"},
					ObservationCount: 42,
					LastObservedAt:   now.Add(-5 * time.Minute),
					UpdatedAt:        now.Add(-5 * time.Minute),
				}},
			},
			wantCount: 2,
		},
		{
			name: "two disabled git instances with unattributed reducer_facts",
			catalog: []collector.CatalogEntry{{
				CollectorKind: "git",
				DisplayName:   "Git",
				ClaimDriven:   false,
				SourceScope:   "repository",
			}},
			evidence: collector.Evidence{
				AsOf: now,
				Instances: []collector.InstanceSummary{
					{
						InstanceID:     "collector-git-a",
						CollectorKind:  "git",
						Mode:           "snapshot",
						Enabled:        false,
						ClaimsEnabled:  false,
						DeactivatedAt:  retiredA,
						LastObservedAt: retiredA,
						UpdatedAt:      retiredA,
					},
					{
						InstanceID:     "collector-git-b",
						CollectorKind:  "git",
						Mode:           "snapshot",
						Enabled:        false,
						ClaimsEnabled:  false,
						DeactivatedAt:  retiredB,
						LastObservedAt: retiredB,
						UpdatedAt:      retiredB,
					},
				},
				FactEvidence: []collector.FactEvidence{{
					CollectorKind:    "git",
					EvidenceSource:   "reducer_facts",
					SourceSystems:    []string{"git"},
					ObservationCount: 19,
					LastObservedAt:   now.Add(-5 * time.Minute),
					UpdatedAt:        now.Add(-5 * time.Minute),
				}},
			},
			wantCount: 2,
		},
		{
			name:    "single disabled aws instance with facts from deleted unregistered instance",
			catalog: awsCatalog(),
			evidence: collector.Evidence{
				AsOf: now,
				Instances: []collector.InstanceSummary{{
					InstanceID:     "collector-aws-legacy",
					CollectorKind:  "aws",
					Mode:           "claim",
					Enabled:        false,
					ClaimsEnabled:  false,
					DeactivatedAt:  retiredA,
					LastObservedAt: retiredA,
					UpdatedAt:      retiredA,
				}},
				FactEvidence: []collector.FactEvidence{{
					InstanceID:       "collector-aws-deleted",
					CollectorKind:    "aws",
					EvidenceSource:   "reducer_facts",
					SourceSystems:    []string{"aws"},
					ObservationCount: 11,
					LastObservedAt:   now.Add(-5 * time.Minute),
					UpdatedAt:        now.Add(-5 * time.Minute),
				}},
			},
			wantCount: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			proofs := collector.PromotionProofs(tc.evidence, collector.PromotionOptions{
				Catalog:    tc.catalog,
				AsOf:       now,
				StaleAfter: 24 * time.Hour,
			})
			if len(proofs) != tc.wantCount {
				t.Fatalf("len(proofs) = %d, want %d: %#v", len(proofs), tc.wantCount, proofs)
			}
			for _, proof := range proofs {
				if proof.PromotionState != collector.PromotionDisabled {
					t.Errorf("%s PromotionState = %q, want disabled (blockers=%v)", proof.InstanceID, proof.PromotionState, proof.Blockers)
				}
				if len(proof.RetiredDisabledInstances) != 0 {
					t.Errorf("%s RetiredDisabledInstances = %#v, want empty", proof.InstanceID, proof.RetiredDisabledInstances)
				}
			}

			families := collector.RollupFamilyProofs(proofs)
			if len(families) != 1 {
				t.Fatalf("len(families) = %d, want 1: %#v", len(families), families)
			}
			if families[0].PromotionState != collector.PromotionDisabled {
				t.Fatalf("family PromotionState = %q, want disabled (blockers=%v)", families[0].PromotionState, families[0].Blockers)
			}
			if len(families[0].RetiredDisabledInstances) != 0 {
				t.Fatalf("family RetiredDisabledInstances = %#v, want empty", families[0].RetiredDisabledInstances)
			}
		})
	}
}

func TestPromotionProofsPureUnregisteredPreservedWhenNoDisabledInstances(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	evidence := collector.Evidence{
		AsOf: now,
		FactEvidence: []collector.FactEvidence{{
			InstanceID:       "collector-aws-orphaned",
			CollectorKind:    "aws",
			EvidenceSource:   "reducer_facts",
			SourceSystems:    []string{"aws"},
			ObservationCount: 7,
			LastObservedAt:   now.Add(-2 * time.Minute),
			UpdatedAt:        now.Add(-2 * time.Minute),
		}},
	}

	proofs := collector.PromotionProofs(evidence, collector.PromotionOptions{
		Catalog:    awsCatalog(),
		AsOf:       now,
		StaleAfter: 24 * time.Hour,
	})
	if len(proofs) != 1 {
		t.Fatalf("len(proofs) = %d, want 1: %#v", len(proofs), proofs)
	}
	if proofs[0].RuntimeCategory != collector.RuntimeUnregistered {
		t.Fatalf("RuntimeCategory = %q, want %q", proofs[0].RuntimeCategory, collector.RuntimeUnregistered)
	}
	if proofs[0].PromotionState != collector.PromotionPartial {
		t.Fatalf("PromotionState = %q, want partial", proofs[0].PromotionState)
	}
	if len(proofs[0].RetiredDisabledInstances) != 0 {
		t.Fatalf("RetiredDisabledInstances = %#v, want empty", proofs[0].RetiredDisabledInstances)
	}

	families := collector.RollupFamilyProofs(proofs)
	if len(families) != 1 || families[0].PromotionState != collector.PromotionPartial {
		t.Fatalf("families = %#v, want single partial unregistered family", families)
	}
	if len(families[0].RetiredDisabledInstances) != 0 {
		t.Fatalf("family RetiredDisabledInstances = %#v, want empty", families[0].RetiredDisabledInstances)
	}
}

func TestRollupFamilyProofsUnregisteredDoesNotOverrideDisabled(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	older := now.Add(-24 * time.Hour)
	unregistered := collector.PromotionProof{
		CollectorKind:   "git",
		InstanceID:      "git-persisted-facts",
		DisplayName:     "Git",
		PromotionState:  collector.PromotionImplemented,
		RuntimeCategory: collector.RuntimeUnregistered,
		Health:          "observed",
		ClaimState:      collector.CollectorClaimDirect,
		ReducerReadback: collector.ReadbackAvailable,
		LastObservedAt:  now,
	}
	disabled := collector.PromotionProof{
		CollectorKind:   "git",
		InstanceID:      "collector-git-legacy",
		DisplayName:     "Git",
		PromotionState:  collector.PromotionDisabled,
		RuntimeCategory: collector.RuntimeDisabled,
		Health:          "disabled",
		ClaimState:      collector.CollectorClaimRegistration,
		ReducerReadback: collector.ReadbackUnavailable,
		Blockers:        []string{"collector disabled or deactivated"},
		LastObservedAt:  older,
		UpdatedAt:       older,
	}

	for _, order := range [][]collector.PromotionProof{
		{unregistered, disabled},
		{disabled, unregistered},
	} {
		families := collector.RollupFamilyProofs(order)
		if len(families) != 1 {
			t.Fatalf("len(families) = %d, want 1", len(families))
		}
		if families[0].PromotionState != collector.PromotionDisabled {
			t.Fatalf("PromotionState = %q, want disabled (blockers=%v)", families[0].PromotionState, families[0].Blockers)
		}
		if len(families[0].RetiredDisabledInstances) != 0 {
			t.Fatalf("RetiredDisabledInstances = %#v, want empty", families[0].RetiredDisabledInstances)
		}
	}
}
