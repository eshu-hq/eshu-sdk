// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/eshu-hq/eshu-sdk/factschema/internal/schemagen"
)

var cloudflareSchemaCases = []struct {
	file     string
	generate func() ([]byte, error)
}{
	{file: "cloudflare_zone.v1.schema.json", generate: schemagen.CloudflareZoneSchema},
	{file: "cloudflare_dns_record.v1.schema.json", generate: schemagen.CloudflareDNSRecordSchema},
	{file: "cloudflare_waf_ruleset.v1.schema.json", generate: schemagen.CloudflareWAFRulesetSchema},
	{file: "cloudflare_edge_rule.v1.schema.json", generate: schemagen.CloudflareEdgeRuleSchema},
	{file: "cloudflare_zero_trust_tunnel.v1.schema.json", generate: schemagen.CloudflareZeroTrustTunnelSchema},
	{file: "cloudflare_access_app.v1.schema.json", generate: schemagen.CloudflareAccessAppSchema},
	{file: "cloudflare_logpush_job.v1.schema.json", generate: schemagen.CloudflareLogpushJobSchema},
	{file: "cloudflare_collection_warning.v1.schema.json", generate: schemagen.CloudflareCollectionWarningSchema},
}

// TestCloudflareSchemasHaveNoDrift mirrors TestSchemasHaveNoDrift for the
// cloudflare family (kept in its own file so schema_gen_test.go stays under the
// repository 500-line file cap).
func TestCloudflareSchemasHaveNoDrift(t *testing.T) {
	t.Parallel()

	for _, tc := range cloudflareSchemaCases {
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

// TestCloudflareSchemasMatchCollectorPayloadShape mirrors
// TestSchemasMatchCollectorPayloadShape for the cloudflare family: every
// committed schema must keep top-level additionalProperties:true and make every
// optional property accept JSON null.
func TestCloudflareSchemasMatchCollectorPayloadShape(t *testing.T) {
	t.Parallel()

	for _, tc := range cloudflareSchemaCases {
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
			if rawRequired, ok := schema["required"].([]any); ok {
				for _, r := range rawRequired {
					if name, isString := r.(string); isString {
						required[name] = struct{}{}
					}
				}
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
