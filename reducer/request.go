// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	maxTextBytes    = 256
	maxStableKeyLen = 1024
)

var (
	domainPattern  = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	kindPattern    = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,127}$`)
	labelPattern   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	semverPattern  = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
	intentKeyShape = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@=+-]{0,255}$`)
)

// Request is one core-owned claim, its bounded fact batch, and the quotas and
// contract that govern the plugin. It carries no datastore cursor, connection
// string, SQL, Cypher, or credential: the plugin sees facts, never a store.
type Request struct {
	ProtocolVersion string   `json:"protocol_version"`
	GrantID         string   `json:"grant_id"`
	Claim           Claim    `json:"claim"`
	Facts           []Fact   `json:"facts"`
	Quotas          Quotas   `json:"quotas"`
	Contract        Contract `json:"contract"`
}

// Validate checks request structure, protocol agreement, quotas, the declared
// contract, and every input fact. It does not check the clock, the host grant,
// or whether the grant is live; the host owns those decisions.
func (r Request) Validate() error {
	if r.ProtocolVersion != ProtocolVersionV1Alpha1 {
		return fmt.Errorf("%w: protocol_version must be %q", ErrUnsupportedProtocol, ProtocolVersionV1Alpha1)
	}
	if r.Contract.ProtocolVersion != r.ProtocolVersion {
		return fmt.Errorf("%w: request and contract protocols differ", ErrInvalidRequest)
	}
	if err := validateText("grant_id", r.GrantID); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRequest, err)
	}
	if err := r.Claim.Validate(); err != nil {
		return err
	}
	if err := r.Quotas.Validate(); err != nil {
		return err
	}
	if err := r.Contract.Validate(); err != nil {
		return err
	}
	if len(r.Facts) > r.Quotas.MaxFactsPerGeneration {
		return fmt.Errorf("%w: %d facts exceed max_facts_per_generation %d",
			ErrQuotaExceeded, len(r.Facts), r.Quotas.MaxFactsPerGeneration)
	}
	seen := make(map[string]struct{}, len(r.Facts))
	for i, fact := range r.Facts {
		if err := r.Contract.ValidateFact(fact); err != nil {
			return fmt.Errorf("facts[%d]: %w", i, err)
		}
		key := fact.Kind + "\x00" + fact.StableKey
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: facts[%d] duplicates kind %q stable_key", ErrInvalidFact, i, fact.Kind)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// Validate checks that every claim field is present and bounded.
func (c Claim) Validate() error {
	for _, field := range []struct{ name, value string }{
		{"claim.component_id", c.ComponentID},
		{"claim.instance_id", c.InstanceID},
		{"claim.scope.id", c.Scope.ID},
		{"claim.scope.kind", c.Scope.Kind},
		{"claim.generation_id", c.GenerationID},
		{"claim.work_item_id", c.WorkItemID},
		{"claim.fencing_token", c.FencingToken},
	} {
		if err := validateText(field.name, field.value); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidClaim, err)
		}
	}
	if !domainPattern.MatchString(c.Domain) {
		return fmt.Errorf("%w: claim.domain %q must match %s", ErrInvalidClaim, c.Domain, domainPattern)
	}
	if c.Attempt < 1 {
		return fmt.Errorf("%w: claim.attempt must be >= 1", ErrInvalidClaim)
	}
	if c.Deadline.IsZero() {
		return fmt.Errorf("%w: claim.deadline is required", ErrInvalidClaim)
	}
	return nil
}

// Validate checks that every quota is positive and at or below its ceiling.
func (q Quotas) Validate() error {
	for _, field := range []struct {
		name    string
		value   int
		ceiling int
	}{
		{"max_facts_per_generation", q.MaxFactsPerGeneration, MaxFactsPerGenerationCeiling},
		{"max_intents_per_claim", q.MaxIntentsPerClaim, MaxIntentsPerClaimCeiling},
		{"max_bytes_per_intent", q.MaxBytesPerIntent, MaxBytesPerIntentCeiling},
	} {
		if field.value < 1 || field.value > field.ceiling {
			return fmt.Errorf("%w: %s must be within [1,%d]", ErrInvalidQuota, field.name, field.ceiling)
		}
	}
	return nil
}

// Validate checks the protocol, the declared input facts, and the declared
// graph surface.
func (c Contract) Validate() error {
	if c.ProtocolVersion != ProtocolVersionV1Alpha1 {
		return fmt.Errorf("%w: %w", ErrInvalidContract, ErrUnsupportedProtocol)
	}
	if len(c.Facts) == 0 {
		return fmt.Errorf("%w: at least one input fact kind is required", ErrInvalidContract)
	}
	seen := make(map[string]struct{}, len(c.Facts))
	for i, decl := range c.Facts {
		if !kindPattern.MatchString(decl.Kind) {
			return fmt.Errorf("%w: facts[%d].kind %q must match %s", ErrInvalidContract, i, decl.Kind, kindPattern)
		}
		if _, dup := seen[decl.Kind]; dup {
			return fmt.Errorf("%w: facts[%d].kind %q is declared twice", ErrInvalidContract, i, decl.Kind)
		}
		seen[decl.Kind] = struct{}{}
		if len(decl.SchemaVersions) == 0 {
			return fmt.Errorf("%w: facts[%d] must declare a schema version", ErrInvalidContract, i)
		}
		for _, version := range decl.SchemaVersions {
			if !semverPattern.MatchString(version) {
				return fmt.Errorf("%w: facts[%d] schema version %q must be semantic", ErrInvalidContract, i, version)
			}
		}
	}
	if len(c.Labels)+len(c.EdgeTypes)+len(c.FindingKinds) == 0 {
		return fmt.Errorf("%w: declare at least one label, edge type, or finding kind", ErrInvalidContract)
	}
	for _, group := range []struct {
		name    string
		values  []string
		pattern *regexp.Regexp
	}{
		{"labels", c.Labels, labelPattern},
		{"edge_types", c.EdgeTypes, labelPattern},
		{"finding_kinds", c.FindingKinds, kindPattern},
	} {
		if err := validateNameSet(group.name, group.values, group.pattern); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidContract, err)
		}
	}
	return nil
}

// ValidateFact checks one input fact against the declared contract: a declared
// kind and schema version, a bounded stable key, an observed time, and a
// payload that carries no credential-like key or value.
func (c Contract) ValidateFact(f Fact) error {
	decl, ok := c.declaration(f.Kind)
	if !ok {
		return fmt.Errorf("%w: kind %q is not declared", ErrInvalidFact, f.Kind)
	}
	declared := false
	for _, version := range decl.SchemaVersions {
		if version == f.SchemaVersion {
			declared = true
		}
	}
	if !declared {
		return fmt.Errorf("%w: kind %q schema_version %q is not declared", ErrInvalidFact, f.Kind, f.SchemaVersion)
	}
	if strings.TrimSpace(f.StableKey) == "" || len(f.StableKey) > maxStableKeyLen || hasControl(f.StableKey) {
		return fmt.Errorf("%w: kind %q stable_key must be non-blank, printable, and bounded", ErrInvalidFact, f.Kind)
	}
	if f.ObservedAt.IsZero() {
		return fmt.Errorf("%w: kind %q observed_at is required", ErrInvalidFact, f.Kind)
	}
	if f.Payload == nil {
		return fmt.Errorf("%w: kind %q payload is required", ErrInvalidFact, f.Kind)
	}
	if err := scanValue(f.Payload, "payload", scanOptions{}); err != nil {
		return fmt.Errorf("%w: kind %q: %w", ErrInvalidFact, f.Kind, err)
	}
	return nil
}

func (c Contract) declaration(kind string) (FactDeclaration, bool) {
	for _, decl := range c.Facts {
		if decl.Kind == kind {
			return decl, true
		}
	}
	return FactDeclaration{}, false
}

// AllowsLabel reports whether the contract declares the node label.
func (c Contract) AllowsLabel(label string) bool { return contains(c.Labels, label) }

// AllowsEdgeType reports whether the contract declares the relationship type.
func (c Contract) AllowsEdgeType(relType string) bool { return contains(c.EdgeTypes, relType) }

// AllowsFindingKind reports whether the contract declares the finding kind.
func (c Contract) AllowsFindingKind(kind string) bool { return contains(c.FindingKinds, kind) }

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func validateNameSet(name string, values []string, pattern *regexp.Regexp) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if !pattern.MatchString(value) {
			return fmt.Errorf("%s entry %q must match %s", name, value, pattern)
		}
		if _, dup := seen[value]; dup {
			return fmt.Errorf("%s entry %q is declared twice", name, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}

func validateText(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	if len(value) > maxTextBytes || hasControl(value) {
		return fmt.Errorf("%s must be printable and at most %d bytes", field, maxTextBytes)
	}
	return nil
}

func hasControl(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}
