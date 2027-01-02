// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/model"
)

// emitAll runs explain and derive for every decision and returns the intents:
// one admission_decision per decision plus the pack outputs of admitted ones.
// It is all-or-nothing on the intent bound.
func (r *run) emitAll(cands []*candidate) ([]Intent, error) {
	var intents []Intent
	byIdentity := map[string]Intent{}
	add := func(in Intent) error {
		id := string(in.Kind) + "\x00" + in.ID
		if prev, dup := byIdentity[id]; dup {
			if winner, ok := r.collapseDuplicate(prev, in); ok {
				byIdentity[id] = winner
				for i := range intents {
					if intents[i].Kind == winner.Kind && intents[i].ID == winner.ID {
						intents[i] = winner
						break
					}
				}
				return nil
			}
			if !sameContent(prev, in) {
				return fmt.Errorf("%w: %s %q is produced twice with different content", ErrIntentCollision, in.Kind, in.ID)
			}
			return nil
		}
		if len(intents) >= r.p.Limits.MaxIntents {
			return fmt.Errorf("%w: pack allows %d intents", ErrIntentLimit, r.p.Limits.MaxIntents)
		}
		byIdentity[id] = in
		intents = append(intents, in)
		return nil
	}
	for _, c := range cands {
		produced := r.derive(c)
		r.explain(c)
		for _, in := range produced {
			in.MatchedRules = slices.Clone(c.d.MatchedRules)
			if err := add(in); err != nil {
				return nil, err
			}
		}
		if err := add(r.decisionIntent(c)); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(intents, func(a, b Intent) int {
		if a.Kind != b.Kind {
			return strings.Compare(string(a.Kind), string(b.Kind))
		}
		return strings.Compare(a.ID, b.ID)
	})
	return intents, nil
}

func sameContent(a, b Intent) bool {
	if a.Kind != IntentNode && a.Kind != IntentEdge && a.RetractionKey != b.RetractionKey {
		return false
	}
	return a.Label == b.Label && a.From == b.From && a.To == b.To &&
		maps.Equal(a.FromKeys, b.FromKeys) && maps.Equal(a.ToKeys, b.ToKeys) &&
		a.TruthLevel == b.TruthLevel && maps.Equal(a.Properties, b.Properties) &&
		maps.EqualFunc(a.ListProperties, b.ListProperties, slices.Equal)
}

// collapseDuplicate resolves two intents for the same node or node_properties
// identity under Pack.DuplicatePolicy. Intents carrying different labels never
// collapse so label conflicts still surface ErrIntentCollision. When two
// decisions share the same LeftFactID (for example via for_each, or across
// different scopes or fact kinds) and tie on SourceOrderKey, prev is kept,
// deterministically selecting the earliest candidate in sorted decision-ID
// order.
func (r *run) collapseDuplicate(prev, next Intent) (Intent, bool) {
	if prev.Kind != IntentNode && prev.Kind != IntentNodeProperties {
		return Intent{}, false
	}
	if prev.Label != next.Label {
		return Intent{}, false
	}
	switch r.p.DuplicatePolicy {
	case rulepack.DuplicateFirstWriterWins:
		if next.LeftFactID < prev.LeftFactID {
			return next, true
		}
		return prev, true
	case rulepack.DuplicateLastWriterWins:
		if next.LeftFactID > prev.LeftFactID {
			return next, true
		}
		return prev, true
	case rulepack.DuplicateMaxSourceOrderKey:
		if next.SourceOrderKey > prev.SourceOrderKey {
			return next, true
		}
		if next.SourceOrderKey == prev.SourceOrderKey && next.LeftFactID > prev.LeftFactID {
			return next, true
		}
		return prev, true
	default:
		return Intent{}, false
	}
}

// explain attaches each explain rule's message and resolved fields to the
// decisions of the admit rule it names. A field that cannot resolve is listed
// under "unresolved" instead of being invented.
func (r *run) explain(c *candidate) {
	for _, rule := range r.p.Rules {
		if rule.Kind != rulepack.RuleKindExplain || rule.For != c.rule.Name {
			continue
		}
		if c.d.Explanation == nil {
			c.d.Explanation = map[string]string{}
		}
		c.d.Explanation["message"] = rule.Message
		var unresolved []string
		for _, name := range slices.Sorted(maps.Keys(rule.Fields)) {
			if v, ok := evalExpr(rule.Fields[name], c.scope, r.rc); ok {
				c.d.Explanation[name] = v
			} else {
				unresolved = append(unresolved, name)
			}
		}
		if len(unresolved) > 0 {
			c.d.Explanation["unresolved"] = strings.Join(unresolved, ",")
		}
		c.d.MatchedRules = append(c.d.MatchedRules, rule.Name)
	}
}

// derive renders the pack outputs for an admitted decision. If any output or
// the retraction key cannot be resolved the whole decision becomes
// missing_evidence and emits nothing: a partial write set is never published.
func (r *run) derive(c *candidate) []Intent {
	d := c.d
	if key, ok := evalExpr(*r.p.Retraction.Key, c.scope, r.rc); ok {
		d.RetractionKey = key
	}
	if d.State != model.CandidateStateAdmitted {
		return nil
	}
	// Every admitted decision must be retractable, even when no derive rule
	// fires for it: its admission_decision intent carries the same key.
	if d.RetractionKey == "" {
		d.State, d.Reason, d.TruthClamped = model.CandidateStateMissingEvidence, ReasonOutputUnresolved, false
		return nil
	}
	var out []Intent
	fired := []string{}
	for _, rule := range r.p.Rules {
		if rule.Kind != rulepack.RuleKindDerive || rule.From != c.rule.Name {
			continue
		}
		fired = append(fired, rule.Name)
		for _, name := range rule.Emit {
			in, ok := r.render(c, r.outputByName(name))
			if !ok {
				d.State, d.Reason, d.TruthClamped = model.CandidateStateMissingEvidence, ReasonOutputUnresolved, false
				return nil
			}
			out = append(out, in)
		}
	}
	d.MatchedRules = append(d.MatchedRules, fired...)
	return out
}

func (r *run) outputByName(name string) rulepack.Output {
	for _, o := range r.p.Outputs {
		if o.Name == name {
			return o
		}
	}
	return rulepack.Output{}
}

func (r *run) render(c *candidate, o rulepack.Output) (Intent, bool) {
	in := Intent{
		Label:          o.Label,
		DecisionID:     c.d.ID,
		State:          c.d.State,
		PackName:       r.p.Metadata.Name,
		PackVersion:    r.p.Metadata.Version,
		PackDigest:     r.digest,
		RetractionKey:  c.d.RetractionKey,
		SourceOrderKey: c.match.left.fact.SourceOrderKey,
		LeftFactID:     c.d.LeftFactID,
	}
	declared := o.TruthLevel
	if declared == "" {
		declared = r.p.TruthCeiling
	}
	in.TruthLevel = rulepack.WeakerOf(declared, c.d.TruthLevel)
	if in.TruthLevel != declared {
		c.d.TruthClamped = true
	}
	eval := func(e *rulepack.Expr) (string, bool) { return evalExpr(*e, c.scope, r.rc) }
	if len(o.Properties) > 0 || len(o.OptionalProperties) > 0 {
		in.Properties = make(map[string]string, len(o.Properties)+len(o.OptionalProperties))
		in.ListProperties = map[string][]string{}
		for name, e := range o.Properties {
			v, found := evalExpr(e, c.scope, r.rc)
			if !found {
				return Intent{}, false
			}
			in.Properties[name] = v
			if items, ok := listItems(e, c.scope, r.rc); ok {
				in.ListProperties[name] = items
			}
		}
		for name, e := range o.OptionalProperties {
			if v, found := evalExprAllowEmpty(e, c.scope, r.rc); found {
				in.Properties[name] = v
				if items, ok := listItems(e, c.scope, r.rc); ok {
					in.ListProperties[name] = items
				}
			}
		}
		if len(in.ListProperties) == 0 {
			in.ListProperties = nil
		}
		if len(in.Properties) == 0 {
			in.Properties = nil
		}
	}
	// Endpoints and IDs resolve after properties: an edge's ID folds in its
	// edge_identity_keys property values so parallel edges between the same
	// endpoints stay distinct.
	var ok bool
	switch o.Kind {
	case rulepack.OutputNode:
		in.Kind = IntentNode
		in.ID, ok = eval(o.ID)
	case rulepack.OutputNodeProperties:
		in.Kind = IntentNodeProperties
		in.ID, ok = eval(o.ID)
	case rulepack.OutputFinding:
		in.Kind = IntentFinding
		in.ID, ok = eval(o.ID)
	case rulepack.OutputEdge:
		in.Kind = IntentEdge
		ok = r.renderEdgeEnds(&in, c, o)
	}
	if !ok {
		return Intent{}, false
	}
	return in, true
}

// renderEdgeEnds resolves an edge intent's endpoints and ID. A single from/to
// expression fills From/To; a composite from_keys/to_keys map fills
// FromKeys/ToKeys and sets From/To to the sorted "key=value" parts joined by
// NUL, so the ID and content comparison still see one endpoint string. The ID
// hashes [From, To] plus "key=value" for each edge_identity_key in declared
// order; an edge without edge_identity_keys hashes [From, To] only, matching
// v0.1.0.
func (r *run) renderEdgeEnds(in *Intent, c *candidate, o rulepack.Output) bool {
	evalKeyMap := func(exprs map[string]rulepack.Expr) (map[string]string, string, bool) {
		resolved := make(map[string]string, len(exprs))
		keys := slices.Sorted(maps.Keys(exprs))
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			v, found := evalExpr(exprs[k], c.scope, r.rc)
			if !found {
				return nil, "", false
			}
			resolved[k] = v
			parts = append(parts, k+"="+v)
		}
		return resolved, strings.Join(parts, "\x00"), true
	}
	var fok, tok bool
	if o.From != nil {
		in.From, fok = evalExpr(*o.From, c.scope, r.rc)
	} else {
		in.FromKeys, in.From, fok = evalKeyMap(o.FromKeys)
	}
	if o.To != nil {
		in.To, tok = evalExpr(*o.To, c.scope, r.rc)
	} else {
		in.ToKeys, in.To, tok = evalKeyMap(o.ToKeys)
	}
	if !fok || !tok {
		return false
	}
	idParts := make([]string, 0, 2+len(o.EdgeIdentityKeys))
	idParts = append(idParts, in.From, in.To)
	for _, k := range o.EdgeIdentityKeys {
		idParts = append(idParts, k+"="+in.Properties[k])
	}
	in.ID = stableID(o.Label, idParts)
	return true
}

func listItems(e rulepack.Expr, scope env, _ regexCache) ([]string, bool) {
	if len(e.Normalize) > 0 {
		return nil, false
	}
	switch {
	case e.JoinList != "":
		return evalJoinListItems(scope, e.JoinList)
	case e.MapKV != "":
		return evalMapKVItems(scope, e.MapKV)
	default:
		return nil, false
	}
}

// decisionIntent is the admission_decision record every decision produces,
// whatever its state, so operators and retraction see the negative outcomes.
func (r *run) decisionIntent(c *candidate) Intent {
	d := c.d
	props := map[string]string{
		"rule":         d.Rule,
		"reason":       d.Reason,
		"confidence":   strconv.FormatFloat(d.Confidence, 'f', -1, 64),
		"left_fact_id": d.LeftFactID,
	}
	if d.RightFactID != "" {
		props["right_fact_id"] = d.RightFactID
	}
	if len(d.CompetingWith) > 0 {
		competing := d.CompetingWith
		if limit := r.p.Limits.MaxMatches; limit > 0 && len(competing) > limit {
			competing = competing[:limit]
		}
		props["competing_with"] = strings.Join(competing, ",")
	}
	for k, v := range d.Explanation {
		props["explain."+k] = v
	}
	return Intent{
		Kind: IntentAdmissionDecision, ID: d.ID, Label: string(d.State), Properties: props,
		DecisionID: d.ID, State: d.State,
		PackName: r.p.Metadata.Name, PackVersion: r.p.Metadata.Version, PackDigest: r.digest,
		MatchedRules: slices.Clone(d.MatchedRules), TruthLevel: d.TruthLevel, RetractionKey: d.RetractionKey,
	}
}
