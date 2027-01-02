// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	cloudv1 "github.com/eshu-hq/eshu-sdk/factschema/cloud/v1"
	"github.com/eshu-hq/eshu-sdk/factschema/fixturepack"
	"github.com/eshu-hq/eshu-sdk/factschema/internal/schemagen"
)

var cloudSchemaCases = []struct {
	kind         string
	file         string
	generate     func() ([]byte, error)
	wantRequired []string
}{
	{
		kind:         FactKindCloudResource,
		file:         "cloud.resource.v1.schema.json",
		generate:     schemagen.CloudResourceSchema,
		wantRequired: []string{"account_id", "provider", "resource_id", "resource_type"},
	},
	{
		kind:         FactKindCloudRelationship,
		file:         "cloud.relationship.v1.schema.json",
		generate:     schemagen.CloudRelationshipSchema,
		wantRequired: []string{"provider", "relationship_type", "source_resource_id", "target_resource_id"},
	},
	{
		kind:         FactKindCloudDNSRecord,
		file:         "cloud.dns_record.v1.schema.json",
		generate:     schemagen.CloudDNSRecordSchema,
		wantRequired: []string{"provider", "record_type", "zone_id"},
	},
	{
		kind:         FactKindCloudTagObservation,
		file:         "cloud.tag_observation.v1.schema.json",
		generate:     schemagen.CloudTagObservationSchema,
		wantRequired: []string{"provider", "resource_id", "resource_type", "tag_value_fingerprints"},
	},
	{
		kind:         FactKindCloudWarning,
		file:         "cloud.warning.v1.schema.json",
		generate:     schemagen.CloudWarningSchema,
		wantRequired: []string{"outcome", "provider", "warning_kind"},
	},
}

// TestCloudSchemasHaveNoDrift mirrors TestSchemasHaveNoDrift for the canonical
// cloud family (kept in its own file so schema_gen_test.go stays under the
// repository 500-line file cap).
func TestCloudSchemasHaveNoDrift(t *testing.T) {
	t.Parallel()

	for _, tc := range cloudSchemaCases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()

			got, err := tc.generate()
			if err != nil {
				t.Fatalf("generate %s error = %v, want nil", tc.file, err)
			}
			want, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v, want nil", tc.file, err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("generated %s drifted from committed artifact; run `go generate ./...` in factschema and commit the result", tc.file)
			}
		})
	}
}

// TestCloudSchemasMatchCollectorPayloadShape mirrors
// TestSchemasMatchCollectorPayloadShape for the canonical cloud family: every
// committed schema keeps top-level additionalProperties:true, pins its exact
// required set, and makes every optional property accept JSON null.
func TestCloudSchemasMatchCollectorPayloadShape(t *testing.T) {
	t.Parallel()

	for _, tc := range cloudSchemaCases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()

			raw, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v, want nil", tc.file, err)
			}
			var schema map[string]any
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatalf("unmarshal schema/%s error = %v", tc.file, err)
			}

			if open, _ := schema["additionalProperties"].(bool); !open {
				t.Fatalf("schema/%s top-level additionalProperties = %v, want true", tc.file, schema["additionalProperties"])
			}

			required := map[string]struct{}{}
			var requiredNames []string
			if rawRequired, ok := schema["required"].([]any); ok {
				for _, r := range rawRequired {
					if name, isString := r.(string); isString {
						required[name] = struct{}{}
						requiredNames = append(requiredNames, name)
					}
				}
			}
			sort.Strings(requiredNames)
			if !reflect.DeepEqual(requiredNames, tc.wantRequired) {
				t.Fatalf("schema/%s required = %v, want %v", tc.file, requiredNames, tc.wantRequired)
			}

			props, ok := schema["properties"].(map[string]any)
			if !ok {
				t.Fatalf("schema/%s has no properties object", tc.file)
			}
			for name, rawProp := range props {
				if _, isRequired := required[name]; isRequired {
					continue
				}
				prop, ok := rawProp.(map[string]any)
				if !ok {
					continue
				}
				if !typeAcceptsNull(prop["type"]) {
					t.Fatalf("schema/%s optional property %q type = %v, want it to accept null", tc.file, name, prop["type"])
				}
			}
		})
	}
}

// TestCloudSchemaBytesMatchFixturePackAndCanonical verifies SchemaBytes,
// fixturepack.SchemaFor, and canonical schema/ bytes stay byte-identical for
// all five canonical cloud fact kinds.
func TestCloudSchemaBytesMatchFixturePackAndCanonical(t *testing.T) {
	t.Parallel()

	for _, tc := range cloudSchemaCases {
		t.Run(tc.kind, func(t *testing.T) {
			t.Parallel()

			got, ok := SchemaBytes(tc.kind)
			if !ok {
				t.Fatalf("SchemaBytes(%q) ok = false, want true", tc.kind)
			}
			packed, ok := fixturepack.SchemaFor(tc.kind)
			if !ok {
				t.Fatalf("fixturepack.SchemaFor(%q) ok = false, want true", tc.kind)
			}
			if !bytes.Equal(got, packed) {
				t.Fatalf("SchemaBytes(%q) differs from fixturepack.SchemaFor(%q)", tc.kind, tc.kind)
			}
			canonical, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v, want nil", tc.file, err)
			}
			if !bytes.Equal(got, canonical) {
				t.Fatalf("SchemaBytes(%q) differs from canonical schema/%s", tc.kind, tc.file)
			}
		})
	}
}

func isForbiddenCloudSchemaKey(name string) bool {
	lower := strings.ToLower(name)
	for _, exact := range []string{
		"raw_tag_values",
		"tag_values",
		"raw_tags",
		"password",
		"token",
		"secret",
		"access_key",
		"secret_key",
		"session_token",
		"private_key",
		"authorization",
		"auth_header",
		"credential",
		"credentials",
		"api_key",
		"cookie",
	} {
		if lower == exact {
			return true
		}
	}
	for _, sub := range []string{
		"password",
		"secret",
		"token",
		"credential",
		"api_key",
		"private_key",
		"access_key",
		"authorization",
		"auth_header",
		"raw_tag",
	} {
		if strings.Contains(lower, sub) {
			return true
		}
	}
	return false
}

func forbiddenCloudSchemaProperties(node map[string]any, path string) []string {
	var found []string
	if props, ok := node["properties"].(map[string]any); ok {
		for name, rawProp := range props {
			if isForbiddenCloudSchemaKey(name) {
				found = append(found, path+name)
			}
			if propMap, ok := rawProp.(map[string]any); ok {
				found = append(found, forbiddenCloudSchemaProperties(propMap, path+name+".")...)
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		found = append(found, forbiddenCloudSchemaProperties(items, path+"[].")...)
	}
	if defs, ok := node["$defs"].(map[string]any); ok {
		for name, rawDef := range defs {
			if defMap, ok := rawDef.(map[string]any); ok {
				found = append(found, forbiddenCloudSchemaProperties(defMap, path+"$defs."+name+".")...)
			}
		}
	}
	sort.Strings(found)
	return found
}

func forbiddenCloudStructFields(typ reflect.Type, path string) []string {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array || typ.Kind() == reflect.Map {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct {
		return nil
	}
	var found []string
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue
		}
		jsonName, _, skip := parseJSONTag(field.Tag.Get("json"), field.Name)
		if skip {
			continue
		}
		if isForbiddenCloudSchemaKey(jsonName) || isForbiddenCloudSchemaKey(field.Name) {
			found = append(found, path+jsonName)
		}
		found = append(found, forbiddenCloudStructFields(field.Type, path+jsonName+".")...)
	}
	sort.Strings(found)
	return found
}

// TestCloudSchemasCarryNoForbiddenFields recursively guards all five canonical
// cloud/v1 JSON Schemas (including nested properties, items, and $defs) and
// Go structs (including untagged exported and nested struct fields) against
// credential, token, secret, or raw-tag keys.
func TestCloudSchemasCarryNoForbiddenFields(t *testing.T) {
	t.Parallel()

	t.Run("seeded_red_schema", func(t *testing.T) {
		t.Parallel()
		seeded := map[string]any{
			"properties": map[string]any{
				"raw_tag_values": map[string]any{"type": "object"},
				"nested": map[string]any{
					"properties": map[string]any{
						"session_token": map[string]any{"type": "string"},
					},
					"items": map[string]any{
						"properties": map[string]any{
							"secret_access_key": map[string]any{"type": "string"},
						},
					},
				},
			},
			"$defs": map[string]any{
				"Inner": map[string]any{
					"properties": map[string]any{
						"authorization": map[string]any{"type": "string"},
					},
				},
			},
		}
		got := forbiddenCloudSchemaProperties(seeded, "")
		want := []string{
			"$defs.Inner.authorization",
			"nested.[].secret_access_key",
			"nested.session_token",
			"raw_tag_values",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("seeded forbidden cloud schema properties = %v, want %v", got, want)
		}
	})

	t.Run("seeded_red_struct", func(t *testing.T) {
		t.Parallel()
		type nestedBad struct {
			APIKey string `json:"api_key"`
		}
		type sampleBad struct {
			SessionToken string     // untagged exported field
			Nested       *nestedBad `json:"nested"`
		}
		got := forbiddenCloudStructFields(reflect.TypeOf(sampleBad{}), "")
		want := []string{"SessionToken", "nested.api_key"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("seeded forbidden cloud struct fields = %v, want %v", got, want)
		}
	})

	for _, tc := range cloudSchemaCases {
		t.Run("schema/"+tc.file, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join("schema", tc.file))
			if err != nil {
				t.Fatalf("os.ReadFile(schema/%s) error = %v", tc.file, err)
			}
			var schema map[string]any
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatalf("unmarshal schema/%s error = %v", tc.file, err)
			}
			if found := forbiddenCloudSchemaProperties(schema, ""); len(found) > 0 {
				t.Fatalf("schema/%s declares forbidden sensitive properties %v", tc.file, found)
			}
		})
	}

	for _, structType := range []reflect.Type{
		reflect.TypeOf(cloudv1.Resource{}),
		reflect.TypeOf(cloudv1.Relationship{}),
		reflect.TypeOf(cloudv1.DNSRecord{}),
		reflect.TypeOf(cloudv1.TagObservation{}),
		reflect.TypeOf(cloudv1.Warning{}),
	} {
		t.Run("struct/"+structType.Name(), func(t *testing.T) {
			t.Parallel()
			if found := forbiddenCloudStructFields(structType, ""); len(found) > 0 {
				t.Fatalf("cloudv1.%s declares forbidden sensitive fields %v", structType.Name(), found)
			}
		})
	}
}
