// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
)

// ErrInvalid wraps every structural or bound violation Validate reports.
var ErrInvalid = errors.New("invalid correlation pack")

var semverRE = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// Validate checks the pack against the v1 contract: structure, references,
// the closed normalizer and predicate sets, finite confidences, anchored RE2
// regexes, duplicate names, and every hard bound in limits.go. It validates the
// normalized form, so callers need not call Normalized first.
func (p Pack) Validate() error {
	v := newValidator(p.Normalized())
	if err := v.run(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return nil
}

type validator struct {
	p       Pack
	inputs  map[string]Input
	rules   map[string]Rule
	indexes map[string]Index
	outputs map[string]Output
}

func newValidator(p Pack) *validator {
	return &validator{
		p:       p,
		inputs:  map[string]Input{},
		rules:   map[string]Rule{},
		indexes: map[string]Index{},
		outputs: map[string]Output{},
	}
}

func checkIdent(what, value string) error {
	if !identRE.MatchString(value) {
		return fmt.Errorf("%s %q must match %s", what, value, identRE)
	}
	return nil
}

func (v *validator) run() error {
	p := v.p
	if p.APIVersion != APIVersion {
		return fmt.Errorf("api_version must be %q, got %q", APIVersion, p.APIVersion)
	}
	if err := v.metadata(); err != nil {
		return err
	}
	if err := v.limits(); err != nil {
		return err
	}
	switch p.TiePolicy {
	case TieAbstainAmbiguous, TieAbstainOnConflict:
	default:
		return fmt.Errorf("unknown tie_policy %q", p.TiePolicy)
	}
	switch p.DuplicatePolicy {
	case "", DuplicateFirstWriterWins, DuplicateLastWriterWins, DuplicateMaxSourceOrderKey:
	default:
		return fmt.Errorf("unknown duplicate_policy %q", p.DuplicatePolicy)
	}
	if !p.TruthCeiling.Valid() {
		return fmt.Errorf("unknown truth_ceiling %q", p.TruthCeiling)
	}
	if p.TruthCeiling.Rank() > CoreTruthCeiling.Rank() {
		return fmt.Errorf("truth_ceiling %q exceeds the core ceiling %q", p.TruthCeiling, CoreTruthCeiling)
	}
	if err := v.declarations(); err != nil {
		return err
	}
	if err := v.rulesStructure(); err != nil {
		return err
	}
	return v.contexts()
}

func (v *validator) metadata() error {
	m := v.p.Metadata
	if err := checkIdent("metadata.name", m.Name); err != nil {
		return err
	}
	if !semverRE.MatchString(m.Version) {
		return fmt.Errorf("metadata.version %q must be MAJOR.MINOR.PATCH", m.Version)
	}
	if err := checkIdent("metadata.domain", m.Domain); err != nil {
		return err
	}
	for what, value := range map[string]string{"metadata.description": m.Description, "metadata.owner": m.Owner} {
		if len(value) > HardMaxTextLength {
			return fmt.Errorf("%s is longer than %d bytes", what, HardMaxTextLength)
		}
	}
	return nil
}

func (v *validator) limits() error {
	l := v.p.Limits
	for _, c := range []struct {
		name       string
		value, max int
	}{
		{"max_rules", l.MaxRules, HardMaxRules},
		{"max_matches", l.MaxMatches, HardMaxMatches},
		{"max_for_each", l.MaxForEach, HardMaxForEach},
		{"max_intents", l.MaxIntents, HardMaxIntents},
		{"max_expression_depth", l.MaxExpressionDepth, HardMaxExpressionDepth},
		{"max_input_facts", l.MaxInputFacts, HardMaxInputFacts},
	} {
		if c.value < 1 || c.value > c.max {
			return fmt.Errorf("limits.%s must be set within [1,%d], got %d", c.name, c.max, c.value)
		}
	}
	return nil
}

func (v *validator) declarations() error {
	p := v.p
	if n := len(p.Inputs); n == 0 || n > HardMaxInputs {
		return fmt.Errorf("pack needs 1..%d inputs, has %d", HardMaxInputs, n)
	}
	for _, in := range p.Inputs {
		if err := checkIdent("input name", in.Name); err != nil {
			return err
		}
		if _, dup := v.inputs[in.Name]; dup {
			return fmt.Errorf("duplicate input name %q", in.Name)
		}
		if err := checkText("input fact_kind", in.FactKind); err != nil {
			return err
		}
		if in.SchemaVersion != "" && !semverRE.MatchString(in.SchemaVersion) {
			return fmt.Errorf("input %q schema_version %q must be MAJOR.MINOR.PATCH", in.Name, in.SchemaVersion)
		}
		if in.Scope != ScopeSame && in.Scope != ScopeCross {
			return fmt.Errorf("input %q has unknown scope %q", in.Name, in.Scope)
		}
		v.inputs[in.Name] = in
	}
	if len(p.Indexes) > HardMaxIndexes || len(p.Outputs) > HardMaxOutputs {
		return fmt.Errorf("pack declares too many indexes (max %d) or outputs (max %d)", HardMaxIndexes, HardMaxOutputs)
	}
	for _, o := range p.Outputs {
		if err := checkIdent("output name", o.Name); err != nil {
			return err
		}
		if _, dup := v.outputs[o.Name]; dup {
			return fmt.Errorf("duplicate output name %q", o.Name)
		}
		v.outputs[o.Name] = o
	}
	return nil
}

func (v *validator) rulesStructure() error {
	p := v.p
	if n := len(p.Rules); n == 0 || n > min(p.Limits.MaxRules, HardMaxRules) {
		return fmt.Errorf("pack needs 1..%d rules (limits.max_rules), has %d", min(p.Limits.MaxRules, HardMaxRules), n)
	}
	hasAdmit := false
	for _, r := range p.Rules {
		if err := checkIdent("rule name", r.Name); err != nil {
			return err
		}
		if _, dup := v.rules[r.Name]; dup {
			return fmt.Errorf("duplicate rule name %q", r.Name)
		}
		v.rules[r.Name] = r
		hasAdmit = hasAdmit || r.Kind == RuleKindAdmit
	}
	if !hasAdmit {
		return errors.New("pack needs at least one admit rule")
	}
	// Indexes reference extract_key rules, so they follow rule registration.
	for _, ix := range p.Indexes {
		if err := checkIdent("index name", ix.Name); err != nil {
			return err
		}
		if _, dup := v.indexes[ix.Name]; dup {
			return fmt.Errorf("duplicate index name %q", ix.Name)
		}
		if err := v.indexSources(ix); err != nil {
			return err
		}
		if ix.ConflictPolicy != ConflictFirstWriterWins && ix.ConflictPolicy != ConflictMarkAmbiguous {
			return fmt.Errorf("index %q has unknown conflict_policy %q", ix.Name, ix.ConflictPolicy)
		}
		v.indexes[ix.Name] = ix
	}
	return nil
}

func (v *validator) indexSources(ix Index) error {
	hasRule, hasRules := ix.Rule != "", len(ix.Rules) > 0
	if hasRule == hasRules {
		return fmt.Errorf("index %q must set exactly one of rule or rules", ix.Name)
	}
	names := []string{ix.Rule}
	if hasRules {
		if len(ix.Rules) > HardMaxFanIn {
			return fmt.Errorf("index %q has more than %d source rules", ix.Name, HardMaxFanIn)
		}
		names = ix.Rules
	}
	seen := make(map[string]struct{}, len(names))
	var scope ScopeMode
	for _, name := range names {
		if _, dup := seen[name]; dup {
			return fmt.Errorf("index %q lists duplicate rule %q", ix.Name, name)
		}
		seen[name] = struct{}{}
		src, ok := v.rules[name]
		if !ok || src.Kind != RuleKindExtractKey {
			return fmt.Errorf("index %q must name an extract_key rule, got %q", ix.Name, name)
		}
		inScope := v.inputs[src.Input].Scope
		if scope == "" {
			scope = inScope
		} else if scope != inScope {
			return fmt.Errorf("index %q source rules must share one input scope mode", ix.Name)
		}
	}
	return nil
}

// contexts validates each rule's own fields, then every output, explain field,
// and the retraction key in the scope of each admit rule that reaches them.
func (v *validator) contexts() error {
	p := v.p
	lim := p.Limits
	emitted := map[string]struct{}{}
	explained := map[string]string{}
	for _, r := range p.Rules {
		if r.Kind == RuleKindExplain {
			if prev, dup := explained[r.For]; dup {
				return fmt.Errorf("explain rules %q and %q both explain admit rule %q", prev, r.Name, r.For)
			}
			explained[r.For] = r.Name
		}
		if err := v.rule(r, emitted); err != nil {
			return fmt.Errorf("rule %q: %w", r.Name, err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(v.outputs)) {
		if _, ok := emitted[name]; !ok {
			return fmt.Errorf("output %q is not emitted by any derive rule", name)
		}
	}
	if p.Retraction.Key == nil {
		return errors.New("retraction.key is required")
	}
	for _, r := range p.Rules {
		if r.Kind != RuleKindAdmit {
			continue
		}
		// Only left, key, and any for_each alias are permitted: a decision with
		// no usable joined side must still carry a retraction key.
		scope := v.retractionRoots(r)
		if err := validateExpr(*p.Retraction.Key, scope, 1, lim.MaxExpressionDepth); err != nil {
			return fmt.Errorf("retraction.key in the scope of admit rule %q (left refs only): %w", r.Name, err)
		}
	}
	return nil
}

// matchRoots returns the reference roots visible downstream of a match rule.
func (v *validator) matchRoots(match Rule) roots {
	left := v.rules[match.Left]
	r := roots{"left": {}, "key": {}}
	if match.Index != "" {
		r["right"] = struct{}{}
	}
	if left.ForEach != nil {
		r[left.ForEach.As] = struct{}{}
	}
	if len(match.Joins) > 0 {
		r["join_status"] = struct{}{}
		for _, j := range match.Joins {
			r[j.As] = struct{}{}
		}
	}
	return r
}

// admitRoots returns the reference roots visible downstream of an admit rule.
func (v *validator) admitRoots(admit Rule) roots {
	src := v.rules[admit.Match]
	if src.Kind == RuleKindRollup {
		left := v.rules[src.Left]
		r := roots{"left": {}, "key": {}, "rollup": {}}
		if left.ForEach != nil {
			r[left.ForEach.As] = struct{}{}
		}
		return r
	}
	return v.matchRoots(src)
}

func (v *validator) retractionRoots(admit Rule) roots {
	src := v.rules[admit.Match]
	left := v.rules[src.Left]
	r := roots{"left": {}, "key": {}}
	if left.ForEach != nil {
		r[left.ForEach.As] = struct{}{}
	}
	return r
}
