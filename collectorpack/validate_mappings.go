// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/eshu-hq/eshu-sdk/collector"
	"github.com/eshu-hq/eshu-sdk/factschema"
)

var (
	kindRE      = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}(\.[a-z][a-z0-9_]{0,63}){0,3}$`)
	namespaceRE = regexp.MustCompile(`^[a-z][a-z0-9_.:-]{0,127}$`)
	fieldNameRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	confidences = []collector.SourceConfidence{
		collector.SourceConfidenceObserved, collector.SourceConfidenceReported,
		collector.SourceConfidenceInferred, collector.SourceConfidenceDerived,
	}
	argOps = []TransformOp{OpTrimPrefix, OpTrimSuffix, OpSplitFirst}
)

// maxTransformArg bounds a transform's literal argument.
const maxTransformArg = 64

func (v *validator) mappingsAll() error {
	ms := v.p.Mappings
	if len(ms) == 0 {
		return errors.New("mappings must not be empty")
	}
	if len(ms) > HardMaxMappings {
		return fmt.Errorf("mappings exceeds %d entries", HardMaxMappings)
	}
	used := map[string]bool{}
	seen := map[string]bool{}
	for i, m := range ms {
		if !identPattern.MatchString(m.ID) {
			return fmt.Errorf("mappings[%d].id %q must match %s", i, m.ID, identPattern)
		}
		if seen[m.ID] {
			return fmt.Errorf("duplicate mapping id %q", m.ID)
		}
		seen[m.ID] = true
		if err := v.mapping(m); err != nil {
			return fmt.Errorf("mapping %q: %w", m.ID, err)
		}
		used[m.Endpoint] = true
	}
	for _, ep := range v.p.Endpoints {
		if ep.Fanout != nil && ep.Fanout.FromEndpoint != "" {
			used[ep.Fanout.FromEndpoint] = true
		}
	}
	for _, ep := range v.p.Endpoints {
		if !used[ep.ID] && ep.LookupCache == nil && ep.ScopeCursor == nil {
			return fmt.Errorf("endpoint %q is unused: no mapping, fan-out, lookup_cache, or scope_cursor", ep.ID)
		}
	}
	return nil
}

func (v *validator) mapping(m Mapping) error {
	if _, ok := v.endpoints[m.Endpoint]; !ok {
		return fmt.Errorf("endpoint %q is not declared", m.Endpoint)
	}
	if _, ok := factschema.SchemaBytes(m.Kind); !ok || !kindRE.MatchString(m.Kind) {
		return fmt.Errorf("kind %q has no factschema payload schema", m.Kind)
	}
	if !semverRE.MatchString(m.SchemaVersion) {
		return fmt.Errorf("schema_version %q must be MAJOR.MINOR.PATCH", m.SchemaVersion)
	}
	if !slices.Contains(confidences, m.SourceConfidence) {
		return fmt.Errorf("source_confidence %q must be observed, reported, inferred, or derived", m.SourceConfidence)
	}
	if m.When != nil {
		if err := v.predicate(*m.When, 1); err != nil {
			return fmt.Errorf("when: %w", err)
		}
	}
	if err := v.identity(m.Identity); err != nil {
		return fmt.Errorf("identity: %w", err)
	}
	if m.SourceRefURI != nil {
		if err := v.field(*m.SourceRefURI, 1); err != nil {
			return fmt.Errorf("source_ref_uri: %w", err)
		}
	}
	if len(m.Fields) == 0 {
		return errors.New("fields must not be empty")
	}
	return v.fieldMap("fields", m.Fields, 1)
}

func (v *validator) fieldMap(where string, fields map[string]FieldSpec, depth int) error {
	if len(fields) > HardMaxFields {
		return fmt.Errorf("%s exceeds %d entries", where, HardMaxFields)
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if !fieldNameRE.MatchString(name) {
			return fmt.Errorf("%s name %q must match %s", where, name, fieldNameRE)
		}
		if collector.IsSensitiveKeyName(name) {
			return fmt.Errorf("%s name %q is sensitive-shaped and never share-safe", where, name)
		}
		if err := v.field(fields[name], depth); err != nil {
			return fmt.Errorf("%s.%s: %w", where, name, err)
		}
	}
	return nil
}

func (v *validator) identity(id IdentitySpec) error {
	if !id.Mode.Valid() {
		return fmt.Errorf("mode %q must be stable_id, sha256, or template", id.Mode)
	}
	if id.Namespace != "" && !namespaceRE.MatchString(id.Namespace) {
		return fmt.Errorf("namespace %q must match %s", id.Namespace, namespaceRE)
	}
	if len(id.Separator) > 8 {
		return errors.New("separator must be at most 8 bytes")
	}
	if id.Mode == IdentityStableID {
		if id.Namespace == "" || len(id.Fields) == 0 || len(id.Parts) > 0 || id.Separator != "" {
			return errors.New("mode stable_id needs namespace and fields, and takes no parts or separator")
		}
		return v.fieldMap("fields", id.Fields, 1)
	}
	if len(id.Parts) == 0 || len(id.Fields) > 0 {
		return fmt.Errorf("mode %s needs parts and takes no fields", id.Mode)
	}
	if len(id.Parts) > HardMaxFields {
		return fmt.Errorf("parts exceeds %d entries", HardMaxFields)
	}
	for i, part := range id.Parts {
		if err := v.field(part, 1); err != nil {
			return fmt.Errorf("parts[%d]: %w", i, err)
		}
	}
	return nil
}

func (v *validator) field(f FieldSpec, depth int) error {
	if depth > HardMaxPredicateDepth {
		return fmt.Errorf("field nesting exceeds %d levels", HardMaxPredicateDepth)
	}
	sources := 0
	for _, set := range []bool{
		f.Path != "", f.Literal != nil, f.Config != "", len(f.Coalesce) > 0, len(f.Concat) > 0, f.StableID != nil,
	} {
		if set {
			sources++
		}
	}
	if sources != 1 {
		return errors.New("needs exactly one of path, literal, config, coalesce, concat, or stable_id")
	}
	if err := errors.Join(checkScalar("literal", f.Literal), checkScalar("default", f.Default)); err != nil {
		return err
	}
	switch {
	case f.Path != "":
		if err := checkPathField("path", f.Path, true); err != nil {
			return err
		}
	case f.Config != "":
		if !identPattern.MatchString(f.Config) {
			return fmt.Errorf("config %q must match %s", f.Config, identPattern)
		}
	case f.StableID != nil:
		if !namespaceRE.MatchString(f.StableID.Namespace) || len(f.StableID.Fields) == 0 {
			return errors.New("stable_id needs a namespace and fields")
		}
		if err := v.fieldMap("stable_id.fields", f.StableID.Fields, depth+1); err != nil {
			return err
		}
	}
	for _, list := range [][]FieldSpec{f.Coalesce, f.Concat} {
		if len(list) > HardMaxFields {
			return fmt.Errorf("coalesce or concat exceeds %d entries", HardMaxFields)
		}
		for _, child := range list {
			if err := v.field(child, depth+1); err != nil {
				return err
			}
		}
	}
	return v.transforms(f.Transforms)
}

func checkScalar(what string, value any) error {
	switch value := value.(type) {
	case nil, bool, int, int64, float64:
		return nil
	case string:
		if len(value) > HardMaxTextLength {
			return fmt.Errorf("%s exceeds %d bytes", what, HardMaxTextLength)
		}
		return nil
	}
	return fmt.Errorf("%s must be a string, number, or boolean", what)
}

func (v *validator) transforms(chain []Transform) error {
	if len(chain) > HardMaxTransformChain {
		return fmt.Errorf("transforms exceeds %d steps", HardMaxTransformChain)
	}
	for i, t := range chain {
		if err := v.transform(t); err != nil {
			return fmt.Errorf("transforms[%d] %s: %w", i, t.Op, err)
		}
	}
	return nil
}

func (v *validator) transform(t Transform) error {
	if !t.Op.Valid() {
		return errors.New("is not a closed transform operator")
	}
	wantArg := slices.Contains(argOps, t.Op)
	if (t.Arg != "") != wantArg {
		if wantArg {
			return errors.New("requires arg")
		}
		return errors.New("takes no arg")
	}
	if len(t.Arg) > maxTransformArg {
		return fmt.Errorf("arg exceeds %d bytes", maxTransformArg)
	}
	if (t.Namespace != "") != (t.Op == OpStableID) {
		return errors.New("namespace is required for stable_id and invalid elsewhere")
	}
	if t.Namespace != "" && !namespaceRE.MatchString(t.Namespace) {
		return fmt.Errorf("namespace %q must match %s", t.Namespace, namespaceRE)
	}
	if (len(t.Keys) > 0) != (t.Op == OpDropKeys) {
		return errors.New("keys is required for drop_keys and invalid elsewhere")
	}
	if len(t.Keys) > HardMaxFields {
		return fmt.Errorf("keys exceeds %d entries", HardMaxFields)
	}
	for _, key := range t.Keys {
		if key == "" || len(key) > maxTransformArg {
			return errors.New("keys entries must be 1 to 64 bytes")
		}
	}
	if (t.Cache != "") != (t.Op == OpLookup) {
		return errors.New("cache is required for lookup and invalid elsewhere")
	}
	if t.Cache != "" && !v.caches[t.Cache] {
		return fmt.Errorf("cache %q is not a declared lookup_cache", t.Cache)
	}
	return nil
}

func (v *validator) predicate(p Predicate, depth int) error {
	if depth > HardMaxPredicateDepth {
		return fmt.Errorf("predicate nesting exceeds %d levels", HardMaxPredicateDepth)
	}
	if !p.Op.Valid() {
		return fmt.Errorf("op %q is not a closed predicate operator", p.Op)
	}
	hasLeft, hasRight, hasValues, hasOf := p.Left != nil, p.Right != nil, len(p.Values) > 0, len(p.Of) > 0
	var want [4]bool
	switch p.Op {
	case PredEquals, PredNotEquals:
		want = [4]bool{true, true, false, false}
	case PredIn:
		want = [4]bool{true, false, true, false}
	case PredExists, PredNotExists, PredIsTrue, PredIsFalse:
		want = [4]bool{true, false, false, false}
	case PredAllOf, PredAnyOf, PredNot:
		want = [4]bool{false, false, false, true}
	}
	if [4]bool{hasLeft, hasRight, hasValues, hasOf} != want {
		return fmt.Errorf("op %s has the wrong operands (left, right, values, of)", p.Op)
	}
	if p.Op == PredNot && len(p.Of) != 1 {
		return errors.New("op not takes exactly one predicate in of")
	}
	if len(p.Of) > HardMaxFields || len(p.Values) > HardMaxFields {
		return fmt.Errorf("predicate operands exceed %d entries", HardMaxFields)
	}
	for _, side := range []*FieldSpec{p.Left, p.Right} {
		if side != nil {
			if err := v.field(*side, depth+1); err != nil {
				return err
			}
		}
	}
	for _, child := range p.Of {
		if err := v.predicate(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}
