// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"gopkg.in/yaml.v3"
)

func readFull(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/full.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func decodeFull(t *testing.T) collectorpack.Pack {
	t.Helper()
	p, err := collectorpack.Decode(readFull(t))
	if err != nil {
		t.Fatalf("Decode(full.yaml) error = %v", err)
	}
	return p
}

func yamlToJSON(t *testing.T, data []byte) []byte {
	t.Helper()
	var generic any
	if err := yaml.Unmarshal(data, &generic); err != nil {
		t.Fatal(err)
	}
	out, err := json.MarshalIndent(generic, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestDigestIsStableAcrossEncodingAndDefaults(t *testing.T) {
	t.Parallel()
	doc := readFull(t)
	fromYAML := decodeFull(t)
	fromJSON, err := collectorpack.Decode(yamlToJSON(t, doc))
	if err != nil {
		t.Fatalf("Decode(json) error = %v", err)
	}
	want, err := fromYAML.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(want, collectorpack.DigestPrefix) || len(want) != len(collectorpack.DigestPrefix)+64 {
		t.Fatalf("Digest() = %q, want sha256:<64 hex>", want)
	}
	if got, _ := fromJSON.Digest(); got != want {
		t.Fatalf("JSON digest %s != YAML digest %s", got, want)
	}
	explicit := strings.Replace(string(doc), "  - id: teams\n    path: /teams\n",
		"  - id: teams\n    method: GET\n    format: json\n    items_mode: array\n    pagination: {mode: none}\n    path: /teams\n", 1)
	spelled, err := collectorpack.Decode([]byte(explicit))
	if err != nil {
		t.Fatalf("Decode(explicit defaults) error = %v", err)
	}
	if got, _ := spelled.Digest(); got != want {
		t.Fatalf("explicit-default digest %s != omitted-default digest %s", got, want)
	}
	changed, err := collectorpack.Decode([]byte(strings.Replace(string(doc), "max_pages: 20", "max_pages: 21", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := changed.Digest(); got == want {
		t.Fatal("a semantic change must change the digest")
	}
}

func TestNormalizedAppliesDefaultsWithoutMutating(t *testing.T) {
	t.Parallel()
	var raw collectorpack.Pack
	if err := yaml.Unmarshal(readFull(t), &raw); err != nil {
		t.Fatal(err)
	}
	n := raw.Normalized()
	if raw.Endpoints[0].Method != "" || raw.Endpoints[0].Pagination != nil || raw.Mappings[0].SchemaVersion != "" {
		t.Fatal("Normalized mutated its receiver")
	}
	ep := n.Endpoints[0]
	if ep.Method != collectorpack.MethodGet || ep.Format != collectorpack.FormatJSON ||
		ep.ItemsMode != collectorpack.ItemsArray || ep.Pagination.Mode != collectorpack.PaginationNone {
		t.Fatalf("endpoint defaults not applied: %+v", ep)
	}
	if got := *n.Endpoints[2].Fanout.DeadlineRatio; got != collectorpack.DefaultDeadlineRatio {
		t.Fatalf("deadline_ratio default = %v, want 0.80", got)
	}
	if n.Mappings[0].SchemaVersion != "1.0.0" || n.Mappings[0].SourceConfidence != "reported" {
		t.Fatalf("mapping defaults not applied: %+v", n.Mappings[0])
	}
	if got := strings.Join(n.Connection.AllowedHosts, ","); got != "api.example.com,events.example.com" {
		t.Fatalf("allowed_hosts = %s, want lowercase sorted", got)
	}
	page := collectorpack.Pack{Endpoints: []collectorpack.Endpoint{{
		Pagination: &collectorpack.PaginationSpec{Mode: collectorpack.PaginationPage},
	}}}
	if got := page.Normalized().Endpoints[0].Pagination.StartPage; got != 1 {
		t.Fatalf("page start_page default = %d, want 1", got)
	}
	if (collectorpack.Pack{}).Normalized().Connection.AllowedHosts != nil {
		t.Fatal("nil allowed_hosts must stay nil")
	}
	assertNormalizedDeepCopy(t, nestedPack())
	assertNormalizedDeepCopy(t, raw)
}

func TestDecodeRejectsMalformedDocuments(t *testing.T) {
	t.Parallel()
	full := string(readFull(t))
	jsonDoc := string(yamlToJSON(t, readFull(t)))
	cases := map[string]string{
		"empty":               "  \n",
		"unknown yaml field":  strings.Replace(full, "metadata:\n", "metadata:\n  colour: red\n", 1),
		"second yaml doc":     full + "\n---\napi_version: collector-pack/v1\n",
		"unknown json field":  strings.Replace(jsonDoc, `"metadata": {`, `"metadata": {"colour": "red",`, 1),
		"duplicate json key":  strings.Replace(jsonDoc, `"metadata": {`, `"metadata": {"name": "x",`, 1),
		"case-mismatched key": strings.Replace(jsonDoc, `"api_version"`, `"API_VERSION"`, 1),
		"trailing json value": jsonDoc + ` {}`,
		"bad json":            `{"api_version": `,
		"yaml type mismatch":  strings.Replace(full, "max_pages: 20", "max_pages: lots", 1),
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := collectorpack.Decode([]byte(doc))
			if !errors.Is(err, collectorpack.ErrDecode) {
				t.Fatalf("Decode() error = %v, want ErrDecode", err)
			}
			if errors.Is(err, collectorpack.ErrInvalid) {
				t.Fatalf("Decode() error = %v, malformed input must not reach Validate", err)
			}
		})
	}
	_, err := collectorpack.Decode([]byte(strings.Replace(full, "max_pages: 20", "max_pages: 5000", 1)))
	if !errors.Is(err, collectorpack.ErrDecode) || !errors.Is(err, collectorpack.ErrInvalid) {
		t.Fatalf("Decode(over cap) error = %v, want ErrDecode wrapping ErrInvalid", err)
	}
}

func TestSchemaReturnsDefensiveCopy(t *testing.T) {
	t.Parallel()
	first := collectorpack.Schema()
	first[0] = 'X'
	if collectorpack.Schema()[0] != '{' {
		t.Fatal("Schema() must return a copy")
	}
}
