// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"encoding/json"
	"slices"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// truth is a three-valued predicate result. A mapping emits only on yes;
// no and unknown both suppress, so missing evidence never produces a fact.
type truth int8

const (
	unknown truth = iota
	no
	yes
)

func truthOf(b bool) truth {
	if b {
		return yes
	}
	return no
}

func (t truth) not() truth {
	switch t {
	case yes:
		return no
	case no:
		return yes
	}
	return unknown
}

// eval applies Kleene logic: all_of is no if any child is no, any_of is yes
// if any child is yes, and unknown otherwise propagates.
func (r *runner) eval(p collectorpack.Predicate, item any) truth {
	switch p.Op {
	case collectorpack.PredExists, collectorpack.PredNotExists:
		_, ok := r.evalField(*p.Left, item)
		if p.Op == collectorpack.PredNotExists {
			return truthOf(!ok)
		}
		return truthOf(ok)
	case collectorpack.PredIsTrue, collectorpack.PredIsFalse:
		value, ok := r.evalField(*p.Left, item)
		b, isBool := value.(bool)
		if !ok || !isBool {
			return unknown
		}
		return truthOf(b == (p.Op == collectorpack.PredIsTrue))
	case collectorpack.PredEquals, collectorpack.PredNotEquals:
		left, okLeft := r.evalField(*p.Left, item)
		right, okRight := r.evalField(*p.Right, item)
		if !okLeft || !okRight {
			return unknown
		}
		result := truthOf(equalValues(left, right))
		if p.Op == collectorpack.PredNotEquals {
			return result.not()
		}
		return result
	case collectorpack.PredIn:
		value, ok := r.evalField(*p.Left, item)
		text, scalar := toString(value)
		if !ok || !scalar {
			return unknown
		}
		return truthOf(slices.Contains(p.Values, text))
	case collectorpack.PredAllOf:
		result := yes
		for _, child := range p.Of {
			switch r.eval(child, item) {
			case no:
				return no
			case unknown:
				result = unknown
			}
		}
		return result
	case collectorpack.PredAnyOf:
		result := no
		for _, child := range p.Of {
			switch r.eval(child, item) {
			case yes:
				return yes
			case unknown:
				result = unknown
			}
		}
		return result
	case collectorpack.PredNot:
		return r.eval(p.Of[0], item).not()
	}
	return unknown
}

// equalValues compares canonical JSON, so 1 and 1.0 match but 1 and "1" do
// not.
func equalValues(a, b any) bool {
	left, errLeft := json.Marshal(a)
	right, errRight := json.Marshal(b)
	return errLeft == nil && errRight == nil && string(left) == string(right)
}
