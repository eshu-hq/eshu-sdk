// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"encoding/json"
	"fmt"
)

// Guard admits intents one at a time for a single claim. It enforces the
// intent-count quota, the per-intent byte quota, the declared graph surface,
// and idempotency-key uniqueness, and it runs each intent's own Validate. A
// Guard is the single shared admission rule for the plugin-side Emitter, the
// host-side stream reader, and the offline conformance harness, so all three
// reject the same intents. It is not safe for concurrent use.
type Guard struct {
	quotas   Quotas
	contract *Contract
	seen     map[string]struct{}
}

// NewGuard builds a Guard. A zero quota field is not enforced, and a nil
// contract skips the declared-surface check; hosts and plugins pass the
// request's Quotas and Contract so every limit applies.
func NewGuard(quotas Quotas, contract *Contract) *Guard {
	return &Guard{quotas: quotas, contract: contract, seen: make(map[string]struct{})}
}

// Count returns the number of intents admitted so far.
func (g *Guard) Count() int { return len(g.seen) }

// Admit validates one intent and records its idempotency key. A rejected
// intent is not recorded, so a caller may drop it and continue.
func (g *Guard) Admit(in Intent) error {
	if in == nil {
		return fmt.Errorf("%w: intent is nil", ErrInvalidIntent)
	}
	if g.quotas.MaxIntentsPerClaim > 0 && len(g.seen) >= g.quotas.MaxIntentsPerClaim {
		return fmt.Errorf("%w: claim already holds max_intents_per_claim %d",
			ErrQuotaExceeded, g.quotas.MaxIntentsPerClaim)
	}
	if err := in.Validate(); err != nil {
		return err
	}
	if g.quotas.MaxBytesPerIntent > 0 {
		size, err := WireBytes(in)
		if err != nil {
			return err
		}
		if size > g.quotas.MaxBytesPerIntent {
			return fmt.Errorf("%w: %s is %d bytes, above max_bytes_per_intent %d",
				ErrQuotaExceeded, in.IntentType(), size, g.quotas.MaxBytesPerIntent)
		}
	}
	if g.contract != nil {
		category, name := in.surface()
		if !g.contract.allows(in) {
			return fmt.Errorf("%w: %s %q is not declared", ErrUndeclaredSurface, category, name)
		}
		for _, ref := range endpointRefs(in) {
			if !g.contract.AllowsLabel(ref.Label) {
				return fmt.Errorf("%w: label %q is not declared", ErrUndeclaredSurface, ref.Label)
			}
		}
	}
	key := in.Meta().IdempotencyKey
	if _, dup := g.seen[key]; dup {
		return fmt.Errorf("%w: %q", ErrDuplicateIdempotencyKey, key)
	}
	g.seen[key] = struct{}{}
	return nil
}

func (c Contract) allows(in Intent) bool {
	switch typed := in.(type) {
	case NodeIntent:
		return c.AllowsLabel(typed.Label)
	case EdgeIntent:
		return c.AllowsEdgeType(typed.RelType)
	case FindingIntent:
		return c.AllowsFindingKind(typed.Kind)
	default:
		return false
	}
}

// endpointRefs returns the nodes an intent references besides its own target:
// an edge names two endpoints and a finding names its subject. Each endpoint
// label must also be declared, so an edge cannot reach a node the plugin may
// not name.
func endpointRefs(in Intent) []NodeRef {
	switch typed := in.(type) {
	case EdgeIntent:
		return []NodeRef{typed.From, typed.To}
	case FindingIntent:
		return []NodeRef{typed.Subject}
	default:
		return nil
	}
}

// WireBytes returns the encoded JSON size of one intent object, the figure
// max_bytes_per_intent bounds.
func WireBytes(in Intent) (int, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return 0, fmt.Errorf("%w: intent must be JSON serializable", ErrInvalidIntent)
	}
	return len(raw), nil
}
