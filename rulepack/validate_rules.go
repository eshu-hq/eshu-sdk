// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

func (v *validator) rule(r Rule, emitted map[string]struct{}) error {
	lim := v.p.Limits
	switch r.Kind {
	case RuleKindExtractKey:
		if err := onlyFields(r, "input", "key", "for_each", "when"); err != nil {
			return err
		}
		if _, ok := v.inputs[r.Input]; !ok {
			return fmt.Errorf("unknown input %q", r.Input)
		}
		scope := roots{"fact": {}}
		if r.When != nil {
			if err := validatePredicate(*r.When, scope, 1, lim); err != nil {
				return fmt.Errorf("when: %w", err)
			}
		}
		if fe := r.ForEach; fe != nil {
			if err := checkRef(fe.Path, scope); err != nil {
				return err
			}
			if err := checkIdent("for_each as", fe.As); err != nil {
				return err
			}
			if slices.Contains([]string{"fact", "left", "right", "key", "join_status", "rollup"}, fe.As) {
				return fmt.Errorf("for_each as %q shadows a reserved name", fe.As)
			}
			if fe.Max < 1 || fe.Max > lim.MaxForEach {
				return fmt.Errorf("for_each max must be within [1,%d]", lim.MaxForEach)
			}
			scope = scope.with(fe.As)
		}
		if r.Key == nil {
			return errors.New("extract_key requires key")
		}
		return validateExpr(*r.Key, scope, 1, lim.MaxExpressionDepth)
	case RuleKindMatch:
		return v.matchRule(r)
	case RuleKindRollup:
		return v.rollup(r)
	case RuleKindAdmit:
		return v.admit(r)
	case RuleKindDerive:
		return v.derive(r, emitted)
	case RuleKindExplain:
		return v.explain(r)
	default:
		return fmt.Errorf("unknown rule kind %q", r.Kind)
	}
}

func (v *validator) admit(r Rule) error {
	lim := v.p.Limits
	if err := onlyFields(r, "match", "when", "confidence", "min_confidence", "provisional_min_confidence", "group_by"); err != nil {
		return err
	}
	if m, ok := v.rules[r.Match]; !ok || (m.Kind != RuleKindMatch && m.Kind != RuleKindRollup) {
		return fmt.Errorf("match must name a match or rollup rule, got %q", r.Match)
	}
	// Both confidences are required: an omitted one must never read as 0, which
	// would admit at zero confidence.
	for name, value := range map[string]*float64{"confidence": r.Confidence, "min_confidence": r.MinConfidence} {
		if value == nil {
			return fmt.Errorf("%s is required", name)
		}
		if !model.ConfidenceInRange(*value) {
			return fmt.Errorf("%s must be a finite number within [0,1]", name)
		}
	}
	if pm := r.ProvisionalMinConfidence; pm != nil {
		if !model.ConfidenceInRange(*pm) || *pm >= *r.MinConfidence {
			return errors.New("provisional_min_confidence must be finite, within [0,1], and below min_confidence")
		}
	}
	if r.When == nil {
		return errors.New("admit requires when")
	}
	allowed := v.admitRoots(r)
	if err := validatePredicate(*r.When, allowed, 1, lim); err != nil {
		return err
	}
	if r.GroupBy != nil {
		return validateExpr(*r.GroupBy, allowed, 1, lim.MaxExpressionDepth)
	}
	return nil
}

func (v *validator) derive(r Rule, emitted map[string]struct{}) error {
	if err := onlyFields(r, "from", "emit"); err != nil {
		return err
	}
	admit, ok := v.rules[r.From]
	if !ok || admit.Kind != RuleKindAdmit {
		return fmt.Errorf("from must name an admit rule, got %q", r.From)
	}
	if n := len(r.Emit); n == 0 || n > HardMaxFanIn {
		return fmt.Errorf("emit needs 1..%d output names, has %d", HardMaxFanIn, n)
	}
	allowed := v.admitRoots(admit)
	seen := map[string]struct{}{}
	for _, name := range r.Emit {
		out, ok := v.outputs[name]
		if !ok {
			return fmt.Errorf("unknown output %q", name)
		}
		if _, dup := seen[name]; dup {
			return fmt.Errorf("output %q emitted twice", name)
		}
		seen[name] = struct{}{}
		emitted[name] = struct{}{}
		if err := v.output(out, allowed); err != nil {
			return fmt.Errorf("output %q: %w", name, err)
		}
	}
	return nil
}

func (v *validator) output(o Output, allowed roots) error {
	lim := v.p.Limits
	need := func(e *Expr, name string, want bool) error {
		if want != (e != nil) {
			return fmt.Errorf("%s kind %s %s", o.Kind, map[bool]string{true: "requires", false: "forbids"}[want], name)
		}
		if e == nil {
			return nil
		}
		return validateExpr(*e, allowed, 1, lim.MaxExpressionDepth)
	}
	wantID, wantEnds, wantLabel, optLabel, wantProps, allowIdentityKeys := false, false, false, false, false, false
	switch o.Kind {
	case OutputNode:
		wantID, wantLabel, allowIdentityKeys = true, true, true
	case OutputFinding:
		wantID, wantLabel = true, true
	case OutputEdge:
		wantEnds, wantLabel = true, true
	case OutputNodeProperties:
		wantID, optLabel, wantProps, allowIdentityKeys = true, true, true, true
	default:
		return fmt.Errorf("unknown output kind %q", o.Kind)
	}
	if err := need(o.ID, "id", wantID); err != nil {
		return err
	}
	if err := need(o.From, "from", wantEnds); err != nil {
		return err
	}
	if err := need(o.To, "to", wantEnds); err != nil {
		return err
	}
	if wantLabel && o.Label == "" {
		return fmt.Errorf("%s kind requires label", o.Kind)
	}
	if !wantLabel && !optLabel && o.Label != "" {
		return fmt.Errorf("%s kind forbids label", o.Kind)
	}
	if o.Label != "" {
		if err := checkText("label", o.Label); err != nil {
			return err
		}
	}
	if len(o.IdentityKeys) > 0 {
		if !allowIdentityKeys {
			return fmt.Errorf("%s kind forbids identity_keys", o.Kind)
		}
		if o.Label == "" {
			return fmt.Errorf("%s kind identity_keys requires label", o.Kind)
		}
		if len(o.IdentityKeys) > HardMaxFanIn {
			return fmt.Errorf("more than %d identity_keys entries", HardMaxFanIn)
		}
		seenKey := make(map[string]struct{}, len(o.IdentityKeys))
		for _, k := range o.IdentityKeys {
			if err := checkIdent("identity_key", k); err != nil {
				return err
			}
			if _, dup := seenKey[k]; dup {
				return fmt.Errorf("duplicate identity_key %q", k)
			}
			seenKey[k] = struct{}{}
		}
		if o.Kind == OutputNode && len(o.IdentityKeys) > 1 {
			for _, k := range o.IdentityKeys {
				if _, ok := o.Properties[k]; !ok {
					return fmt.Errorf("composite identity_key %q must be set in properties", k)
				}
			}
		}
	}
	if wantProps && len(o.Properties) == 0 && len(o.OptionalProperties) == 0 {
		return fmt.Errorf("%s kind requires properties", o.Kind)
	}
	if err := v.exprMap("property", o.Properties, allowed); err != nil {
		return err
	}
	if err := v.exprMap("optional_property", o.OptionalProperties, allowed); err != nil {
		return err
	}
	for name := range o.OptionalProperties {
		if _, dup := o.Properties[name]; dup {
			return fmt.Errorf("optional_property %q duplicates a required property", name)
		}
	}
	if o.TruthLevel != "" {
		if !o.TruthLevel.Valid() {
			return fmt.Errorf("unknown truth_level %q", o.TruthLevel)
		}
		if o.TruthLevel.Rank() > v.p.TruthCeiling.Rank() {
			return fmt.Errorf("truth_level %q exceeds the pack truth_ceiling %q", o.TruthLevel, v.p.TruthCeiling)
		}
	}
	return nil
}

func (v *validator) exprMap(what string, m map[string]Expr, allowed roots) error {
	if len(m) > HardMaxFanIn {
		return fmt.Errorf("more than %d %s entries", HardMaxFanIn, what)
	}
	for name, e := range m {
		if err := checkIdent(what+" name", name); err != nil {
			return err
		}
		if err := validateExpr(e, allowed, 1, v.p.Limits.MaxExpressionDepth); err != nil {
			return fmt.Errorf("%s %q: %w", what, name, err)
		}
	}
	return nil
}

func (v *validator) explain(r Rule) error {
	if err := onlyFields(r, "for", "message", "fields"); err != nil {
		return err
	}
	admit, ok := v.rules[r.For]
	if !ok || admit.Kind != RuleKindAdmit {
		return fmt.Errorf("for must name an admit rule, got %q", r.For)
	}
	if err := checkText("message", r.Message); err != nil {
		return err
	}
	return v.exprMap("field", r.Fields, v.admitRoots(admit))
}

// onlyFields rejects any rule field outside the allowed set for its kind, so a
// pack cannot carry settings that look meaningful and are silently ignored.
func onlyFields(r Rule, allowed ...string) error {
	set := map[string]bool{}
	for _, a := range allowed {
		set[a] = true
	}
	present := map[string]bool{
		"input": r.Input != "", "key": r.Key != nil, "for_each": r.ForEach != nil,
		"left": r.Left != "", "index": r.Index != "", "max_matches": r.MaxMatches != nil, "joins": len(r.Joins) > 0,
		"items": r.Items != "", "dedup_key": r.DedupKey != nil, "classes": len(r.Classes) > 0,
		"default_class": r.DefaultClass != "", "default_reason": r.DefaultReason != "", "collect": len(r.Collect) > 0,
		"match": r.Match != "", "when": r.When != nil, "confidence": r.Confidence != nil,
		"min_confidence": r.MinConfidence != nil, "provisional_min_confidence": r.ProvisionalMinConfidence != nil,
		"group_by": r.GroupBy != nil, "from": r.From != "", "emit": len(r.Emit) > 0,
		"for": r.For != "", "message": r.Message != "", "fields": len(r.Fields) > 0,
	}
	var stray []string
	for field, isSet := range present {
		if isSet && !set[field] {
			stray = append(stray, field)
		}
	}
	if len(stray) > 0 {
		slices.Sort(stray)
		return fmt.Errorf("%s rules must not set %s", r.Kind, strings.Join(stray, ", "))
	}
	return nil
}
