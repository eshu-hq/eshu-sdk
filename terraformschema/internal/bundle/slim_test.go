// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package bundle

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

const rawFixture = `{
  "format_version": "1.0",
  "provider_schemas": {
    "registry.terraform.io/hashicorp/demo": {
      "provider": {"version": 0, "block": {"attributes": {"region": {"type": "string", "optional": true}}}},
      "functions": {"f": {}},
      "ephemeral_resource_schemas": {"demo_eph": {"version": 0, "block": {}}},
      "resource_identity_schemas": {"demo_bucket": {"version": 0}},
      "resource_schemas": {
        "demo_bucket": {
          "version": 1,
          "block": {
            "description": "A bucket.",
            "description_kind": "plain",
            "attributes": {
              "name": {"type": "string", "required": true, "description": "Name."},
              "secret": {"type": "string", "sensitive": true, "optional": true},
              "token": {"type": "string", "write_only": true, "optional": true},
              "visible": {"type": "string", "sensitive": false, "write_only": false},
              "tags": {"type": ["map", "string"], "computed": true, "deprecated": true},
              "obj": {"type": ["object", {"z": "string", "a": "number"}]},
              "nested": {
                "nested_type": {
                  "nesting_mode": "list",
                  "min_items": 1,
                  "attributes": {"inner_key": {"type": "string", "sensitive": true}}
                },
                "optional": true
              }
            },
            "block_types": {
              "rule": {
                "nesting_mode": "set",
                "max_items": 3,
                "block": {
                  "attributes": {"wo": {"type": "string", "write_only": true}},
                  "block_types": {}
                }
              }
            }
          }
        }
      },
      "data_source_schemas": {
        "demo_lookup": {"version": 0, "block": {"attributes": {"id": {"type": "string", "computed": true}}}}
      }
    }
  }
}`

func TestSlimDropsUnwantedFieldsAndKeepsShape(t *testing.T) {
	t.Parallel()
	res, err := Slim(strings.NewReader(rawFixture))
	if err != nil {
		t.Fatalf("Slim: %v", err)
	}
	got := string(res.JSON)
	for _, banned := range []string{
		"description", "required", "optional", "computed", "deprecated",
		"min_items", "max_items", "functions", "ephemeral", "resource_identity",
		`"provider":`, `"version"`,
	} {
		if strings.Contains(got, banned) {
			t.Errorf("slim output still contains %q: %s", banned, got)
		}
	}
	for _, kept := range []string{
		`"format_version":"1.0"`, `"sensitive":true`, `"write_only":true`,
		`"nesting_mode":"list"`, `"nesting_mode":"set"`, `"type":["map","string"]`,
		`"type":["object",{"a":"number","z":"string"}]`, `"demo_lookup"`,
	} {
		if !strings.Contains(got, kept) {
			t.Errorf("slim output missing %q: %s", kept, got)
		}
	}
	if strings.Contains(got, `"sensitive":false`) || strings.Contains(got, `"write_only":false`) {
		t.Errorf("false flags must be omitted: %s", got)
	}
	want := Counts{Resources: 1, DataSources: 1, Sensitive: 2, WriteOnly: 2}
	if res.Counts != want {
		t.Fatalf("counts = %+v, want %+v", res.Counts, want)
	}
	if res.ProviderKey != "registry.terraform.io/hashicorp/demo" {
		t.Fatalf("provider key = %q", res.ProviderKey)
	}
}

func TestSlimIsDeterministicAndSortedKeys(t *testing.T) {
	t.Parallel()
	first, err := Slim(strings.NewReader(rawFixture))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Slim(strings.NewReader(rawFixture))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.JSON, second.JSON) {
		t.Fatal("slim output is not deterministic")
	}
	if !strings.HasPrefix(string(first.JSON), `{"format_version":"1.0","provider_schemas":{`) {
		t.Fatalf("top-level keys not sorted/compact: %.80s", first.JSON)
	}
	// Re-slimming a slimmed document is a fixed point.
	again, err := Slim(bytes.NewReader(first.JSON))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.JSON, again.JSON) {
		t.Fatal("slim is not idempotent")
	}
}

func TestSlimEmitsEmptySectionsForMissingMaps(t *testing.T) {
	t.Parallel()
	raw := `{"format_version":"1.0","provider_schemas":{"registry.terraform.io/hashicorp/external":{"data_source_schemas":{"external":{"block":{}}}}}}`
	res, err := Slim(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.JSON), `"resource_schemas":{}`) {
		t.Fatalf("missing empty resource_schemas: %s", res.JSON)
	}
	if res.Counts.Resources != 0 || res.Counts.DataSources != 1 {
		t.Fatalf("counts = %+v", res.Counts)
	}
}

func TestSlimRejectsBadInput(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"not json":        `{`,
		"trailing data":   `{"provider_schemas":{"a/b":{}}} {}`,
		"no providers":    `{"format_version":"1.0","provider_schemas":{}}`,
		"two providers":   `{"provider_schemas":{"registry.terraform.io/a/b":{},"registry.terraform.io/c/d":{}}}`,
		"bad attr shape":  `{"provider_schemas":{"a/b":{"resource_schemas":{"x":{"block":{"attributes":{"y":7}}}}}}}`,
		"bad block shape": `{"provider_schemas":{"a/b":{"resource_schemas":{"x":{"block":{"block_types":{"y":{"block":3}}}}}}}}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := Slim(strings.NewReader(raw)); err == nil {
				t.Fatalf("Slim(%s) succeeded, want error", name)
			}
		})
	}
}

func TestCountRawCountsEveryFlagPlacement(t *testing.T) {
	t.Parallel()
	var doc any
	if err := json.Unmarshal([]byte(rawFixture), &doc); err != nil {
		t.Fatal(err)
	}
	got, err := countRaw(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := Counts{Resources: 1, DataSources: 1, Sensitive: 2, WriteOnly: 2}
	if got != want {
		t.Fatalf("countRaw = %+v, want %+v", got, want)
	}
	if _, err := countRaw([]any{}); err == nil {
		t.Fatal("countRaw on a non-object must fail")
	}
}

func TestCompareCountsReportsMismatch(t *testing.T) {
	t.Parallel()
	if err := compareCounts(Counts{1, 2, 3, 4}, Counts{1, 2, 3, 4}); err != nil {
		t.Fatalf("equal counts: %v", err)
	}
	if err := compareCounts(Counts{1, 2, 3, 4}, Counts{1, 2, 0, 4}); err == nil {
		t.Fatal("mismatched counts must fail")
	}
}

func TestEncodeGzipIsDeterministicAndRoundTrips(t *testing.T) {
	t.Parallel()
	payload := []byte(`{"format_version":"1.0"}`)
	a, err := EncodeGzip(payload)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeGzip(payload)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("gzip output not deterministic")
	}
	zr, err := gzip.NewReader(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	if zr.Name != "" || !zr.ModTime.IsZero() {
		t.Fatalf("gzip header carries name/mtime: %q %v", zr.Name, zr.ModTime)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, payload) {
		t.Fatalf("round trip = %q", out)
	}
}
