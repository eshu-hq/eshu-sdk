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

	"github.com/eshu-hq/eshu-sdk/factschema/fixturepack"
	"github.com/eshu-hq/eshu-sdk/factschema/internal/schemagen"
	kuberneteslivev1 "github.com/eshu-hq/eshu-sdk/factschema/kuberneteslive/v1"
)

// kubernetesLiveSchemaCases lists the eshu-sdk#108 kubernetes_live kinds. The
// pre-existing four kinds stay in schema_gen_test.go; these live here so that
// file stays under the repository 500-line file cap.
var kubernetesLiveSchemaCases = []struct {
	kind     string
	file     string
	generate func() ([]byte, error)
}{
	{kind: FactKindKubernetesLiveService, file: "kubernetes_live.service.v1.schema.json", generate: schemagen.KubernetesLiveServiceSchema},
	{kind: FactKindKubernetesLiveIngress, file: "kubernetes_live.ingress.v1.schema.json", generate: schemagen.KubernetesLiveIngressSchema},
	{kind: FactKindKubernetesLiveNode, file: "kubernetes_live.node.v1.schema.json", generate: schemagen.KubernetesLiveNodeSchema},
	{kind: FactKindKubernetesLivePersistentVolumeClaim, file: "kubernetes_live.persistent_volume_claim.v1.schema.json", generate: schemagen.KubernetesLivePersistentVolumeClaimSchema},
	{kind: FactKindKubernetesLivePersistentVolume, file: "kubernetes_live.persistent_volume.v1.schema.json", generate: schemagen.KubernetesLivePersistentVolumeSchema},
	{kind: FactKindKubernetesLiveConfigMapMetadata, file: "kubernetes_live.config_map_metadata.v1.schema.json", generate: schemagen.KubernetesLiveConfigMapMetadataSchema},
	{kind: FactKindKubernetesLiveSecretMetadata, file: "kubernetes_live.secret_metadata.v1.schema.json", generate: schemagen.KubernetesLiveSecretMetadataSchema},
	{kind: FactKindKubernetesLiveNetworkPolicy, file: "kubernetes_live.network_policy.v1.schema.json", generate: schemagen.KubernetesLiveNetworkPolicySchema},
	{kind: FactKindKubernetesLiveHPA, file: "kubernetes_live.hpa.v1.schema.json", generate: schemagen.KubernetesLiveHPASchema},
	{kind: FactKindKubernetesLivePDB, file: "kubernetes_live.pdb.v1.schema.json", generate: schemagen.KubernetesLivePDBSchema},
	{kind: FactKindKubernetesLiveExternalSecret, file: "kubernetes_live.external_secret.v1.schema.json", generate: schemagen.KubernetesLiveExternalSecretSchema},
	{kind: FactKindKubernetesLiveGatewayRoute, file: "kubernetes_live.gateway_route.v1.schema.json", generate: schemagen.KubernetesLiveGatewayRouteSchema},
	{kind: FactKindKubernetesLiveGitOpsApplication, file: "kubernetes_live.gitops_application.v1.schema.json", generate: schemagen.KubernetesLiveGitOpsApplicationSchema},
	{kind: FactKindKubernetesLivePlatformResource, file: "kubernetes_live.platform_resource.v1.schema.json", generate: schemagen.KubernetesLivePlatformResourceSchema},
}

func readKubernetesLiveSchema(t *testing.T, file string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("schema", file))
	if err != nil {
		t.Fatalf("os.ReadFile(schema/%s) error = %v, want nil", file, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal schema/%s error = %v", file, err)
	}
	return doc
}

// TestKubernetesLiveSchemasHaveNoDrift mirrors TestSchemasHaveNoDrift for the
// eshu-sdk#108 kubernetes_live kinds.
func TestKubernetesLiveSchemasHaveNoDrift(t *testing.T) {
	t.Parallel()
	for _, tc := range kubernetesLiveSchemaCases {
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
				t.Fatalf("generated %s drifted from committed artifact; run `go generate ./...` in factschema and commit the result\n\ngenerated:\n%s\n\ncommitted:\n%s", tc.file, got, want)
			}
		})
	}
}

// TestKubernetesLiveSchemasMatchCollectorPayloadShape mirrors
// TestSchemasMatchCollectorPayloadShape: every new schema stays open at the top
// level, requires exactly object_id (plus observation_source for
// secret_metadata, and group_version_resource/family/kind for
// platform_resource), and lets every optional property accept JSON null.
func TestKubernetesLiveSchemasMatchCollectorPayloadShape(t *testing.T) {
	t.Parallel()
	for _, tc := range kubernetesLiveSchemaCases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			schema := readKubernetesLiveSchema(t, tc.file)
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
			wantRequired := []string{"object_id"}
			if tc.kind == FactKindKubernetesLiveSecretMetadata {
				wantRequired = []string{"object_id", "observation_source"}
			}
			if tc.kind == FactKindKubernetesLivePlatformResource {
				wantRequired = []string{"family", "group_version_resource", "kind", "object_id"}
			}
			if !reflect.DeepEqual(requiredNames, wantRequired) {
				t.Fatalf("schema/%s required = %v, want %v", tc.file, requiredNames, wantRequired)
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

// TestKubernetesLiveSchemaBytesMatchFixturePackAndCanonical verifies
// SchemaBytes, fixturepack.SchemaFor, and the canonical schema file agree byte
// for byte for every new kind.
func TestKubernetesLiveSchemaBytesMatchFixturePackAndCanonical(t *testing.T) {
	t.Parallel()
	for _, tc := range kubernetesLiveSchemaCases {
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

// TestKubernetesLiveSecretMetadataSchemaConstrainsObservationSource pins the
// closed observation_source enum to the two exported constants.
func TestKubernetesLiveSecretMetadataSchemaConstrainsObservationSource(t *testing.T) {
	t.Parallel()
	raw, ok := SchemaBytes(FactKindKubernetesLiveSecretMetadata)
	if !ok {
		t.Fatal("SchemaBytes(kubernetes_live.secret_metadata) ok = false, want true")
	}
	var schema struct {
		Properties map[string]struct {
			Enum []any `json:"enum"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("json.Unmarshal(schema): %v", err)
	}
	want := []any{kuberneteslivev1.SecretObservationSourceInferredRef, kuberneteslivev1.SecretObservationSourceLiveMetadata}
	if got := schema.Properties["observation_source"].Enum; !reflect.DeepEqual(got, want) {
		t.Fatalf("observation_source enum = %#v, want %#v", got, want)
	}
}

// TestKubernetesLivePlatformResourceSchemaConstrainsFamily pins the closed
// family enum to the four exported PlatformResourceFamily* constants.
func TestKubernetesLivePlatformResourceSchemaConstrainsFamily(t *testing.T) {
	t.Parallel()
	raw, ok := SchemaBytes(FactKindKubernetesLivePlatformResource)
	if !ok {
		t.Fatal("SchemaBytes(kubernetes_live.platform_resource) ok = false, want true")
	}
	var schema struct {
		Properties map[string]struct {
			Enum []any `json:"enum"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("json.Unmarshal(schema): %v", err)
	}
	want := []any{
		kuberneteslivev1.PlatformResourceFamilyArgoCD,
		kuberneteslivev1.PlatformResourceFamilyCrossplane,
		kuberneteslivev1.PlatformResourceFamilyKarpenter,
		kuberneteslivev1.PlatformResourceFamilyGrafana,
	}
	if got := schema.Properties["family"].Enum; !reflect.DeepEqual(got, want) {
		t.Fatalf("family enum = %#v, want %#v", got, want)
	}
}

// forbiddenDataValueProperties walks a JSON Schema document and returns every
// property path whose name could carry a raw Secret or ConfigMap value: the
// Kubernetes data/stringData/binaryData maps, or any *value* field. Key-name
// lists (data_keys, binary_data_keys) are allowed; values never are.
func forbiddenDataValueProperties(node map[string]any, path string) []string {
	forbiddenExact := map[string]struct{}{
		"data": {}, "string_data": {}, "stringdata": {}, "binary_data": {}, "binarydata": {}, "values": {},
	}
	var found []string
	if props, ok := node["properties"].(map[string]any); ok {
		for name, rawProp := range props {
			lower := strings.ToLower(name)
			if _, bad := forbiddenExact[lower]; bad || strings.Contains(lower, "value") {
				found = append(found, path+name)
			}
			if propMap, ok := rawProp.(map[string]any); ok {
				found = append(found, forbiddenDataValueProperties(propMap, path+name+".")...)
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		found = append(found, forbiddenDataValueProperties(items, path+"[].")...)
	}
	return found
}

// TestKubernetesLiveSchemasCarryNoDataValues is the metadata-only guard: no
// kubernetes_live schema may declare a property that carries Secret or
// ConfigMap data values. The seeded sub-test proves the checker goes RED on a
// schema that does declare one, so a passing real-schema run is meaningful.
func TestKubernetesLiveSchemasCarryNoDataValues(t *testing.T) {
	t.Parallel()

	t.Run("seeded_red", func(t *testing.T) {
		t.Parallel()
		seeded := map[string]any{"properties": map[string]any{
			"data_keys": map[string]any{"type": "array"},
			"data":      map[string]any{"type": "object"},
			"remote_refs": map[string]any{"items": map[string]any{"properties": map[string]any{
				"secret_value": map[string]any{"type": "string"},
			}}},
		}}
		got := forbiddenDataValueProperties(seeded, "")
		sort.Strings(got)
		if want := []string{"data", "remote_refs.[].secret_value"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("forbiddenDataValueProperties(seeded) = %v, want %v", got, want)
		}
	})

	files := []string{"kubernetes_live.pod_template.v1.schema.json"}
	for _, tc := range kubernetesLiveSchemaCases {
		files = append(files, tc.file)
	}
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			if found := forbiddenDataValueProperties(readKubernetesLiveSchema(t, file), ""); len(found) > 0 {
				t.Fatalf("schema/%s declares data-value properties %v; kubernetes_live is metadata-only", file, found)
			}
		})
	}
}
