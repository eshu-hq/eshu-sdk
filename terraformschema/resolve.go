// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"reflect"
	"slices"
	"strings"
)

// match is an internal lookup result. block is shared registry state and must
// never be mutated or handed to a caller without copyBlock.
type match struct {
	mode        ResolutionMode
	reason      NotFoundReason
	source      string
	aliasedFrom string
	majors      []int
	versions    []string
	block       BlockSchema
	identity    []string // precomputed for union results
}

type unionKey struct {
	source   string
	kind     Kind
	typeName string
}

type unionResult struct {
	majors   []int
	versions []string
	block    BlockSchema
	identity []string
}

// Resolve is ResolveEntity for KindResource.
func (r *Registry) Resolve(providerSource string, majorVersion int, resourceType string) (ResolvedSchema, error) {
	return r.ResolveEntity(providerSource, majorVersion, KindResource, resourceType)
}

// ResolveEntity looks up one resource or data-source schema.
//
// A negative majorVersion is ErrInvalidMajorVersion and an unknown kind is
// ErrInvalidKind. A malformed providerSource is ErrInvalidProviderSource, and
// a bare type shared by several bundled non-hashicorp namespaces is
// ErrAmbiguousProviderSource. Every other outcome returns a nil error:
//
//   - A named provider with no bundle is ResolutionNotFound with
//     NotFoundProviderNotBundled.
//   - A positive majorVersion that is bundled is looked up in that major only:
//     ResolutionExact when present, otherwise ResolutionNotFound with
//     NotFoundTypeAbsentInRequestedMajor. Sibling majors are never borrowed.
//   - majorVersion 0, or a positive major that is not bundled, is
//     ResolutionUnionFallback over every bundled major holding the type.
//   - An empty providerSource scans bundled providers in sorted canonical
//     order and returns the union of the first provider holding the type.
//
// No bundled major holding the type is ResolutionNotFound with
// NotFoundTypeNotInProvider.
func (r *Registry) ResolveEntity(providerSource string, majorVersion int, kind Kind, typeName string) (ResolvedSchema, error) {
	m, err := r.lookup(providerSource, majorVersion, kind, typeName)
	if err != nil {
		return ResolvedSchema{}, err
	}
	out := ResolvedSchema{
		Mode:           m.mode,
		Reason:         m.reason,
		ProviderSource: m.source,
		AliasedFrom:    m.aliasedFrom,
		Kind:           kind,
		TypeName:       strings.TrimSpace(typeName),
		RequestedMajor: majorVersion,
	}
	if m.mode == ResolutionNotFound {
		return out, nil
	}
	out.MatchedMajors = slices.Clone(m.majors)
	out.MatchedVersions = slices.Clone(m.versions)
	out.Block = copyBlock(m.block)
	out.Attributes = identityAttributes(out.Block)
	out.SensitivePaths, out.WriteOnlyPaths = redactionPaths(out.Block)
	if m.mode == ResolutionExact {
		out.IdentityKeys = InferIdentityKeys(out.Attributes)
	} else {
		out.IdentityKeys = slices.Clone(m.identity)
	}
	return out, nil
}

func (r *Registry) lookup(providerSource string, majorVersion int, kind Kind, typeName string) (match, error) {
	if majorVersion < 0 {
		return match{}, ErrInvalidMajorVersion
	}
	if !kind.valid() {
		return match{}, ErrInvalidKind
	}
	typeName = strings.TrimSpace(typeName)
	if strings.TrimSpace(providerSource) == "" {
		for _, source := range r.sources {
			if m, ok := r.union(r.providers[source], kind, typeName); ok {
				return m, nil
			}
		}
		return match{mode: ResolutionNotFound, reason: NotFoundTypeNotInProvider}, nil
	}
	pb, parsed, err := r.lookupProvider(providerSource)
	if err != nil {
		return match{}, err
	}
	base := match{source: parsed.source.Canonical(), aliasedFrom: parsed.aliasedFrom}
	if pb == nil {
		base.mode, base.reason = ResolutionNotFound, NotFoundProviderNotBundled
		return base, nil
	}
	if b, bundled := pb.byMajor[majorVersion]; bundled && majorVersion > 0 {
		block, ok := b.schemas(kind)[typeName]
		if !ok {
			base.mode, base.reason = ResolutionNotFound, NotFoundTypeAbsentInRequestedMajor
			return base, nil
		}
		base.mode = ResolutionExact
		base.majors, base.versions, base.block = []int{b.major}, []string{b.version}, block
		return base, nil
	}
	m, ok := r.union(pb, kind, typeName)
	if !ok {
		base.mode, base.reason = ResolutionNotFound, NotFoundTypeNotInProvider
		return base, nil
	}
	m.aliasedFrom = parsed.aliasedFrom
	return m, nil
}

// union merges every bundled major of pb holding (kind, typeName), caching
// the immutable result. ok is false when no major holds the type.
func (r *Registry) union(pb *providerBundles, kind Kind, typeName string) (match, bool) {
	key := unionKey{source: pb.source, kind: kind, typeName: typeName}
	if cached, hit := r.unionCache.Load(key); hit {
		u := cached.(*unionResult)
		return unionMatch(pb.source, u), true
	}
	var majors []int
	var versions []string
	var blocks []BlockSchema
	for _, major := range pb.majors {
		b := pb.byMajor[major]
		if block, ok := b.schemas(kind)[typeName]; ok {
			majors = append(majors, major)
			versions = append(versions, b.version)
			blocks = append(blocks, block)
		}
	}
	if len(blocks) == 0 {
		return match{}, false
	}
	top := len(blocks) - 1
	merged := copyBlock(blocks[top])
	identity := InferIdentityKeys(identityAttributes(blocks[top]))
	for i := top - 1; i >= 0; i-- {
		mergeBlock(&merged, blocks[i])
		identity = mergeIdentityKeys(identity, InferIdentityKeys(identityAttributes(blocks[i])))
	}
	// A key safe in an older major is dropped when any major redacts it.
	mergedAttrs := identityAttributes(merged)
	identity = slices.DeleteFunc(identity, func(k string) bool { return mergedAttrs[k].redacted() })
	u := &unionResult{majors: majors, versions: versions, block: merged, identity: identity}
	actual, _ := r.unionCache.LoadOrStore(key, u)
	return unionMatch(pb.source, actual.(*unionResult)), true
}

func unionMatch(source string, u *unionResult) match {
	return match{
		mode:     ResolutionUnionFallback,
		source:   source,
		majors:   u.majors,
		versions: u.versions,
		block:    u.block,
		identity: u.identity,
	}
}

// mergeBlock folds a lower major's block into dst (owned by the caller):
// missing attributes and block types are added, redaction flags are OR-ed,
// and the higher major's types and nesting modes are kept.
func mergeBlock(dst *BlockSchema, src BlockSchema) {
	dst.ContainsSensitive = dst.ContainsSensitive || src.ContainsSensitive
	dst.ContainsWriteOnly = dst.ContainsWriteOnly || src.ContainsWriteOnly
	if len(src.Attributes) > 0 && dst.Attributes == nil {
		dst.Attributes = make(map[string]AttributeSchema, len(src.Attributes))
	}
	for name, a := range src.Attributes {
		if existing, ok := dst.Attributes[name]; ok {
			dst.Attributes[name] = mergeAttribute(existing, a)
		} else {
			dst.Attributes[name] = copyAttribute(a)
		}
	}
	if len(src.BlockTypes) > 0 && dst.BlockTypes == nil {
		dst.BlockTypes = make(map[string]BlockTypeSchema, len(src.BlockTypes))
	}
	for name, bt := range src.BlockTypes {
		existing, ok := dst.BlockTypes[name]
		if !ok {
			dst.BlockTypes[name] = BlockTypeSchema{NestingMode: bt.NestingMode, Block: copyBlock(bt.Block)}
			continue
		}
		mergeBlock(&existing.Block, bt.Block)
		dst.BlockTypes[name] = existing
	}
}

func mergeAttribute(hi, lo AttributeSchema) AttributeSchema {
	hi.Sensitive = hi.Sensitive || lo.Sensitive
	hi.WriteOnly = hi.WriteOnly || lo.WriteOnly
	hi.ContainsSensitive = hi.ContainsSensitive || lo.ContainsSensitive
	hi.ContainsWriteOnly = hi.ContainsWriteOnly || lo.ContainsWriteOnly
	if !reflect.DeepEqual(hi.Type, lo.Type) || (hi.NestedType == nil) != (lo.NestedType == nil) {
		hi.TypeConflict = true
	}
	if hi.NestedType != nil && lo.NestedType != nil {
		if hi.NestedType.NestingMode != lo.NestedType.NestingMode {
			hi.TypeConflict = true
		}
		if len(lo.NestedType.Attributes) > 0 && hi.NestedType.Attributes == nil {
			hi.NestedType.Attributes = make(map[string]AttributeSchema, len(lo.NestedType.Attributes))
		}
		for name, child := range lo.NestedType.Attributes {
			if existing, ok := hi.NestedType.Attributes[name]; ok {
				hi.NestedType.Attributes[name] = mergeAttribute(existing, child)
			} else {
				hi.NestedType.Attributes[name] = copyAttribute(child)
			}
		}
	}
	return hi
}
