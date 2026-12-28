// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

// fixture describes one synthetic bundle. Block values are raw JSON blocks.
type fixture struct {
	source      string
	major       int
	version     string
	key         string // provider_schemas key; default registry.terraform.io/<source>
	resources   map[string]string
	dataSources map[string]string
}

func rawSchemaDoc(t *testing.T, f fixture) []byte {
	t.Helper()
	key := f.key
	if key == "" {
		key = "registry.terraform.io/" + f.source
	}
	section := func(m map[string]string) string {
		parts := make([]string, 0, len(m))
		for name, block := range m {
			parts = append(parts, fmt.Sprintf("%q:{\"block\":%s}", name, block))
		}
		slices.Sort(parts)
		return "{" + strings.Join(parts, ",") + "}"
	}
	doc := fmt.Sprintf(`{"format_version":"1.0","provider_schemas":{%q:{"resource_schemas":%s,"data_source_schemas":%s}}}`,
		key, section(f.resources), section(f.dataSources))
	if !json.Valid([]byte(doc)) {
		t.Fatalf("fixture %s v%d is not valid JSON: %s", f.source, f.major, doc)
	}
	return []byte(doc)
}

// buildFS packages fixtures exactly as slimschema does, with an index.
func buildFS(t *testing.T, fixtures ...fixture) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	var entries []bundle.Entry
	for _, f := range fixtures {
		res, err := bundle.Slim(strings.NewReader(string(rawSchemaDoc(t, f))))
		if err != nil {
			t.Fatalf("slim %s: %v", f.source, err)
		}
		gz, err := bundle.EncodeGzip(res.JSON)
		if err != nil {
			t.Fatal(err)
		}
		name, err := bundle.FileName(f.source, f.major)
		if err != nil {
			t.Fatal(err)
		}
		fsys[name] = &fstest.MapFile{Data: gz}
		entries = bundle.Upsert(entries, bundle.Entry{
			File: name, Source: f.source, Major: f.major, Version: f.version,
			SHA256: bundle.Checksum(gz), ResourceCount: res.Counts.Resources,
			DataSourceCount: res.Counts.DataSources,
		})
	}
	index, err := bundle.MarshalIndex(entries)
	if err != nil {
		t.Fatal(err)
	}
	fsys[bundle.IndexFile] = &fstest.MapFile{Data: index}
	return fsys
}

func mustLoad(t *testing.T, fixtures ...fixture) *Registry {
	t.Helper()
	r, err := LoadFromFS(buildFS(t, fixtures...))
	if err != nil {
		t.Fatalf("LoadFromFS: %v", err)
	}
	return r
}

// Shared multi-major fixture: demo/thing v1 and v2 plus a sibling provider.
var (
	thingV1 = fixture{
		source: "acme/thing", major: 1, version: "1.4.0",
		resources: map[string]string{
			"thing_widget": `{"attributes":{"name":{"type":"string"},"legacy_name":{"type":"string"},` +
				`"size":{"type":"number"},"token":{"type":"string"}},` +
				`"block_types":{"rule":{"nesting_mode":"list","block":{"attributes":{"cidr":{"type":"string"}}}}}}`,
			"thing_old_only": `{"attributes":{"id":{"type":"string"}}}`,
		},
		dataSources: map[string]string{"thing_lookup": `{"attributes":{"id":{"type":"string"}}}`},
	}
	thingV2 = fixture{
		source: "acme/thing", major: 2, version: "2.1.0",
		resources: map[string]string{
			"thing_widget": `{"attributes":{"name":{"type":"string"},"size":{"type":"string"},` +
				`"token":{"type":"string","sensitive":true},"secret_wo":{"type":"string","write_only":true},` +
				`"settings":{"nested_type":{"nesting_mode":"single","attributes":{"api_key":{"type":"string","sensitive":true},"mode":{"type":"string"}}}}},` +
				`"block_types":{"rule":{"nesting_mode":"set","block":{"attributes":{"port":{"type":"number"}}}},` +
				`"metadata":{"nesting_mode":"list","block":{"attributes":{"namespace":{"type":"string"},"name":{"type":"bool"}}}}}}`,
			"thing_new_only": `{"attributes":{"cluster_name":{"type":"string"}}}`,
		},
	}
	otherThing = fixture{
		source: "other/thing", major: 3, version: "3.0.0",
		resources: map[string]string{"thing_widget": `{"attributes":{"bucket":{"type":"string"}}}`},
	}
	hashiAws = fixture{
		source: "hashicorp/aws", major: 5, version: "5.100.0",
		resources: map[string]string{"aws_s3_bucket": `{"attributes":{"bucket":{"type":"string"},"tags":{"type":["map","string"]}}}`},
	}
)
