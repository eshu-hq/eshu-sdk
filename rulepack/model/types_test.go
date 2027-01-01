// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package model

import (
	"math"
	"testing"
)

func TestCandidateStateValidate(t *testing.T) {
	t.Parallel()

	for _, state := range []CandidateState{
		CandidateStateRejected,
		CandidateStateProvisional,
		CandidateStateAdmitted,
		CandidateStateAmbiguous,
		CandidateStateMissingEvidence,
		CandidateStateConflict,
		CandidateStateStale,
		CandidateStateSuperseded,
	} {
		if err := state.Validate(); err != nil {
			t.Fatalf("Validate(%q) error = %v, want nil", state, err)
		}
	}
}

func TestCandidateStateValidateRejectsUnknownValue(t *testing.T) {
	t.Parallel()

	if err := CandidateState("mystery").Validate(); err == nil {
		t.Fatal("Validate(mystery) error = nil, want non-nil")
	}
}

func TestCandidateValidateRequiredFields(t *testing.T) {
	t.Parallel()

	valid := func() Candidate {
		return Candidate{
			ID:             "candidate-1",
			Kind:           "deployable_unit",
			CorrelationKey: "sample-service",
			State:          CandidateStateProvisional,
			Confidence:     0.8,
			Evidence: []EvidenceAtom{{
				ID:           "ev-1",
				SourceSystem: "aws",
				EvidenceType: "resource",
				ScopeID:      "acct-1",
				Key:          "arn",
				Confidence:   0.9,
			}},
		}
	}
	if err := valid().Validate(); err != nil {
		t.Fatalf("valid candidate error = %v, want nil", err)
	}

	cases := map[string]func(*Candidate){
		"blank id":              func(c *Candidate) { c.ID = "  " },
		"blank kind":            func(c *Candidate) { c.Kind = "" },
		"blank correlation key": func(c *Candidate) { c.CorrelationKey = "\t" },
		"invalid state":         func(c *Candidate) { c.State = "unknown" },
		"confidence above 1":    func(c *Candidate) { c.Confidence = 1.2 },
		"evidence blank id":     func(c *Candidate) { c.Evidence[0].ID = "" },
		"evidence blank source": func(c *Candidate) { c.Evidence[0].SourceSystem = "" },
		"evidence blank type":   func(c *Candidate) { c.Evidence[0].EvidenceType = "" },
		"evidence blank scope":  func(c *Candidate) { c.Evidence[0].ScopeID = "" },
		"evidence blank key":    func(c *Candidate) { c.Evidence[0].Key = "" },
		"evidence bad conf":     func(c *Candidate) { c.Evidence[0].Confidence = -0.1 },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := valid()
			mut(&c)
			if err := c.Validate(); err == nil {
				t.Fatalf("Validate() = nil for %s, want non-nil", name)
			}
		})
	}
}

func TestCandidateAndEvidenceValidateRejectNonFiniteConfidence(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		value   float64
		wantErr bool
	}{
		"nan":      {math.NaN(), true},
		"pos-inf":  {math.Inf(1), true},
		"neg-inf":  {math.Inf(-1), true},
		"above-1":  {1.0000001, true},
		"below-0":  {-0.0000001, true},
		"in-range": {0.5, false},
	} {
		candidate := Candidate{ID: "c", Kind: "k", CorrelationKey: "key", State: CandidateStateAdmitted, Confidence: tc.value}
		atom := EvidenceAtom{ID: "e", SourceSystem: "s", EvidenceType: "t", ScopeID: "scope", Key: "k", Confidence: tc.value}
		if got := candidate.Validate() != nil; got != tc.wantErr {
			t.Errorf("%s: Candidate.Validate error present = %v, want %v", name, got, tc.wantErr)
		}
		if got := atom.Validate() != nil; got != tc.wantErr {
			t.Errorf("%s: EvidenceAtom.Validate error present = %v, want %v", name, got, tc.wantErr)
		}
	}
}
