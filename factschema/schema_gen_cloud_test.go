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
	"testing"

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
