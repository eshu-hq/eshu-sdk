// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"testing"
	"time"
)

// validator is a deliberately small JSON Schema checker covering exactly the
// keywords the reducer schemas use. It is test-only: the module takes no schema
// library dependency. A keyword the checker does not know fails the run via
// checkKeywords, so a schema edit cannot silently add an unchecked rule.
type validator struct {
	root map[string]any
}

var knownKeywords = map[string]bool{
	"$schema": true, "$id": true, "$ref": true, "$defs": true, "title": true, "description": true,
	"type": true, "const": true, "enum": true, "properties": true, "required": true,
	"additionalProperties": true, "propertyNames": true, "minProperties": true, "maxProperties": true,
	"items": true, "minItems": true, "maxItems": true, "minLength": true, "maxLength": true,
	"pattern": true, "minimum": true, "maximum": true, "oneOf": true, "anyOf": true, "format": true,
}

func mustDecode(t testing.TB, raw []byte) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var out any
	if err := decoder.Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

func newValidator(t testing.TB, raw []byte) *validator {
	t.Helper()
	root, ok := mustDecode(t, raw).(map[string]any)
	if !ok {
		t.Fatal("schema root must be an object")
	}
	v := &validator{root: root}
	v.checkKeywords(t, root, "#")
	return v
}

func (v *validator) checkKeywords(t testing.TB, node any, path string) {
	t.Helper()
	switch typed := node.(type) {
	case map[string]any:
		for key, child := range typed {
			isKeyword := knownKeywords[key]
			parentIsMap := strings.HasSuffix(path, "/properties") || strings.HasSuffix(path, "/$defs")
			if !isKeyword && !parentIsMap {
				t.Errorf("%s: unknown schema keyword %q", path, key)
			}
			v.checkKeywords(t, child, path+"/"+key)
		}
	case []any:
		for i, child := range typed {
			v.checkKeywords(t, child, fmt.Sprintf("%s/%d", path, i))
		}
	}
}

// check returns every violation of value against the schema node.
func (v *validator) check(node map[string]any, value any, path string) []string {
	if ref, ok := node["$ref"].(string); ok {
		return v.check(v.resolve(ref), value, path)
	}
	var errs []string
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
		errs = append(errs, checkString(node, typed, path)...)
	case json.Number:
		errs = append(errs, checkNumber(node, typed, path)...)
	}
	errs = append(errs, v.checkCombinators(node, value, path)...)
	return errs
}

func (v *validator) checkObject(node map[string]any, obj map[string]any, path string) []string {
	var errs []string
	props, _ := node["properties"].(map[string]any)
	if req, ok := node["required"].([]any); ok {
		for _, name := range req {
			if _, present := obj[name.(string)]; !present {
				errs = append(errs, fmt.Sprintf("%s: missing required %q", path, name))
			}
		}
	}
	if n, ok := node["minProperties"].(json.Number); ok && len(obj) < mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: fewer than %s properties", path, n))
	}
	if n, ok := node["maxProperties"].(json.Number); ok && len(obj) > mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: more than %s properties", path, n))
	}
	for key, child := range obj {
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

func (v *validator) checkArray(node map[string]any, arr []any, path string) []string {
	var errs []string
	if n, ok := node["minItems"].(json.Number); ok && len(arr) < mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: fewer than %s items", path, n))
	}
	if n, ok := node["maxItems"].(json.Number); ok && len(arr) > mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: more than %s items", path, n))
	}
	if items, ok := node["items"].(map[string]any); ok {
		for i, item := range arr {
			errs = append(errs, v.check(items, item, fmt.Sprintf("%s[%d]", path, i))...)
		}
	}
	return errs
}

func checkString(node map[string]any, s, path string) []string {
	var errs []string
	if n, ok := node["minLength"].(json.Number); ok && len([]rune(s)) < mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: shorter than %s", path, n))
	}
	if n, ok := node["maxLength"].(json.Number); ok && len([]rune(s)) > mustInt(n) {
		errs = append(errs, fmt.Sprintf("%s: longer than %s", path, n))
	}
	if p, ok := node["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(s) {
		errs = append(errs, fmt.Sprintf("%s: %q does not match %s", path, s, p))
	}
	if node["format"] == "date-time" {
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %q is not a date-time", path, s))
		}
	}
	return errs
}

func checkNumber(node map[string]any, n json.Number, path string) []string {
	var errs []string
	value, _ := new(big.Float).SetString(n.String())
	if min, ok := node["minimum"].(json.Number); ok {
		limit, _ := new(big.Float).SetString(min.String())
		if value.Cmp(limit) < 0 {
			errs = append(errs, fmt.Sprintf("%s: %s below minimum %s", path, n, min))
		}
	}
	if max, ok := node["maximum"].(json.Number); ok {
		limit, _ := new(big.Float).SetString(max.String())
		if value.Cmp(limit) > 0 {
			errs = append(errs, fmt.Sprintf("%s: %s above maximum %s", path, n, max))
		}
	}
	return errs
}

func (v *validator) checkCombinators(node map[string]any, value any, path string) []string {
	var errs []string
	if branches, ok := node["oneOf"].([]any); ok {
		matches := 0
		for _, branch := range branches {
			if len(v.check(branch.(map[string]any), value, path)) == 0 {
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
			if len(v.check(branch.(map[string]any), value, path)) == 0 {
				matched = true
			}
		}
		if !matched {
			errs = append(errs, fmt.Sprintf("%s: matched no anyOf branch", path))
		}
	}
	return errs
}

func (v *validator) resolve(ref string) map[string]any {
	node := any(v.root)
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		node = node.(map[string]any)[part]
	}
	return node.(map[string]any)
}

func typeMatches(want any, value any) bool {
	names := []string{}
	switch typed := want.(type) {
	case string:
		names = append(names, typed)
	case []any:
		for _, n := range typed {
			names = append(names, n.(string))
		}
	}
	for _, name := range names {
		switch name {
		case "object":
			if _, ok := value.(map[string]any); ok {
				return true
			}
		case "array":
			if _, ok := value.([]any); ok {
				return true
			}
		case "string":
			if _, ok := value.(string); ok {
				return true
			}
		case "boolean":
			if _, ok := value.(bool); ok {
				return true
			}
		case "null":
			if value == nil {
				return true
			}
		case "number":
			if _, ok := value.(json.Number); ok {
				return true
			}
		case "integer":
			if n, ok := value.(json.Number); ok && !strings.ContainsAny(n.String(), ".eE") {
				return true
			}
		}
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

func mustInt(n json.Number) int {
	i, err := n.Int64()
	if err != nil {
		panic(err)
	}
	return int(i)
}
