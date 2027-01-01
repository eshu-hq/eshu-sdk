// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack

import "fmt"

// edgeEnds validates an output's endpoint expressions and edge identity keys.
// Edge outputs (wantEnds) set exactly one of from or from_keys and exactly one
// of to or to_keys; every other kind forbids all four. edge_identity_keys is
// edge-only, bounded by HardMaxFanIn, unique, and each key must name a
// required property so the relationship MERGE key always resolves.
func (v *validator) edgeEnds(o Output, wantEnds bool, allowed roots) error {
	maxDepth := v.p.Limits.MaxExpressionDepth
	if wantEnds {
		if err := v.edgeEnd(o, "from", o.From, o.FromKeys, allowed, maxDepth); err != nil {
			return err
		}
		if err := v.edgeEnd(o, "to", o.To, o.ToKeys, allowed, maxDepth); err != nil {
			return err
		}
	} else {
		for _, f := range []struct {
			name string
			set  bool
		}{
			{"from", o.From != nil},
			{"to", o.To != nil},
			{"from_keys", len(o.FromKeys) > 0},
			{"to_keys", len(o.ToKeys) > 0},
		} {
			if f.set {
				return fmt.Errorf("%s kind forbids %s", o.Kind, f.name)
			}
		}
	}
	if len(o.EdgeIdentityKeys) == 0 {
		return nil
	}
	if o.Kind != OutputEdge {
		return fmt.Errorf("%s kind forbids edge_identity_keys", o.Kind)
	}
	if len(o.EdgeIdentityKeys) > HardMaxFanIn {
		return fmt.Errorf("more than %d edge_identity_keys entries", HardMaxFanIn)
	}
	seen := make(map[string]struct{}, len(o.EdgeIdentityKeys))
	for _, k := range o.EdgeIdentityKeys {
		if err := checkIdent("edge_identity_key", k); err != nil {
			return err
		}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("duplicate edge_identity_key %q", k)
		}
		seen[k] = struct{}{}
		if _, ok := o.Properties[k]; !ok {
			return fmt.Errorf("edge_identity_key %q must be set in properties", k)
		}
	}
	return nil
}

// edgeEnd validates one endpoint: exactly one of the single expression or the
// composite key map, each bounded and rooted in allowed.
func (v *validator) edgeEnd(o Output, name string, single *Expr, keys map[string]Expr, allowed roots, maxDepth int) error {
	hasSingle, hasKeys := single != nil, len(keys) > 0
	if hasSingle == hasKeys {
		return fmt.Errorf("%s kind must set exactly one of %s or %s_keys", o.Kind, name, name)
	}
	if hasSingle {
		return validateExpr(*single, allowed, 1, maxDepth)
	}
	return v.exprMap(name+"_key", keys, allowed)
}
