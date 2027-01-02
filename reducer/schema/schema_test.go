// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schema

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
	"github.com/eshu-hq/eshu-sdk/reducer/conformance"
	"github.com/eshu-hq/eshu-sdk/reducer/stream"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/truth"
)

var artifacts = map[string]func() []byte{
	"reducer-request-v1alpha1.schema.json":           Request,
	"reducer-sdk-v1alpha1.schema.json":               SDK,
	"reducer-component-package-v1alpha1.schema.json": ComponentPackage,
}

func TestEmbeddedSchemasAreTheCommittedFilesAndCopies(t *testing.T) {
	t.Parallel()
	for name, get := range artifacts {
		raw := get()
		if !json.Valid(raw) || len(raw) == 0 || raw[len(raw)-1] != '\n' {
			t.Errorf("%s: must be valid JSON ending in a newline", name)
		}
		raw[0] = 'X'
		if get()[0] == 'X' {
			t.Errorf("%s: accessor must return a copy", name)
		}
		if lines := bytes.Count(get(), []byte("\n")); lines >= 499 {
			t.Errorf("%s: %d lines breaks the 500-line file cap", name, lines)
		}
	}
}

// TestEveryObjectSchemaIsClosed requires additionalProperties:false wherever a
// schema enumerates properties, so an unknown field can never pass. The only
// open objects are the ones named here: free-form payloads, metadata,
// properties, and string maps.
func TestEveryObjectSchemaIsClosed(t *testing.T) {
	t.Parallel()
	open := map[string]bool{
		"#/$defs/series_labels": true, "#/$defs/identity": true,
	}
	for name, get := range artifacts {
		v := newValidator(t, get())
		var walk func(node any, path string)
		walk = func(node any, path string) {
			switch typed := node.(type) {
			case map[string]any:
				// A map of named entries (properties, $defs) and a oneOf/anyOf
				// branch are not object schemas themselves.
				container := strings.HasSuffix(path, "/properties") || strings.HasSuffix(path, "/$defs") ||
					strings.Contains(path, "/oneOf/") || strings.Contains(path, "/anyOf/")
				if _, hasProps := typed["properties"]; hasProps && !open[path] && !container {
					if closed, ok := typed["additionalProperties"].(bool); !ok || closed {
						t.Errorf("%s %s: object with properties must set additionalProperties false", name, path)
					}
				}
				for key, child := range typed {
					if key == "required" || key == "enum" || key == "const" {
						continue
					}
					walk(child, path+"/"+key)
				}
			case []any:
				for i, child := range typed {
					walk(child, path+"/"+string(rune('0'+i)))
				}
			}
		}
		walk(v.root, "#")
		if v.root["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
			t.Errorf("%s: wrong $schema", name)
		}
		if id, _ := v.root["$id"].(string); !strings.HasPrefix(id, "https://eshu.dev/schemas/reducer-sdk/v1alpha1/") {
			t.Errorf("%s: $id = %q", name, id)
		}
	}
}

func TestEveryRefResolves(t *testing.T) {
	t.Parallel()
	for name, get := range artifacts {
		v := newValidator(t, get())
		var walk func(node any)
		walk = func(node any) {
			switch typed := node.(type) {
			case map[string]any:
				if ref, ok := typed["$ref"].(string); ok {
					if !strings.HasPrefix(ref, "#/$defs/") || v.root["$defs"].(map[string]any)[strings.TrimPrefix(ref, "#/$defs/")] == nil {
						t.Errorf("%s: unresolved $ref %q", name, ref)
					}
				}
				for _, child := range typed {
					walk(child)
				}
			case []any:
				for _, child := range typed {
					walk(child)
				}
			}
		}
		walk(v.root)
	}
}

// jsonFields lists the JSON object keys a Go struct type encodes, flattening
// embedded structs exactly as encoding/json does.
func jsonFields(typ reflect.Type) []string {
	var out []string
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if field.Anonymous && tag == "" {
			out = append(out, jsonFields(field.Type)...)
			continue
		}
		if name == "" || name == "-" {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func propertyNames(t *testing.T, root map[string]any, path string) []string {
	t.Helper()
	node := any(root)
	for _, part := range strings.Split(strings.TrimPrefix(strings.TrimPrefix(path, "#"), "/"), "/") {
		if part == "" {
			continue
		}
		node = node.(map[string]any)[part]
		if node == nil {
			t.Fatalf("schema path %s missing at %q", path, part)
		}
	}
	props, _ := node.(map[string]any)["properties"].(map[string]any)
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// TestGoTypesMatchSchemaProperties pins every wire struct to its schema: the
// set of JSON keys must be identical on both sides, so adding a field to one
// and not the other fails here.
func TestGoTypesMatchSchemaProperties(t *testing.T) {
	t.Parallel()
	type pin struct {
		schema string
		path   string
		typ    reflect.Type
	}
	pins := []pin{
		{"request", "#", reflect.TypeFor[reducer.Request]()},
		{"request", "#/$defs/claim", reflect.TypeFor[reducer.Claim]()},
		{"request", "#/$defs/scope", reflect.TypeFor[reducer.Scope]()},
		{"request", "#/$defs/quotas", reflect.TypeFor[reducer.Quotas]()},
		{"request", "#/$defs/contract", reflect.TypeFor[reducer.Contract]()},
		{"request", "#/$defs/fact_declaration", reflect.TypeFor[reducer.FactDeclaration]()},
		{"request", "#/$defs/fact", reflect.TypeFor[reducer.Fact]()},
		{"sdk", "#", reflect.TypeFor[stream.Frame]()},
		{"sdk", "#/$defs/node_intent", reflect.TypeFor[reducer.NodeIntent]()},
		{"sdk", "#/$defs/edge_intent", reflect.TypeFor[reducer.EdgeIntent]()},
		{"sdk", "#/$defs/finding_intent", reflect.TypeFor[reducer.FindingIntent]()},
		{"sdk", "#/$defs/node_ref", reflect.TypeFor[reducer.NodeRef]()},
		{"sdk", "#/$defs/provenance", reflect.TypeFor[truth.Provenance]()},
		{"sdk", "#/$defs/citation", reflect.TypeFor[truth.Citation]()},
		{"sdk", "#/$defs/evidence", reflect.TypeFor[truth.Evidence]()},
		{"sdk", "#/$defs/status", reflect.TypeFor[reducer.Status]()},
		{"sdk", "#/$defs/claim", reflect.TypeFor[reducer.Claim]()},
		{"sdk", "#/$defs/terminal", reflect.TypeFor[stream.Terminal]()},
		{"sdk", "#/$defs/terminal/properties/generation", reflect.TypeFor[reducer.Generation]()},
		{"sdk", "#/$defs/telemetry", reflect.TypeFor[reducer.Telemetry]()},
		{"sdk", "#/$defs/counter", reflect.TypeFor[reducer.CounterDelta]()},
		{"sdk", "#/$defs/histogram", reflect.TypeFor[reducer.HistogramDelta]()},
		{"package", "#", reflect.TypeFor[conformance.Manifest]()},
		{"package", "#/properties/metadata", reflect.TypeFor[conformance.Metadata]()},
		{"package", "#/properties/spec", reflect.TypeFor[conformance.Spec]()},
		{"package", "#/properties/spec/properties/runtime", reflect.TypeFor[conformance.RuntimeContract]()},
		{"package", "#/properties/spec/properties/artifacts/items", reflect.TypeFor[conformance.Artifact]()},
		{"package", "#/properties/spec/properties/inputFacts/items", reflect.TypeFor[conformance.InputFact]()},
		{"package", "#/properties/spec/properties/graph", reflect.TypeFor[conformance.GraphSurface]()},
		{"package", "#/properties/spec/properties/quotas", reflect.TypeFor[conformance.ManifestQuotas]()},
		{"package", "#/properties/spec/properties/telemetry", reflect.TypeFor[conformance.Telemetry]()},
	}
	raws := map[string][]byte{"request": Request(), "sdk": SDK(), "package": ComponentPackage()}
	for _, p := range pins {
		root := newValidator(t, raws[p.schema]).root
		got, want := propertyNames(t, root, p.path), jsonFields(p.typ)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s vs %s:\n schema %v\n go     %v", p.schema, p.path, p.typ, got, want)
		}
	}
}

func TestSchemaConstantsMatchGo(t *testing.T) {
	t.Parallel()
	for name, raw := range map[string][]byte{"request": Request(), "sdk": SDK(), "package": ComponentPackage()} {
		text := string(raw)
		if name != "package" && !strings.Contains(text, `"`+reducer.ProtocolVersionV1Alpha1+`"`) {
			t.Errorf("%s schema lacks protocol %s", name, reducer.ProtocolVersionV1Alpha1)
		}
	}
	for _, want := range []string{"source_declaration", "applied_declaration", "observed_resource", "canonical_asset"} {
		if !strings.Contains(string(SDK()), want) {
			t.Errorf("sdk schema lacks truth layer %s", want)
		}
	}
	for _, want := range []string{
		string(reducer.StateComplete), string(reducer.StateRetryable), string(reducer.StateTerminal),
		string(stream.FrameNodeIntent), string(stream.FrameEdgeIntent), string(stream.FrameFindingIntent),
		string(stream.FrameStatus), string(stream.FrameTerminal),
	} {
		if !strings.Contains(string(SDK()), `"`+want+`"`) {
			t.Errorf("sdk schema lacks %s", want)
		}
	}
	if !strings.Contains(string(Request()), "1048576") ||
		reducer.MaxFactsPerGenerationCeiling != 1048576 || reducer.MaxIntentsPerClaimCeiling != 1048576 ||
		reducer.MaxBytesPerIntentCeiling != 1048576 {
		t.Error("quota ceilings must agree between the schema and the Go constants")
	}
}
