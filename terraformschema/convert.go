// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"maps"
	"slices"
	"sort"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

// nestedIdentityBlocks are nested blocks whose attributes count as top-level
// identity candidates (the Kubernetes provider's metadata block).
var nestedIdentityBlocks = []string{"metadata"}

func convertBlock(b bundle.Block, nestingMode string) BlockSchema {
	out := BlockSchema{NestingMode: nestingMode}
	if len(b.Attributes) > 0 {
		out.Attributes = make(map[string]AttributeSchema, len(b.Attributes))
		for name, a := range b.Attributes {
			attr := convertAttribute(a)
			out.Attributes[name] = attr
			out.ContainsSensitive = out.ContainsSensitive || attr.Sensitive || attr.ContainsSensitive
			out.ContainsWriteOnly = out.ContainsWriteOnly || attr.WriteOnly || attr.ContainsWriteOnly
		}
	}
	if len(b.BlockTypes) > 0 {
		out.BlockTypes = make(map[string]BlockTypeSchema, len(b.BlockTypes))
		for name, bt := range b.BlockTypes {
			child := convertBlock(bt.Block, bt.NestingMode)
			out.BlockTypes[name] = BlockTypeSchema{NestingMode: bt.NestingMode, Block: child}
			out.ContainsSensitive = out.ContainsSensitive || child.ContainsSensitive
			out.ContainsWriteOnly = out.ContainsWriteOnly || child.ContainsWriteOnly
		}
	}
	return out
}

func convertAttribute(a bundle.Attribute) AttributeSchema {
	out := AttributeSchema{Type: a.Type, Sensitive: a.Sensitive, WriteOnly: a.WriteOnly}
	if a.NestedType != nil {
		nt := &NestedTypeSchema{NestingMode: a.NestedType.NestingMode}
		if len(a.NestedType.Attributes) > 0 {
			nt.Attributes = make(map[string]AttributeSchema, len(a.NestedType.Attributes))
			for name, child := range a.NestedType.Attributes {
				c := convertAttribute(child)
				nt.Attributes[name] = c
				out.ContainsSensitive = out.ContainsSensitive || c.Sensitive || c.ContainsSensitive
				out.ContainsWriteOnly = out.ContainsWriteOnly || c.WriteOnly || c.ContainsWriteOnly
			}
		}
		out.NestedType = nt
	}
	return out
}

// identityAttributes returns the block's top-level attributes plus those of
// the nested identity blocks; top-level names win on collision.
func identityAttributes(b BlockSchema) map[string]AttributeSchema {
	attrs := make(map[string]AttributeSchema, len(b.Attributes))
	for name, a := range b.Attributes {
		attrs[name] = copyAttribute(a)
	}
	for _, nested := range nestedIdentityBlocks {
		bt, ok := b.BlockTypes[nested]
		if !ok {
			continue
		}
		for name, a := range bt.Block.Attributes {
			if _, exists := attrs[name]; !exists {
				attrs[name] = copyAttribute(a)
			}
		}
	}
	return attrs
}

// redactionPaths returns the sorted dotted paths of sensitive and write-only
// attributes in b.
func redactionPaths(b BlockSchema) (sensitive, writeOnly []string) {
	collectBlockPaths(b, "", &sensitive, &writeOnly)
	sort.Strings(sensitive)
	sort.Strings(writeOnly)
	return sensitive, writeOnly
}

func collectBlockPaths(b BlockSchema, prefix string, sensitive, writeOnly *[]string) {
	for name, a := range b.Attributes {
		collectAttributePaths(a, prefix+name, sensitive, writeOnly)
	}
	for name, bt := range b.BlockTypes {
		collectBlockPaths(bt.Block, prefix+name+".", sensitive, writeOnly)
	}
}

func collectAttributePaths(a AttributeSchema, path string, sensitive, writeOnly *[]string) {
	if a.Sensitive {
		*sensitive = append(*sensitive, path)
	}
	if a.WriteOnly {
		*writeOnly = append(*writeOnly, path)
	}
	if a.NestedType != nil {
		for name, child := range a.NestedType.Attributes {
			collectAttributePaths(child, path+"."+name, sensitive, writeOnly)
		}
	}
}

// copyBlock deep-copies b, including type expressions.
func copyBlock(b BlockSchema) BlockSchema {
	out := b
	if b.Attributes != nil {
		out.Attributes = make(map[string]AttributeSchema, len(b.Attributes))
		for name, a := range b.Attributes {
			out.Attributes[name] = copyAttribute(a)
		}
	}
	if b.BlockTypes != nil {
		out.BlockTypes = make(map[string]BlockTypeSchema, len(b.BlockTypes))
		for name, bt := range b.BlockTypes {
			out.BlockTypes[name] = BlockTypeSchema{NestingMode: bt.NestingMode, Block: copyBlock(bt.Block)}
		}
	}
	return out
}

func copyAttribute(a AttributeSchema) AttributeSchema {
	out := a
	out.Type = copyType(a.Type)
	if a.NestedType != nil {
		nt := &NestedTypeSchema{NestingMode: a.NestedType.NestingMode}
		if a.NestedType.Attributes != nil {
			nt.Attributes = make(map[string]AttributeSchema, len(a.NestedType.Attributes))
			for name, child := range a.NestedType.Attributes {
				nt.Attributes[name] = copyAttribute(child)
			}
		}
		out.NestedType = nt
	}
	return out
}

// copyType deep-copies a decoded JSON type expression.
func copyType(t any) any {
	switch v := t.(type) {
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = copyType(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = copyType(e)
		}
		return out
	default:
		return v
	}
}

// copyAttributeMap returns a non-nil deep copy of attrs.
func copyAttributeMap(attrs map[string]AttributeSchema) map[string]AttributeSchema {
	out := make(map[string]AttributeSchema, len(attrs))
	for name, a := range attrs {
		out[name] = copyAttribute(a)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
