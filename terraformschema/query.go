// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"slices"
	"strconv"
	"strings"
)

// HasProvider reports whether providerSource resolves to a bundled provider.
// Malformed, ambiguous and empty sources report false.
func (r *Registry) HasProvider(providerSource string) bool {
	if strings.TrimSpace(providerSource) == "" {
		return false
	}
	pb, _, err := r.lookupProvider(providerSource)
	return err == nil && pb != nil
}

// HasResourceType reports whether Resolve finds a schema for resourceType
// under the same source and major rules.
func (r *Registry) HasResourceType(providerSource string, majorVersion int, resourceType string) bool {
	m, err := r.lookup(providerSource, majorVersion, KindResource, resourceType)
	return err == nil && m.mode != ResolutionNotFound
}

// HasAttribute reports whether attrPath names an attribute or nested block of
// the resolved resource schema. attrPath is dotted: attribute, block and
// nested-attribute names, where a numeric segment after a list or set and any
// key segment after a map are skipped, and segments past a collection,
// object or dynamic attribute address its value. Segments past a primitive
// attribute never match.
func (r *Registry) HasAttribute(providerSource string, majorVersion int, resourceType string, attrPath string) bool {
	m, err := r.lookup(providerSource, majorVersion, KindResource, resourceType)
	if err != nil || m.mode == ResolutionNotFound {
		return false
	}
	found, _ := walkPath(m.block, attrPath)
	return found
}

// IsSensitiveAttribute reports whether the value at attrPath (see
// HasAttribute) must be redacted: true when the attribute, any attribute on
// the way to it, or anything nested inside it is sensitive or write-only.
// Unknown paths report false.
func (r *Registry) IsSensitiveAttribute(providerSource string, majorVersion int, resourceType string, attrPath string) bool {
	m, err := r.lookup(providerSource, majorVersion, KindResource, resourceType)
	if err != nil || m.mode == ResolutionNotFound {
		return false
	}
	found, redacted := walkPath(m.block, attrPath)
	return found && redacted
}

// ProviderMajors returns the bundled majors of providerSource, ascending, or
// nil when it is not bundled or does not parse.
func (r *Registry) ProviderMajors(providerSource string) []int {
	if strings.TrimSpace(providerSource) == "" {
		return nil
	}
	pb, _, err := r.lookupProvider(providerSource)
	if err != nil || pb == nil {
		return nil
	}
	return slices.Clone(pb.majors)
}

// Sources returns every bundled canonical provider source, sorted.
func (r *Registry) Sources() []string { return slices.Clone(r.sources) }

// ResourceTypes returns every resource type in any bundle, sorted and unique.
func (r *Registry) ResourceTypes() []string { return slices.Clone(r.resourceTypes) }

// walkPath follows attrPath through b. redacted is true when any attribute
// passed or reached is sensitive or write-only, or when the reached attribute
// or block contains one.
func walkPath(b BlockSchema, attrPath string) (found, redacted bool) {
	segs := strings.Split(strings.TrimSpace(attrPath), ".")
	block := &b
	var nested map[string]AttributeSchema // non-nil inside a nested type
	collection := ""                      // nesting mode just entered
	containerRedacted := false            // the entered container holds a secret
	for i := 0; i < len(segs); i++ {
		seg := segs[i]
		if seg == "" {
			return false, false
		}
		var attr AttributeSchema
		var ok bool
		if nested != nil {
			attr, ok = nested[seg]
		} else {
			attr, ok = block.Attributes[seg]
		}
		if !ok && nested == nil {
			if bt, isBlock := block.BlockTypes[seg]; isBlock {
				block, collection = &bt.Block, bt.NestingMode
				containerRedacted = bt.Block.ContainsSensitive || bt.Block.ContainsWriteOnly
				if i == len(segs)-1 {
					return true, redacted || bt.Block.ContainsSensitive || bt.Block.ContainsWriteOnly
				}
				continue
			}
		}
		if !ok {
			if skipsIndex(collection, seg) {
				collection = ""
				if i == len(segs)-1 {
					return true, redacted || containerRedacted
				}
				continue
			}
			return false, false
		}
		redacted = redacted || attr.Sensitive || attr.WriteOnly
		if i == len(segs)-1 {
			return true, redacted || attr.ContainsSensitive || attr.ContainsWriteOnly
		}
		if attr.NestedType != nil {
			nested, collection = attr.NestedType.Attributes, attr.NestedType.NestingMode
			containerRedacted = attr.ContainsSensitive || attr.ContainsWriteOnly
			if nested == nil {
				nested = map[string]AttributeSchema{}
			}
			continue
		}
		// Remaining segments address the attribute's value.
		if typeName, primitive := attr.Type.(string); primitive && typeName != "dynamic" {
			return false, false
		}
		return true, redacted
	}
	return false, false
}

// skipsIndex reports whether seg is an element index or key of a collection
// with the given nesting mode.
func skipsIndex(nestingMode, seg string) bool {
	switch nestingMode {
	case "list", "set":
		_, err := strconv.Atoi(seg)
		return err == nil
	case "map":
		return true
	default:
		return false
	}
}
