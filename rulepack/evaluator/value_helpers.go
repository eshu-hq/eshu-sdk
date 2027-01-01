// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package evaluator

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

// provenEmptyExpr reports whether an empty evalExpr result is a proven empty
// literal rather than an empty or missing ref.
func provenEmptyExpr(x rulepack.Expr) bool {
	switch {
	case x.Literal != nil && x.Ref == "" && len(x.Coalesce) == 0 && len(x.Concat) == 0 && x.JoinList == "" && x.MapKV == "" && x.StableID == nil:
		return *x.Literal == ""
	case len(x.Coalesce) > 0:
		for _, branch := range x.Coalesce {
			if provenEmptyExpr(branch) {
				return true
			}
		}
		return false
	case len(x.Concat) > 0:
		for _, part := range x.Concat {
			if !provenEmptyExpr(part) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// evalExprAllowEmpty is evalExpr that keeps an empty string value, used
// strictly for optional_properties rendering.
func evalExprAllowEmpty(x rulepack.Expr, e env, rc regexCache) (string, bool) {
	if x.Literal != nil && *x.Literal == "" && x.Ref == "" && len(x.Coalesce) == 0 && len(x.Concat) == 0 && x.JoinList == "" && x.MapKV == "" && x.StableID == nil && len(x.Normalize) == 0 {
		return "", true
	}
	if value, ok := evalExpr(x, e, rc); ok {
		return value, true
	}
	var (
		value string
		ok    bool
	)
	switch {
	case x.Ref != "":
		raw, found := resolve(e, x.Ref)
		if !found {
			return "", false
		}
		value, ok = scalar(raw)
	case len(x.Coalesce) > 0:
		for _, branch := range x.Coalesce {
			if value, ok = evalExprAllowEmpty(branch, e, rc); ok {
				break
			}
		}
	case len(x.Concat) > 0:
		var b strings.Builder
		ok = true
		for _, part := range x.Concat {
			s, found := evalExprAllowEmpty(part, e, rc)
			if !found {
				return "", false
			}
			b.WriteString(s)
		}
		value = b.String()
	}
	if !ok {
		return "", false
	}
	for _, n := range x.Normalize {
		if value, ok = applyNormalizer(n, value, rc); !ok {
			return "", false
		}
	}
	return value, true
}

// normalizePortToken folds an integral port representation to the decimal
// token Option D keys SecurityGroupRule identities on. Empty stays empty so
// all-ports rules remain distinct from port 0.
func normalizePortToken(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", true
	}
	if n, err := strconv.ParseInt(value, 10, 64); err == nil {
		return strconv.FormatInt(n, 10), true
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil && f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10), true
	}
	return value, true
}

func canonicalizeCIDR(value string) (string, bool) {
	prefix, err := netip.ParsePrefix(strings.TrimSpace(value))
	if err != nil {
		return "", false
	}
	return prefix.Masked().String(), true
}

func evalJoinList(e env, ref string) (string, bool) {
	values, ok := evalJoinListItems(e, ref)
	if !ok {
		return "", false
	}
	return strings.Join(values, ","), true
}

func evalJoinListPresence(e env, ref string) (string, tri) {
	raw, status := resolveListRef(e, ref)
	switch status {
	case refUnreadable:
		return "", triUnknown
	case refAbsent:
		return "", triFalse
	}
	items, ok := asList(raw)
	if !ok {
		return "", triUnknown
	}
	if values, ok := evalJoinListItems(e, ref); ok {
		return strings.Join(values, ","), triTrue
	}
	for _, item := range items {
		if _, isScalar := scalar(item); !isScalar {
			return "", triUnknown
		}
	}
	return "", triFalse
}

func evalJoinListItems(e env, ref string) ([]string, bool) {
	raw, status := resolveListRef(e, ref)
	if status != refPresent {
		return nil, false
	}
	items, ok := asList(raw)
	if !ok {
		return nil, false
	}
	seen := map[string]struct{}{}
	var values []string
	for _, item := range items {
		text, isScalar := scalar(item)
		if !isScalar {
			continue
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if _, dup := seen[text]; dup {
			continue
		}
		seen[text] = struct{}{}
		values = append(values, text)
	}
	if len(values) == 0 {
		return nil, false
	}
	slices.Sort(values)
	return values, true
}

func evalMapKV(e env, ref string) (string, bool) {
	pairs, ok := evalMapKVItems(e, ref)
	if !ok {
		return "", false
	}
	return strings.Join(pairs, ","), true
}

func evalMapKVPresence(e env, ref string) (string, tri) {
	raw, status := resolveListRef(e, ref)
	switch status {
	case refUnreadable:
		return "", triUnknown
	case refAbsent:
		return "", triFalse
	}
	switch m := raw.(type) {
	case map[string]any:
		if pairs, ok := evalMapKVItems(e, ref); ok {
			return strings.Join(pairs, ","), triTrue
		}
		for _, value := range m {
			if _, isScalar := scalar(value); !isScalar {
				return "", triUnknown
			}
		}
		return "", triFalse
	case map[string]string:
		if pairs, ok := evalMapKVItems(e, ref); ok {
			return strings.Join(pairs, ","), triTrue
		}
		return "", triFalse
	default:
		return "", triUnknown
	}
}

func evalMapKVItems(e env, ref string) ([]string, bool) {
	raw, found := resolve(e, ref)
	if !found || raw == nil {
		return nil, false
	}
	var pairs []string
	switch m := raw.(type) {
	case map[string]any:
		for key, value := range m {
			k := strings.TrimSpace(key)
			text, ok := scalar(value)
			if k == "" || !ok {
				continue
			}
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			pairs = append(pairs, k+"="+text)
		}
	case map[string]string:
		for key, value := range m {
			k := strings.TrimSpace(key)
			text := strings.TrimSpace(value)
			if k == "" || text == "" {
				continue
			}
			pairs = append(pairs, k+"="+text)
		}
	default:
		return nil, false
	}
	if len(pairs) == 0 {
		return nil, false
	}
	slices.Sort(pairs)
	pairs = slices.Compact(pairs)
	return pairs, true
}
