// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestResolvePrecedence(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV1, thingV2, otherThing, hashiAws)
	cases := []struct {
		name     string
		source   string
		major    int
		kind     Kind
		typeName string
		mode     ResolutionMode
		reason   NotFoundReason
		majors   []int
		provider string
	}{
		{"exact v2", "acme/thing", 2, KindResource, "thing_widget", ResolutionExact, "", []int{2}, "acme/thing"},
		{"exact v1", "acme/thing", 1, KindResource, "thing_old_only", ResolutionExact, "", []int{1}, "acme/thing"},
		{"absent in requested major never borrows", "acme/thing", 2, KindResource, "thing_old_only", ResolutionNotFound, NotFoundTypeAbsentInRequestedMajor, nil, "acme/thing"},
		{"absent in requested v1", "acme/thing", 1, KindResource, "thing_new_only", ResolutionNotFound, NotFoundTypeAbsentInRequestedMajor, nil, "acme/thing"},
		{"major 0 unions", "acme/thing", 0, KindResource, "thing_widget", ResolutionUnionFallback, "", []int{1, 2}, "acme/thing"},
		{"unbundled major unions", "acme/thing", 7, KindResource, "thing_old_only", ResolutionUnionFallback, "", []int{1}, "acme/thing"},
		{"type nowhere", "acme/thing", 0, KindResource, "thing_nope", ResolutionNotFound, NotFoundTypeNotInProvider, nil, "acme/thing"},
		{"type nowhere unbundled major", "acme/thing", 9, KindResource, "thing_nope", ResolutionNotFound, NotFoundTypeNotInProvider, nil, "acme/thing"},
		{"provider not bundled", "hashicorp/google", 6, KindResource, "google_x", ResolutionNotFound, NotFoundProviderNotBundled, nil, "hashicorp/google"},
		{"data source exact", "acme/thing", 1, KindDataSource, "thing_lookup", ResolutionExact, "", []int{1}, "acme/thing"},
		{"data source union", "acme/thing", 0, KindDataSource, "thing_lookup", ResolutionUnionFallback, "", []int{1}, "acme/thing"},
		{"data source kind isolation", "acme/thing", 1, KindDataSource, "thing_widget", ResolutionNotFound, NotFoundTypeAbsentInRequestedMajor, nil, "acme/thing"},
		{"empty source scans sorted", "", 0, KindResource, "thing_widget", ResolutionUnionFallback, "", []int{1, 2}, "acme/thing"},
		{"empty source type missing", "", 3, KindResource, "nope", ResolutionNotFound, NotFoundTypeNotInProvider, nil, ""},
		{"empty source finds later provider", "", 0, KindResource, "aws_s3_bucket", ResolutionUnionFallback, "", []int{5}, "hashicorp/aws"},
		{"bare type hashicorp", "aws", 5, KindResource, "aws_s3_bucket", ResolutionExact, "", []int{5}, "hashicorp/aws"},
		{"state provider form", `provider["registry.terraform.io/acme/thing"].alt`, 2, KindResource, "thing_widget", ResolutionExact, "", []int{2}, "acme/thing"},
		{"trimmed type name", "acme/thing", 2, KindResource, "  thing_widget ", ResolutionExact, "", []int{2}, "acme/thing"},
	}
	for _, tc := range cases {
		got, err := r.ResolveEntity(tc.source, tc.major, tc.kind, tc.typeName)
		if err != nil {
			t.Errorf("%s: unexpected error %v", tc.name, err)
			continue
		}
		if got.Mode != tc.mode || got.Reason != tc.reason || !slices.Equal(got.MatchedMajors, tc.majors) ||
			got.ProviderSource != tc.provider || got.RequestedMajor != tc.major || got.Kind != tc.kind {
			t.Errorf("%s: got mode=%s reason=%s majors=%v provider=%q requested=%d kind=%s",
				tc.name, got.Mode, got.Reason, got.MatchedMajors, got.ProviderSource, got.RequestedMajor, got.Kind)
		}
	}
}

func TestResolveErrors(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV1, otherThing, hashiAws)
	if _, err := r.Resolve("acme/thing", -1, "thing_widget"); !errors.Is(err, ErrInvalidMajorVersion) {
		t.Errorf("negative major err = %v", err)
	}
	if _, err := r.ResolveEntity("acme/thing", 1, Kind("module"), "x"); !errors.Is(err, ErrInvalidKind) {
		t.Errorf("bad kind err = %v", err)
	}
	if _, err := r.Resolve("not/a/valid/source", 1, "x"); !errors.Is(err, ErrInvalidProviderSource) {
		t.Errorf("bad source err = %v", err)
	}
	// Bare "thing" with no hashicorp/thing and two namespaces is ambiguous.
	if _, err := r.Resolve("thing", 0, "thing_widget"); !errors.Is(err, ErrAmbiguousProviderSource) {
		t.Errorf("ambiguous bare type err = %v", err)
	}
	if r.HasProvider("thing") || r.ProviderMajors("thing") != nil {
		t.Error("ambiguous bare type must not report a provider")
	}
}

func TestResolveBareTypeUniqueNamespaceAndAlias(t *testing.T) {
	t.Parallel()
	snow := fixture{
		source: "snowflakedb/snowflake", major: 2, version: "2.25.0",
		resources: map[string]string{"snowflake_database": `{"attributes":{"name":{"type":"string"}}}`},
	}
	r := mustLoad(t, thingV1, snow)
	got, err := r.Resolve("thing", 1, "thing_widget")
	if err != nil || got.Mode != ResolutionExact || got.ProviderSource != "acme/thing" {
		t.Fatalf("unique bare type = %+v, %v", got, err)
	}
	got, err = r.Resolve("registry.terraform.io/Snowflake-Labs/snowflake", 2, "snowflake_database")
	if err != nil || got.Mode != ResolutionExact || got.ProviderSource != "snowflakedb/snowflake" ||
		got.AliasedFrom != "snowflake-labs/snowflake" {
		t.Fatalf("aliased exact = %+v, %v", got, err)
	}
	got, err = r.Resolve("snowflake-labs/snowflake", 0, "snowflake_database")
	if err != nil || got.Mode != ResolutionUnionFallback || got.AliasedFrom != "snowflake-labs/snowflake" {
		t.Fatalf("aliased union = %+v, %v", got, err)
	}
	got, err = r.Resolve("oktadeveloper/okta", 0, "okta_user")
	if err != nil || got.Reason != NotFoundProviderNotBundled || got.ProviderSource != "okta/okta" ||
		got.AliasedFrom != "oktadeveloper/okta" {
		t.Fatalf("aliased not bundled = %+v, %v", got, err)
	}
	got, err = r.Resolve("nothing", 0, "nothing_x")
	if err != nil || got.Reason != NotFoundProviderNotBundled || got.ProviderSource != "hashicorp/nothing" {
		t.Fatalf("bare unbundled = %+v, %v", got, err)
	}
}

func TestResolveUnionMergeRules(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV1, thingV2)
	got, err := r.Resolve("acme/thing", 0, "thing_widget")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.MatchedVersions, []string{"1.4.0", "2.1.0"}) {
		t.Fatalf("MatchedVersions = %v", got.MatchedVersions)
	}
	attrs := got.Block.Attributes
	if !attrs["token"].Sensitive {
		t.Error("token: sensitive in v2 only must be OR-ed into the union")
	}
	if attrs["size"].Type != "string" || !attrs["size"].TypeConflict {
		t.Errorf("size: want highest-major type with TypeConflict, got %+v", attrs["size"])
	}
	if attrs["name"].TypeConflict {
		t.Error("name: identical types must not conflict")
	}
	if _, ok := attrs["legacy_name"]; !ok {
		t.Error("legacy_name from v1 must be added to the union")
	}
	rule := got.Block.BlockTypes["rule"]
	if rule.NestingMode != "set" || rule.Block.Attributes["cidr"].Type != "string" || rule.Block.Attributes["port"].Type != "number" {
		t.Errorf("rule block merge = %+v", rule)
	}
	if !got.Block.ContainsSensitive || !got.Block.ContainsWriteOnly {
		t.Error("union block must carry contains flags")
	}
	if !slices.Equal(got.SensitivePaths, []string{"settings.api_key", "token"}) {
		t.Errorf("SensitivePaths = %v", got.SensitivePaths)
	}
	if !slices.Equal(got.WriteOnlyPaths, []string{"secret_wo"}) {
		t.Errorf("WriteOnlyPaths = %v", got.WriteOnlyPaths)
	}
	if !attrs["settings"].ContainsSensitive {
		t.Error("settings must report ContainsSensitive")
	}
	// metadata identity merge: namespace added, top-level name wins.
	if got.Attributes["namespace"].Type != "string" || got.Attributes["name"].Type != "string" {
		t.Errorf("identity-merged Attributes = %+v", got.Attributes)
	}
	if !slices.Equal(got.IdentityKeys, []string{"name"}) {
		t.Errorf("IdentityKeys = %v", got.IdentityKeys)
	}
}

func TestResolveUnionIdentityOrderingAndRedaction(t *testing.T) {
	t.Parallel()
	lo := fixture{source: "acme/id", major: 1, version: "1.0.0", resources: map[string]string{
		"id_thing": `{"attributes":{"old_name":{"type":"string"},"zone_name":{"type":"string"},"secret_name":{"type":"string"}}}`,
	}}
	hi := fixture{source: "acme/id", major: 3, version: "3.0.0", resources: map[string]string{
		"id_thing": `{"attributes":{"zone_name":{"type":"string"},"new_name":{"type":"string"},"secret_name":{"type":"string","sensitive":true}}}`,
	}}
	r := mustLoad(t, lo, hi)
	got, err := r.Resolve("acme/id", 0, "id_thing")
	if err != nil {
		t.Fatal(err)
	}
	// Highest major first (new_name, zone_name), then new keys from v1
	// (old_name); secret_name is sensitive in v3 so it is dropped.
	if !slices.Equal(got.IdentityKeys, []string{"new_name", "zone_name", "old_name"}) {
		t.Fatalf("IdentityKeys = %v", got.IdentityKeys)
	}
	exact, err := r.Resolve("acme/id", 1, "id_thing")
	if err != nil || !slices.Equal(exact.IdentityKeys, []string{"old_name", "secret_name", "zone_name"}) {
		t.Fatalf("exact v1 IdentityKeys = %v, %v", exact.IdentityKeys, err)
	}
}

func TestMergeAttributeNestedTypes(t *testing.T) {
	t.Parallel()
	hi := AttributeSchema{NestedType: &NestedTypeSchema{NestingMode: "list", Attributes: map[string]AttributeSchema{"a": {Type: "string"}}}}
	lo := AttributeSchema{NestedType: &NestedTypeSchema{NestingMode: "set", Attributes: map[string]AttributeSchema{
		"a": {Type: "string", WriteOnly: true}, "b": {Type: "number"},
	}}, ContainsWriteOnly: true}
	got := mergeAttribute(copyAttribute(hi), lo)
	if !got.TypeConflict || got.NestedType.NestingMode != "list" || !got.ContainsWriteOnly {
		t.Fatalf("nested merge = %+v", got)
	}
	if !got.NestedType.Attributes["a"].WriteOnly || got.NestedType.Attributes["b"].Type != "number" {
		t.Fatalf("nested attrs = %+v", got.NestedType.Attributes)
	}
	empty := mergeAttribute(AttributeSchema{NestedType: &NestedTypeSchema{}}, lo)
	if len(empty.NestedType.Attributes) != 2 {
		t.Fatalf("merge into empty nested = %+v", empty.NestedType)
	}
	if !mergeAttribute(AttributeSchema{Type: "string"}, lo).TypeConflict {
		t.Fatal("type vs nested_type must conflict")
	}
	var dst BlockSchema
	mergeBlock(&dst, BlockSchema{
		Attributes: map[string]AttributeSchema{"x": {Type: "string"}},
		BlockTypes: map[string]BlockTypeSchema{"b": {NestingMode: "list"}},
	})
	if dst.Attributes["x"].Type != "string" || dst.BlockTypes["b"].NestingMode != "list" {
		t.Fatalf("merge into empty block = %+v", dst)
	}
}

func TestResolveReturnsIsolatedCopies(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV1, thingV2)
	for _, major := range []int{0, 2} {
		first, err := r.Resolve("acme/thing", major, "thing_widget")
		if err != nil {
			t.Fatal(err)
		}
		first.Block.Attributes["name"] = AttributeSchema{Type: "mutated"}
		first.Block.BlockTypes["rule"].Block.Attributes["port"] = AttributeSchema{Type: "mutated"}
		first.Block.Attributes["settings"].NestedType.Attributes["mode"] = AttributeSchema{Type: "mutated"}
		first.Attributes["name"] = AttributeSchema{Type: "mutated"}
		first.MatchedMajors[0] = 99
		first.IdentityKeys[0] = "mutated"
		second, err := r.Resolve("acme/thing", major, "thing_widget")
		if err != nil {
			t.Fatal(err)
		}
		if second.Block.Attributes["name"].Type != "string" ||
			second.Block.BlockTypes["rule"].Block.Attributes["port"].Type != "number" ||
			second.Block.Attributes["settings"].NestedType.Attributes["mode"].Type != "string" ||
			second.Attributes["name"].Type != "string" || second.MatchedMajors[0] == 99 ||
			second.IdentityKeys[0] != "name" {
			t.Fatalf("major %d: caller mutation leaked into the registry: %+v", major, second)
		}
	}
	typed := mustLoad(t, hashiAws)
	a, _ := typed.Resolve("hashicorp/aws", 5, "aws_s3_bucket")
	a.Block.Attributes["tags"].Type.([]any)[0] = "mutated"
	b, _ := typed.Resolve("hashicorp/aws", 5, "aws_s3_bucket")
	if b.Block.Attributes["tags"].Type.([]any)[0] != "map" {
		t.Fatal("type expression slice shared with caller")
	}
	if got := copyType(map[string]any{"a": []any{"string"}}).(map[string]any); got["a"].([]any)[0] != "string" {
		t.Fatal("copyType map")
	}
}

func TestRegistryConcurrentResolve(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV1, thingV2, otherThing, hashiAws)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := range 50 {
				major := (i + j) % 3
				if _, err := r.Resolve("acme/thing", major, "thing_widget"); err != nil {
					t.Error(err)
					return
				}
				_ = r.IsSensitiveAttribute("acme/thing", 0, "thing_widget", "settings.api_key")
				_ = r.HasAttribute("", 0, "aws_s3_bucket", "tags.Name")
			}
		}(i)
	}
	wg.Wait()
}
