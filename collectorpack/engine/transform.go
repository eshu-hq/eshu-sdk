// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector/redact"
	"github.com/eshu-hq/eshu-sdk/collector/urlredact"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema/identity"
)

// evalField computes one field: its source, then the transform chain, then
// the default. A false second result means the value is unknown.
func (r *runner) evalField(f collectorpack.FieldSpec, item any) (any, bool) {
	value, ok := r.source(f, item)
	if ok && len(f.Transforms) > 0 {
		value, ok = r.applyTransforms(f.Transforms, value)
	}
	if !ok && f.Default != nil {
		return literal(f.Default), true
	}
	return value, ok
}

func literal(v any) any {
	n, err := normalize(v)
	if err != nil {
		return nil
	}
	return n
}

func (r *runner) source(f collectorpack.FieldSpec, item any) (any, bool) {
	switch {
	case f.Path != "":
		value, ok := lookupPath(item, f.Path)
		return value, ok && value != nil
	case f.Literal != nil:
		return literal(f.Literal), true
	case f.Config != "":
		value, ok := r.config[f.Config]
		return value, ok && value != nil
	case len(f.Coalesce) > 0:
		for _, child := range f.Coalesce {
			if value, ok := r.evalField(child, item); ok && !blank(value) {
				return value, true
			}
		}
	case len(f.Concat) > 0:
		var b strings.Builder
		for _, child := range f.Concat {
			value, ok := r.evalField(child, item)
			text, scalar := toString(value)
			if !ok || !scalar {
				return nil, false
			}
			b.WriteString(text)
		}
		return b.String(), true
	case f.StableID != nil:
		fields, ok := r.evalMap(f.StableID.Fields, item)
		if ok {
			return identity.StableID(f.StableID.Namespace, fields), true
		}
	}
	return nil, false
}

// evalMap evaluates every field; any unknown field makes the map unknown.
func (r *runner) evalMap(fields map[string]collectorpack.FieldSpec, item any) (map[string]any, bool) {
	out := make(map[string]any, len(fields))
	for name, f := range fields {
		value, ok := r.evalField(f, item)
		if !ok {
			return nil, false
		}
		out[name] = value
	}
	return out, true
}

// blank reports nil, "", and empty arrays or objects.
func blank(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}

func (r *runner) applyTransforms(chain []collectorpack.Transform, value any) (any, bool) {
	for _, t := range chain {
		var ok bool
		if value, ok = r.transform(t, value); !ok {
			return nil, false
		}
	}
	return value, true
}

// transform applies one closed operator. A type mismatch (for example lower
// on an object) makes the value unknown rather than failing the run.
func (r *runner) transform(t collectorpack.Transform, value any) (any, bool) {
	switch t.Op {
	case collectorpack.OpStableID:
		return identity.StableID(t.Namespace, map[string]any{"value": value}), true
	case collectorpack.OpLookup:
		key, ok := toString(value)
		if !ok {
			return nil, false
		}
		found, ok := r.caches[t.Cache][key]
		return found, ok
	case collectorpack.OpCount:
		switch v := value.(type) {
		case []any:
			return int64(len(v)), true
		case map[string]any:
			return int64(len(v)), true
		}
		return nil, false
	case collectorpack.OpToString:
		if text, ok := toString(value); ok {
			return text, true
		}
		data, err := json.Marshal(value)
		return string(data), err == nil && value != nil
	case collectorpack.OpSortedKeys:
		return sortedKeys(value)
	case collectorpack.OpDropKeys:
		return dropKeys(value, t.Keys)
	}
	text, ok := toString(value)
	if !ok {
		return nil, false
	}
	return stringOp(t, text)
}

func stringOp(t collectorpack.Transform, s string) (any, bool) {
	switch t.Op {
	case collectorpack.OpLower:
		return strings.ToLower(s), true
	case collectorpack.OpUpper:
		return strings.ToUpper(s), true
	case collectorpack.OpTrim:
		return strings.TrimSpace(s), true
	case collectorpack.OpTrimPrefix:
		return strings.TrimPrefix(s, t.Arg), true
	case collectorpack.OpTrimSuffix:
		return strings.TrimSuffix(s, t.Arg), true
	case collectorpack.OpSplitFirst:
		first, _, _ := strings.Cut(s, t.Arg)
		return first, true
	case collectorpack.OpStripScheme:
		if i := strings.Index(s, "://"); i > 0 {
			return s[i+3:], true
		}
		return s, true
	case collectorpack.OpStripPort:
		return stripPort(s), true
	case collectorpack.OpSlug:
		return slug(s), true
	case collectorpack.OpSHA256:
		sum := redact.Fingerprint(s)
		return sum, sum != ""
	case collectorpack.OpSanitizeURL:
		clean := urlredact.SanitizeURL(s)
		return clean, clean != ""
	case collectorpack.OpStripURLQuery:
		return stripURLQuery(s)
	case collectorpack.OpScrubPII:
		return scrubPII(s), true
	}
	return nil, false
}

func stripPort(s string) string {
	i := strings.LastIndexByte(s, ':')
	if i < 0 || i == len(s)-1 {
		return s
	}
	for _, c := range s[i+1:] {
		if c < '0' || c > '9' {
			return s
		}
	}
	host := s[:i]
	if strings.Contains(host, ":") && !strings.HasSuffix(host, "]") {
		return s
	}
	return host
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(s) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

func stripURLQuery(s string) (any, bool) {
	clean := urlredact.SanitizeURL(s)
	u, err := url.Parse(clean)
	if clean == "" || err != nil {
		return nil, false
	}
	u.RawQuery, u.ForceQuery, u.Fragment, u.RawFragment = "", false, "", ""
	return u.String(), true
}

func sortedKeys(value any) (any, bool) {
	var keys []string
	switch v := value.(type) {
	case map[string]any:
		keys = slices.Collect(maps.Keys(v))
	case []any:
		for _, element := range v {
			text, ok := toString(element)
			if !ok {
				return nil, false
			}
			keys = append(keys, text)
		}
	default:
		return nil, false
	}
	slices.Sort(keys)
	out := make([]any, len(keys))
	for i, k := range keys {
		out[i] = k
	}
	return out, true
}

// dropKeys removes keys at every depth of a map or list, descending through
// nested maps and lists. It builds new containers and never mutates value.
func dropKeys(value any, keys []string) (any, bool) {
	switch value.(type) {
	case map[string]any, []any:
		return dropKeysDeep(value, keys), true
	}
	return nil, false
}

func dropKeysDeep(value any, keys []string) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, child := range v {
			if !slices.Contains(keys, k) {
				out[k] = dropKeysDeep(child, keys)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = dropKeysDeep(child, keys)
		}
		return out
	}
	return value
}

// stableKey derives the StableFactKey. Any unknown or empty part suppresses
// the fact rather than emitting a colliding key.
func (r *runner) stableKey(spec collectorpack.IdentitySpec, item any) (string, bool) {
	if spec.Mode == collectorpack.IdentityStableID {
		fields, ok := r.evalMap(spec.Fields, item)
		if !ok {
			return "", false
		}
		return identity.StableID(spec.Namespace, fields), true
	}
	parts := make([]string, 0, len(spec.Parts))
	for _, part := range spec.Parts {
		value, ok := r.evalField(part, item)
		text, scalar := toString(value)
		if !ok || !scalar || text == "" {
			return "", false
		}
		parts = append(parts, text)
	}
	if spec.Mode == collectorpack.IdentitySHA256 {
		separator := spec.Separator
		if separator == "" {
			separator = "\x00"
		}
		sum := sha256.Sum256([]byte(strings.Join(parts, separator)))
		return hex.EncodeToString(sum[:]), true
	}
	return strings.Join(parts, spec.Separator), true
}
