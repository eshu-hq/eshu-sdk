// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"errors"
	"math"
	"testing"
)

func newTestGuard() *Guard {
	contract := validContract()
	return NewGuard(Quotas{MaxFactsPerGeneration: 10, MaxIntentsPerClaim: 3, MaxBytesPerIntent: 4096}, &contract)
}

func TestGuardAdmitsAndCounts(t *testing.T) {
	t.Parallel()
	g := newTestGuard()
	for _, in := range []Intent{validNode("n1"), validEdge("e1"), validFinding("f1")} {
		if err := g.Admit(in); err != nil {
			t.Fatalf("admit %s: %v", in.IntentType(), err)
		}
	}
	if g.Count() != 3 {
		t.Fatalf("count = %d, want 3", g.Count())
	}
}

func TestGuardRejections(t *testing.T) {
	t.Parallel()
	undeclaredLabel := validNode("n9")
	undeclaredLabel.Label = "Database"
	undeclaredEdge := validEdge("e9")
	undeclaredEdge.RelType = "OWNS"
	undeclaredKind := validFinding("f9")
	undeclaredKind.Kind = "other_kind"
	undeclaredEndpoint := validEdge("e8")
	undeclaredEndpoint.To.Label = "Database"
	undeclaredSubject := validFinding("f8")
	undeclaredSubject.Subject.Label = "Database"
	big := validNode("n7")
	big.Properties = map[string]any{"blob": string(make([]byte, 5000))}
	tests := []struct {
		name string
		in   Intent
		want error
	}{
		{"nil", nil, ErrInvalidIntent},
		{"invalid", NodeIntent{}, ErrInvalidIntent},
		{"undeclared label", undeclaredLabel, ErrUndeclaredSurface},
		{"undeclared edge", undeclaredEdge, ErrUndeclaredSurface},
		{"undeclared finding", undeclaredKind, ErrUndeclaredSurface},
		{"undeclared endpoint", undeclaredEndpoint, ErrUndeclaredSurface},
		{"undeclared subject", undeclaredSubject, ErrUndeclaredSurface},
		{"oversize", big, ErrQuotaExceeded},
	}
	for _, tt := range tests {
		if err := newTestGuard().Admit(tt.in); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}

func TestGuardDuplicateKeyAndCountQuota(t *testing.T) {
	t.Parallel()
	g := newTestGuard()
	if err := g.Admit(validNode("same")); err != nil {
		t.Fatal(err)
	}
	dup := validFinding("same")
	if err := g.Admit(dup); !errors.Is(err, ErrDuplicateIdempotencyKey) {
		t.Fatalf("duplicate key across types: err = %v", err)
	}
	if g.Count() != 1 {
		t.Fatalf("rejected intent must not be recorded, count = %d", g.Count())
	}
	for _, key := range []string{"a", "b"} {
		if err := g.Admit(validNode(key)); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Admit(validNode("overflow")); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("over max_intents_per_claim: err = %v", err)
	}
}

func TestGuardZeroQuotasAndNilContractAreUnenforced(t *testing.T) {
	t.Parallel()
	g := NewGuard(Quotas{}, nil)
	undeclared := validNode("n1")
	undeclared.Label = "Anything"
	if err := g.Admit(undeclared); err != nil {
		t.Fatalf("unenforced guard rejected a valid intent: %v", err)
	}
}

func TestWireBytes(t *testing.T) {
	t.Parallel()
	size, err := WireBytes(validNode("n1"))
	if err != nil || size < 50 {
		t.Fatalf("WireBytes = %d, %v", size, err)
	}
	bad := validNode("n2")
	bad.Properties = map[string]any{"f": math.NaN()}
	if _, err := WireBytes(bad); !errors.Is(err, ErrInvalidIntent) {
		t.Fatalf("unserializable: %v", err)
	}
}
