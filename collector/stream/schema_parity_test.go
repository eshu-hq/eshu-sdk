// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stream

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// jsonFieldNames returns the JSON member names a struct type marshals.
func jsonFieldNames(t *testing.T, typ reflect.Type) []string {
	t.Helper()
	var names []string
	for i := 0; i < typ.NumField(); i++ {
		if !typ.Field(i).IsExported() {
			continue // wire-invisible decode bookkeeping, never encoded
		}
		tag := typ.Field(i).Tag.Get("json")
		name, _, _ := strings.Cut(tag, ",")
		if name == "" || name == "-" {
			t.Fatalf("%s.%s has no json name", typ.Name(), typ.Field(i).Name)
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func schemaPropertyNames(t *testing.T, node map[string]any) []string {
	t.Helper()
	properties, ok := node["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema node has no properties: %v", node)
	}
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// TestV1Alpha4SchemaMatchesStreamTypes pins the committed frame schema to the
// Go wire types: every JSON member of Frame and Terminal appears in the schema,
// and the schema declares no member the Go types cannot produce.
func TestV1Alpha4SchemaMatchesStreamTypes(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile(filepath.Join("..", "schema", "collector-sdk-v1alpha4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}

	if got, want := schemaPropertyNames(t, doc), jsonFieldNames(t, reflect.TypeOf(Frame{})); !slices.Equal(got, want) {
		t.Fatalf("frame schema members = %v, Go Frame members = %v", got, want)
	}
	terminal := doc["$defs"].(map[string]any)["terminal"].(map[string]any)
	if got, want := schemaPropertyNames(t, terminal), jsonFieldNames(t, reflect.TypeOf(Terminal{})); !slices.Equal(got, want) {
		t.Fatalf("terminal schema members = %v, Go Terminal members = %v", got, want)
	}

	frameTypes := doc["properties"].(map[string]any)["type"].(map[string]any)["enum"].([]any)
	got := make([]string, 0, len(frameTypes))
	for _, value := range frameTypes {
		got = append(got, value.(string))
	}
	want := []string{string(FrameFact), string(FrameStatus), string(FrameTerminal)}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("frame type enum = %v, Go frame types = %v", got, want)
	}
}
