// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func schemaRoot(t *testing.T) map[string]any {
	t.Helper()
	var root map[string]any
	if err := json.Unmarshal(collectorpack.Schema(), &root); err != nil {
		t.Fatalf("schema is not JSON: %v", err)
	}
	return root
}

func schemaNode(t *testing.T, root map[string]any, pointer string) map[string]any {
	t.Helper()
	node := root
	for _, part := range strings.Split(strings.TrimPrefix(pointer, "#"), "/")[1:] {
		next, ok := node[part].(map[string]any)
		if !ok {
			t.Fatalf("schema pointer %s: missing %q", pointer, part)
		}
		node = next
	}
	return node
}

func jsonFields(typ reflect.Type) []string {
	var out []string
	for field := range typ.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func TestSchemaPinsGoStructFields(t *testing.T) {
	t.Parallel()
	root := schemaRoot(t)
	pins := map[string]reflect.Type{
		"#":                     reflect.TypeFor[collectorpack.Pack](),
		"#/$defs/metadata":      reflect.TypeFor[collectorpack.Metadata](),
		"#/$defs/connection":    reflect.TypeFor[collectorpack.Connection](),
		"#/$defs/auth":          reflect.TypeFor[collectorpack.Auth](),
		"#/$defs/tenant_header": reflect.TypeFor[collectorpack.TenantHeader](),
		"#/$defs/limits":        reflect.TypeFor[collectorpack.Limits](),
		"#/$defs/endpoint":      reflect.TypeFor[collectorpack.Endpoint](),
		"#/$defs/query_param":   reflect.TypeFor[collectorpack.QueryParam](),
		"#/$defs/envelope":      reflect.TypeFor[collectorpack.EnvelopeSpec](),
		"#/$defs/pagination":    reflect.TypeFor[collectorpack.PaginationSpec](),
		"#/$defs/unwind_step":   reflect.TypeFor[collectorpack.UnwindStep](),
		"#/$defs/scope_cursor":  reflect.TypeFor[collectorpack.ScopeCursorSpec](),
		"#/$defs/lookup_cache":  reflect.TypeFor[collectorpack.LookupCacheSpec](),
		"#/$defs/fanout":        reflect.TypeFor[collectorpack.FanoutSpec](),
		"#/$defs/degrade_rule":  reflect.TypeFor[collectorpack.DegradeRule](),
		"#/$defs/mapping":       reflect.TypeFor[collectorpack.Mapping](),
		"#/$defs/identity":      reflect.TypeFor[collectorpack.IdentitySpec](),
		"#/$defs/field":         reflect.TypeFor[collectorpack.FieldSpec](),
		"#/$defs/stable_id_ref": reflect.TypeFor[collectorpack.StableIDRef](),
		"#/$defs/transform":     reflect.TypeFor[collectorpack.Transform](),
		"#/$defs/predicate":     reflect.TypeFor[collectorpack.Predicate](),
	}
	for pointer, typ := range pins {
		node := schemaNode(t, root, pointer)
		props, _ := node["properties"].(map[string]any)
		got := slices.Sorted(func(yield func(string) bool) {
			for k := range props {
				if !yield(k) {
					return
				}
			}
		})
		if want := jsonFields(typ); !reflect.DeepEqual(got, want) {
			t.Errorf("%s vs %s:\n schema %v\n go     %v", pointer, typ, got, want)
		}
		if node["additionalProperties"] != false {
			t.Errorf("%s must set additionalProperties false", pointer)
		}
		for field := range typ.Fields() {
			if yamlTag, jsonTag := field.Tag.Get("yaml"), field.Tag.Get("json"); yamlTag != jsonTag {
				t.Errorf("%s.%s: yaml tag %q != json tag %q", typ, field.Name, yamlTag, jsonTag)
			}
		}
	}
}

func enumValues(t *testing.T, root map[string]any, pointer string) []string {
	t.Helper()
	raw, _ := schemaNode(t, root, pointer)["enum"].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

func asStrings[T ~string](values []T) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, string(v))
	}
	return out
}

func TestSchemaPinsGoEnumsAndCaps(t *testing.T) {
	t.Parallel()
	root := schemaRoot(t)
	pins := map[string][]string{
		"#/$defs/transform/properties/op":          asStrings(collectorpack.TransformOps()),
		"#/$defs/predicate/properties/op":          asStrings(collectorpack.PredicateOps()),
		"#/$defs/degrade_rule/properties/warning":  asStrings(collectorpack.DegradeWarnings()),
		"#/$defs/auth/properties/type":             asStrings(collectorpack.AuthTypesForTest),
		"#/$defs/endpoint/properties/method":       asStrings(collectorpack.HTTPMethodsForTest),
		"#/$defs/endpoint/properties/format":       asStrings(collectorpack.ResponseFormatsForTest),
		"#/$defs/endpoint/properties/items_mode":   asStrings(collectorpack.ItemsModesForTest),
		"#/$defs/pagination/properties/mode":       asStrings(collectorpack.PaginationModesForTest),
		"#/$defs/scope_cursor/properties/strategy": asStrings(collectorpack.CursorStrategiesForTest),
		"#/$defs/identity/properties/mode":         asStrings(collectorpack.IdentityModesForTest),
	}
	for pointer, want := range pins {
		if got := enumValues(t, root, pointer); !reflect.DeepEqual(got, want) {
			t.Errorf("%s enum = %v, want %v", pointer, got, want)
		}
	}
	caps := map[string]int{
		"max_pages": collectorpack.HardMaxPages, "max_facts": collectorpack.HardMaxFacts,
		"max_response_bytes": collectorpack.HardMaxResponseBytes, "max_retry_after_seconds": collectorpack.HardMaxRetryAfterSeconds,
		"max_fanout_concurrency": collectorpack.HardMaxFanoutConcurrency, "max_endpoints": collectorpack.HardMaxEndpoints,
	}
	limits := schemaNode(t, root, "#/$defs/limits/properties")
	for name, want := range caps {
		if got := limits[name].(map[string]any)["maximum"].(float64); int(got) != want {
			t.Errorf("limits.%s maximum = %v, want %d", name, got, want)
		}
	}
	if schemaNode(t, root, "#/properties/api_version")["const"] != collectorpack.APIVersion {
		t.Error("api_version const must equal APIVersion")
	}
	if got := schemaNode(t, root, "#/$defs/pagination/properties/start_page")["minimum"]; got != float64(1) {
		t.Errorf("pagination.start_page minimum = %v, want 1 (0 normalizes to 1)", got)
	}
	ratio := schemaNode(t, root, "#/$defs/fanout/properties/deadline_ratio")
	if _, inclusive := ratio["minimum"]; inclusive || ratio["exclusiveMinimum"] != float64(0) {
		t.Errorf("fanout.deadline_ratio = %v, want exclusiveMinimum 0 and no minimum (Validate rejects 0)", ratio)
	}
	if ratio["maximum"] != float64(collectorpack.MaxDeadlineRatio) {
		t.Errorf("fanout.deadline_ratio maximum = %v, want %v", ratio["maximum"], collectorpack.MaxDeadlineRatio)
	}
}

func TestSchemaPinsLimitsRequiredAndMinimums(t *testing.T) {
	t.Parallel()
	root := schemaRoot(t)
	node := schemaNode(t, root, "#/$defs/limits")
	var required []string
	for _, v := range node["required"].([]any) {
		required = append(required, v.(string))
	}
	slices.Sort(required)
	if want := jsonFields(reflect.TypeFor[collectorpack.Limits]()); !reflect.DeepEqual(required, want) {
		t.Fatalf("limits.required = %v, want every Limits field %v", required, want)
	}
	mins := map[string]int64{
		"max_pages": 1, "max_facts": 1, "max_response_bytes": collectorpack.HardMinResponseBytes,
		"max_retry_after_seconds": 1, "max_fanout_concurrency": 1, "max_endpoints": 1,
	}
	props := node["properties"].(map[string]any)
	for name, want := range mins {
		got := int64(props[name].(map[string]any)["minimum"].(float64))
		if got != want {
			t.Errorf("limits.%s minimum = %d, want %d", name, got, want)
			continue
		}
		// The Go validator must agree: min-1 is rejected and min is in range.
		below := withLimit(t, name, got-1).Validate()
		if !errors.Is(below, collectorpack.ErrInvalid) || !strings.Contains(below.Error(), "limits."+name) {
			t.Errorf("limits.%s = %d: Validate() = %v, want a range error", name, got-1, below)
		}
		inRange := withLimit(t, name, got).Validate()
		if inRange != nil && strings.Contains(inRange.Error(), fmt.Sprintf("limits.%s %d must be in", name, got)) {
			t.Errorf("limits.%s = %d: Validate() = %v, want the schema minimum accepted", name, got, inRange)
		}
	}
}

// withLimit returns the full example pack with the limit whose JSON name is
// name set to value.
func withLimit(t *testing.T, name string, value int64) collectorpack.Pack {
	t.Helper()
	p := decodeFull(t)
	v := reflect.ValueOf(&p.Limits).Elem()
	for i, field := range slices.Collect(v.Type().Fields()) {
		if tag, _, _ := strings.Cut(field.Tag.Get("json"), ","); tag == name {
			v.Field(i).SetInt(value)
			return p
		}
	}
	t.Fatalf("no Limits field %s", name)
	return p
}
