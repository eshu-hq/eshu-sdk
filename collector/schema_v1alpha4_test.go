// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decodeSchemaDoc(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json.Unmarshal(schema) error = %v, want nil", err)
	}
	return doc
}

// TestJSONSchemaV1Alpha4MatchesGolden pins the v1alpha4 stream frame schema to
// its generator and proves the older result schemas gain no v1alpha4 member.
func TestJSONSchemaV1Alpha4MatchesGolden(t *testing.T) {
	t.Parallel()

	got, err := JSONSchemaV1Alpha4()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("schema", "collector-sdk-v1alpha4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("v1alpha4 frame schema drift:\n%s", got)
	}

	doc := decodeSchemaDoc(t, got)
	properties := doc["properties"].(map[string]any)
	for _, member := range []string{"type", "seq", "fact", "status", "terminal"} {
		if _, ok := properties[member]; !ok {
			t.Fatalf("v1alpha4 frame schema omits %q", member)
		}
	}
	if doc["additionalProperties"] != false {
		t.Fatal("v1alpha4 frame schema must be closed")
	}
	terminal := doc["$defs"].(map[string]any)["terminal"].(map[string]any)
	if version := terminal["properties"].(map[string]any)["protocol_version"].(map[string]any)["const"]; version != ProtocolVersionV1Alpha4 {
		t.Fatalf("terminal protocol const = %v, want %q", version, ProtocolVersionV1Alpha4)
	}

	for name, generate := range map[string]func() ([]byte, error){
		"v1alpha1": JSONSchema,
		"v1alpha3": JSONSchemaV1Alpha3,
	} {
		legacy, err := generate()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(legacy), ProtocolVersionV1Alpha4) {
			t.Fatalf("%s result schema gained a v1alpha4 member", name)
		}
	}
}

// TestRequestJSONSchemaV1Alpha4MatchesGolden pins the v1alpha4 request schema
// and proves it is pinned to one protocol with no continuation member.
func TestRequestJSONSchemaV1Alpha4MatchesGolden(t *testing.T) {
	t.Parallel()

	got, err := RequestJSONSchemaV1Alpha4()
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("schema", "collector-request-v1alpha4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("v1alpha4 request schema drift:\n%s", got)
	}

	doc := decodeSchemaDoc(t, got)
	properties := doc["properties"].(map[string]any)
	if _, ok := properties["continuation"]; ok {
		t.Fatal("v1alpha4 request schema must not admit continuation")
	}
	if _, ok := properties["trace_context"]; !ok {
		t.Fatal("v1alpha4 request schema omits trace_context")
	}
	if version := properties["protocol_version"].(map[string]any)["const"]; version != ProtocolVersionV1Alpha4 {
		t.Fatalf("request protocol const = %v, want %q", version, ProtocolVersionV1Alpha4)
	}
	contract := doc["$defs"].(map[string]any)["contract"].(map[string]any)
	if version := contract["properties"].(map[string]any)["protocol_version"].(map[string]any)["const"]; version != ProtocolVersionV1Alpha4 {
		t.Fatalf("contract protocol const = %v, want %q", version, ProtocolVersionV1Alpha4)
	}

	for name, generate := range map[string]func() ([]byte, error){
		"v1alpha1": RequestJSONSchema,
		"v1alpha3": RequestJSONSchemaV1Alpha3,
	} {
		legacy, err := generate()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(legacy, []byte(ProtocolVersionV1Alpha4)) {
			t.Fatalf("%s request schema gained a v1alpha4 member", name)
		}
	}
}

// TestMarshalSchemaKeepsScalarArraysInline proves the renderer is
// deterministic, sorts keys, and handles empty objects, nested arrays, and
// strings containing commas without corrupting them.
func TestMarshalSchemaKeepsScalarArraysInline(t *testing.T) {
	t.Parallel()

	doc := map[string]any{
		"b":     map[string]any{},
		"a":     []any{"x, y", 1, true, nil},
		"c":     []any{map[string]any{"k": "v"}, []any{"z"}},
		"empty": []any{},
	}
	got, err := marshalSchema(doc)
	if err != nil {
		t.Fatal(err)
	}
	again, err := marshalSchema(doc)
	if err != nil || !bytes.Equal(got, again) {
		t.Fatalf("marshalSchema is not deterministic: %v", err)
	}
	want := `{
  "a": ["x, y", 1, true, null],
  "b": {},
  "c": [
    {
      "k": "v"
    },
    ["z"]
  ],
  "empty": []
}
`
	if string(got) != want {
		t.Fatalf("marshalSchema output:\n%s\nwant:\n%s", got, want)
	}
	var roundTrip map[string]any
	if err := json.Unmarshal(got, &roundTrip); err != nil {
		t.Fatalf("marshalSchema produced invalid JSON: %v", err)
	}
}
