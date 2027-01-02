// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
)

// schemaValidator is a deliberately small JSON Schema (Draft 2020-12) checker
// covering exactly the keywords collector-pack.v1.schema.json uses. The module
// takes no schema-library dependency. A keyword the checker does not know
// fails compilation, so a schema edit cannot silently add an unchecked rule.
type schemaValidator struct {
	root     map[string]any
	patterns map[string]*regexp.Regexp
}

var knownKeywords = map[string]bool{
	"$schema": true, "$id": true, "$ref": true, "$defs": true, "title": true, "description": true,
	"type": true, "const": true, "enum": true, "properties": true, "required": true,
	"additionalProperties": true, "propertyNames": true, "minProperties": true, "maxProperties": true,
	"items": true, "minItems": true, "maxItems": true, "minLength": true, "maxLength": true,
	"pattern": true, "minimum": true, "exclusiveMinimum": true, "maximum": true, "oneOf": true, "anyOf": true,
}

// decodeJSONNumber decodes one JSON value with json.Number preserved.
func decodeJSONNumber(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func compileSchema(raw []byte) (*schemaValidator, error) {
	decoded, err := decodeJSONNumber(raw)
	if err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	root, ok := decoded.(map[string]any)
	if !ok {
		return nil, errors.New("schema root must be an object")
	}
	v := &schemaValidator{root: root, patterns: map[string]*regexp.Regexp{}}
	if err := v.compile(root, "#"); err != nil {
		return nil, err
	}
	return v, nil
}

func (v *schemaValidator) compile(node any, path string) error {
	switch typed := node.(type) {
	case map[string]any:
		parentIsMap := strings.HasSuffix(path, "/properties") || strings.HasSuffix(path, "/$defs")
		for _, key := range sortedKeys(typed) {
			child := typed[key]
			if !parentIsMap && !knownKeywords[key] {
				return fmt.Errorf("%s: unknown schema keyword %q", path, key)
			}
			if !parentIsMap && key == "pattern" {
				p, ok := child.(string)
				if !ok {
					return fmt.Errorf("%s: pattern must be a string", path)
				}
				re, err := regexp.Compile(p)
				if err != nil {
					return fmt.Errorf("%s: pattern: %w", path, err)
				}
				v.patterns[p] = re
			}
			if !parentIsMap && key == "$ref" {
				ref, _ := child.(string)
				if _, err := v.resolve(ref); err != nil {
					return fmt.Errorf("%s: %w", path, err)
				}
			}
			if err := v.compile(child, path+"/"+key); err != nil {
				return err
			}
		}
	case []any:
		for i, child := range typed {
			if err := v.compile(child, fmt.Sprintf("%s/%d", path, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// validate returns every violation of value against the root schema, sorted.
func (v *schemaValidator) validate(value any) []string {
	errs := v.check(v.root, value, "$")
	sort.Strings(errs)
	return errs
}

func (v *schemaValidator) check(node map[string]any, value any, path string) []string {
	var errs []string
	if ref, ok := node["$ref"].(string); ok {
		// Draft 2020-12 applies $ref alongside its sibling keywords.
		target, _ := v.resolve(ref)
		errs = v.check(target, value, path)
	}
	fail := func(format string, args ...any) { errs = append(errs, path+": "+fmt.Sprintf(format, args...)) }
	if want, ok := node["type"]; ok && !typeMatches(want, value) {
		fail("type %v does not match %T", want, value)
		return errs
	}
	if c, ok := node["const"]; ok && fmt.Sprint(c) != fmt.Sprint(value) {
		fail("const %v != %v", c, value)
	}
	if e, ok := node["enum"].([]any); ok && !enumHas(e, value) {
		fail("value %v not in enum", value)
	}
	switch typed := value.(type) {
	case map[string]any:
		errs = append(errs, v.checkObject(node, typed, path)...)
	case []any:
		errs = append(errs, v.checkArray(node, typed, path)...)
	case string:
		errs = append(errs, v.checkString(node, typed, path)...)
	case json.Number:
		errs = append(errs, checkNumber(node, typed, path)...)
	}
	return append(errs, v.checkCombinators(node, value, path)...)
}

func (v *schemaValidator) checkObject(node map[string]any, obj map[string]any, path string) []string {
	var errs []string
	props, _ := node["properties"].(map[string]any)
	if req, ok := node["required"].([]any); ok {
		for _, name := range req {
			if _, present := obj[fmt.Sprint(name)]; !present {
				errs = append(errs, fmt.Sprintf("%s: missing required %q", path, name))
			}
		}
	}
	if n, ok := intKeyword(node, "minProperties"); ok && len(obj) < n {
		errs = append(errs, fmt.Sprintf("%s: fewer than %d properties", path, n))
	}
	if n, ok := intKeyword(node, "maxProperties"); ok && len(obj) > n {
		errs = append(errs, fmt.Sprintf("%s: more than %d properties", path, n))
	}
	for _, key := range sortedKeys(obj) {
		child := obj[key]
		if names, ok := node["propertyNames"].(map[string]any); ok {
			errs = append(errs, v.check(names, key, path+"{"+key+"}")...)
		}
		if sub, ok := props[key].(map[string]any); ok {
			errs = append(errs, v.check(sub, child, path+"."+key)...)
			continue
		}
		switch extra := node["additionalProperties"].(type) {
		case bool:
			if !extra {
				errs = append(errs, fmt.Sprintf("%s: unknown field %q", path, key))
			}
		case map[string]any:
			errs = append(errs, v.check(extra, child, path+"."+key)...)
		}
	}
	return errs
}

func (v *schemaValidator) checkArray(node map[string]any, arr []any, path string) []string {
	var errs []string
	if n, ok := intKeyword(node, "minItems"); ok && len(arr) < n {
		errs = append(errs, fmt.Sprintf("%s: fewer than %d items", path, n))
	}
	if n, ok := intKeyword(node, "maxItems"); ok && len(arr) > n {
		errs = append(errs, fmt.Sprintf("%s: more than %d items", path, n))
	}
	if items, ok := node["items"].(map[string]any); ok {
		for i, item := range arr {
			errs = append(errs, v.check(items, item, fmt.Sprintf("%s[%d]", path, i))...)
		}
	}
	return errs
}

func (v *schemaValidator) checkString(node map[string]any, s, path string) []string {
	var errs []string
	if n, ok := intKeyword(node, "minLength"); ok && len([]rune(s)) < n {
		errs = append(errs, fmt.Sprintf("%s: shorter than %d", path, n))
	}
	if n, ok := intKeyword(node, "maxLength"); ok && len([]rune(s)) > n {
		errs = append(errs, fmt.Sprintf("%s: longer than %d", path, n))
	}
	if p, ok := node["pattern"].(string); ok && !v.patterns[p].MatchString(s) {
		errs = append(errs, fmt.Sprintf("%s: value does not match %s", path, p))
	}
	return errs
}

func checkNumber(node map[string]any, n json.Number, path string) []string {
	var errs []string
	value, ok := new(big.Float).SetString(n.String())
	if !ok {
		return []string{fmt.Sprintf("%s: %s is not a number", path, n)}
	}
	if limit, ok := bigKeyword(node, "minimum"); ok && value.Cmp(limit) < 0 {
		errs = append(errs, fmt.Sprintf("%s: %s below minimum %v", path, n, node["minimum"]))
	}
	if limit, ok := bigKeyword(node, "exclusiveMinimum"); ok && value.Cmp(limit) <= 0 {
		errs = append(errs, fmt.Sprintf("%s: %s not above exclusiveMinimum %v", path, n, node["exclusiveMinimum"]))
	}
	if limit, ok := bigKeyword(node, "maximum"); ok && value.Cmp(limit) > 0 {
		errs = append(errs, fmt.Sprintf("%s: %s above maximum %v", path, n, node["maximum"]))
	}
	return errs
}

func (v *schemaValidator) checkCombinators(node map[string]any, value any, path string) []string {
	var errs []string
	if branches, ok := node["oneOf"].([]any); ok {
		matches := 0
		for _, branch := range branches {
			if b, ok := branch.(map[string]any); ok && len(v.check(b, value, path)) == 0 {
				matches++
			}
		}
		if matches != 1 {
			errs = append(errs, fmt.Sprintf("%s: matched %d oneOf branches, want exactly 1", path, matches))
		}
	}
	if branches, ok := node["anyOf"].([]any); ok {
		matched := false
		for _, branch := range branches {
			if b, ok := branch.(map[string]any); ok && len(v.check(b, value, path)) == 0 {
				matched = true
			}
		}
		if !matched {
			errs = append(errs, fmt.Sprintf("%s: matched no anyOf branch", path))
		}
	}
	return errs
}

func (v *schemaValidator) resolve(ref string) (map[string]any, error) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf("unsupported $ref %q", ref)
	}
	node := any(v.root)
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("unresolvable $ref %q", ref)
		}
		node = m[part]
	}
	out, ok := node.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unresolvable $ref %q", ref)
	}
	return out, nil
}

func typeMatches(want any, value any) bool {
	var names []string
	switch typed := want.(type) {
	case string:
		names = append(names, typed)
	case []any:
		for _, n := range typed {
			names = append(names, fmt.Sprint(n))
		}
	}
	for _, name := range names {
		if typeNameMatches(name, value) {
			return true
		}
	}
	return false
}

func typeNameMatches(name string, value any) bool {
	switch name {
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "null":
		return value == nil
	case "number":
		_, ok := value.(json.Number)
		return ok
	case "integer":
		n, ok := value.(json.Number)
		return ok && !strings.ContainsAny(n.String(), ".eE")
	}
	return false
}

func enumHas(values []any, value any) bool {
	for _, candidate := range values {
		if fmt.Sprint(candidate) == fmt.Sprint(value) {
			return true
		}
	}
	return false
}

func intKeyword(node map[string]any, key string) (int, bool) {
	n, ok := node[key].(json.Number)
	if !ok {
		return 0, false
	}
	i, err := n.Int64()
	if err != nil {
		return 0, false
	}
	return int(i), true
}

func bigKeyword(node map[string]any, key string) (*big.Float, bool) {
	n, ok := node[key].(json.Number)
	if !ok {
		return nil, false
	}
	return new(big.Float).SetString(n.String())
}
