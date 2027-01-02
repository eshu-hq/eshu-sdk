// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"maps"
	"slices"
)

// clone returns a deep copy of p. Nil maps and slices stay nil and empty
// ones stay empty, so the copy marshals (and digests) identically.
func (p Pack) clone() Pack {
	out := p
	out.Connection.AllowedHosts = slices.Clone(p.Connection.AllowedHosts)
	out.Connection.DefaultHeaders = maps.Clone(p.Connection.DefaultHeaders)
	out.Auth.Headers = maps.Clone(p.Auth.Headers)
	out.Auth.TenantHeader = clonePtr(p.Auth.TenantHeader)
	out.Endpoints = cloneSlice(p.Endpoints, cloneEndpoint)
	out.Mappings = cloneSlice(p.Mappings, cloneMapping)
	return out
}

func cloneEndpoint(ep Endpoint) Endpoint {
	ep.Envelope = clonePtr(ep.Envelope)
	ep.Query = cloneSlice(ep.Query, func(q QueryParam) QueryParam {
		q.Values = slices.Clone(q.Values)
		return q
	})
	ep.Body = cloneValue(ep.Body)
	ep.Pagination = clonePtr(ep.Pagination)
	ep.Unwind = cloneSlice(ep.Unwind, func(u UnwindStep) UnwindStep {
		u.CarryKeys = maps.Clone(u.CarryKeys)
		return u
	})
	ep.ScopeCursor = clonePtr(ep.ScopeCursor)
	ep.LookupCache = clonePtr(ep.LookupCache)
	if ep.Fanout != nil {
		fo := *ep.Fanout
		fo.DeadlineRatio = clonePtr(fo.DeadlineRatio)
		ep.Fanout = &fo
	}
	ep.Degrade = slices.Clone(ep.Degrade)
	return ep
}

func cloneMapping(m Mapping) Mapping {
	if m.When != nil {
		when := clonePredicate(*m.When)
		m.When = &when
	}
	m.Identity.Fields = cloneMap(m.Identity.Fields, cloneField)
	m.Identity.Parts = cloneSlice(m.Identity.Parts, cloneField)
	m.SourceRefURI = cloneFieldPtr(m.SourceRefURI)
	m.Fields = cloneMap(m.Fields, cloneField)
	return m
}

func clonePredicate(p Predicate) Predicate {
	p.Left = cloneFieldPtr(p.Left)
	p.Right = cloneFieldPtr(p.Right)
	p.Values = slices.Clone(p.Values)
	p.Of = cloneSlice(p.Of, clonePredicate)
	return p
}

func cloneField(f FieldSpec) FieldSpec {
	f.Literal = cloneValue(f.Literal)
	f.Default = cloneValue(f.Default)
	f.Coalesce = cloneSlice(f.Coalesce, cloneField)
	f.Concat = cloneSlice(f.Concat, cloneField)
	if f.StableID != nil {
		ref := *f.StableID
		ref.Fields = cloneMap(ref.Fields, cloneField)
		f.StableID = &ref
	}
	f.Transforms = cloneSlice(f.Transforms, func(t Transform) Transform {
		t.Keys = slices.Clone(t.Keys)
		return t
	})
	return f
}

func cloneFieldPtr(f *FieldSpec) *FieldSpec {
	if f == nil {
		return nil
	}
	out := cloneField(*f)
	return &out
}

// cloneValue deep-copies a decoded YAML or JSON value (body templates,
// literals, and defaults). Scalars are immutable and returned as is.
func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return cloneMap(t, cloneValue)
	case []any:
		return cloneSlice(t, cloneValue)
	case []string:
		return slices.Clone(t)
	case map[string]string:
		return maps.Clone(t)
	}
	return v
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	out := *p
	return &out
}

func cloneSlice[T any](s []T, f func(T) T) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

func cloneMap[V any](m map[string]V, f func(V) V) map[string]V {
	if m == nil {
		return nil
	}
	out := make(map[string]V, len(m))
	for k, v := range m {
		out[k] = f(v)
	}
	return out
}
