// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import "testing"

var pathFixture = fixture{
	source: "acme/path", major: 1, version: "1.0.0",
	resources: map[string]string{"path_res": `{
	  "attributes":{
	    "name":{"type":"string"},
	    "tags":{"type":["map","string"]},
	    "blob":{"type":"dynamic"},
	    "password":{"type":"string","sensitive":true},
	    "conn":{"type":["object",{"host":"string"}],"write_only":true},
	    "rules":{"nested_type":{"nesting_mode":"list","attributes":{"key":{"type":"string","sensitive":true},"port":{"type":"number"}}}},
	    "labels":{"nested_type":{"nesting_mode":"map","attributes":{"value":{"type":"string"}}}},
	    "single":{"nested_type":{"nesting_mode":"single","attributes":{"inner":{"type":"string"}}}},
	    "hollow":{"nested_type":{"nesting_mode":"list"}}
	  },
	  "block_types":{
	    "ingress":{"nesting_mode":"list","block":{"attributes":{"cidr":{"type":"string"},"secret":{"type":"string","sensitive":true}}}},
	    "settings":{"nesting_mode":"single","block":{"attributes":{"mode":{"type":"string"}},
	      "block_types":{"deep":{"nesting_mode":"set","block":{"attributes":{"x":{"type":"bool"}}}}}}},
	    "envs":{"nesting_mode":"map","block":{"attributes":{"v":{"type":"string"}}}}
	  }}`},
}

func TestHasAttributeAndIsSensitivePaths(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, pathFixture)
	cases := []struct {
		path      string
		has       bool
		sensitive bool
	}{
		{"name", true, false},
		{"name.x", false, false},
		{"tags", true, false},
		{"tags.Environment", true, false},
		{"blob.any.depth", true, false},
		{"password", true, true},
		{"conn", true, true},
		{"conn.host", true, true},
		{"rules", true, true},
		{"rules.0", true, true},
		{"rules.0.key", true, true},
		{"rules.key", true, true},
		{"rules.1.port", true, false},
		{"rules.x.port", false, false},
		{"labels.some-key.value", true, false},
		{"single.inner", true, false},
		{"single.0.inner", false, false},
		{"hollow.0", true, false},
		{"hollow.x", false, false},
		{"ingress", true, true},
		{"ingress.0", true, true},
		{"ingress.0.cidr", true, false},
		{"ingress.2.secret", true, true},
		{"ingress.cidr", true, false},
		{"settings.mode", true, false},
		{"settings.0.mode", false, false},
		{"settings.deep.3.x", true, false},
		{"envs.prod.v", true, false},
		{"missing", false, false},
		{"", false, false},
		{"name..x", false, false},
		{"ingress.0.", false, false},
	}
	for _, tc := range cases {
		if got := r.HasAttribute("acme/path", 1, "path_res", tc.path); got != tc.has {
			t.Errorf("HasAttribute(%q) = %t, want %t", tc.path, got, tc.has)
		}
		if got := r.IsSensitiveAttribute("acme/path", 1, "path_res", tc.path); got != tc.sensitive {
			t.Errorf("IsSensitiveAttribute(%q) = %t, want %t", tc.path, got, tc.sensitive)
		}
	}
}

func TestQueriesOnMissingInputs(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, pathFixture, thingV1)
	if r.HasAttribute("acme/path", 1, "nope", "name") || r.IsSensitiveAttribute("acme/path", 1, "nope", "password") {
		t.Error("unknown type must report false")
	}
	if r.HasAttribute("bad source!", 1, "path_res", "name") || r.IsSensitiveAttribute("acme/path", -1, "path_res", "password") {
		t.Error("lookup errors must report false")
	}
	if !r.HasResourceType("acme/path", 0, "path_res") || r.HasResourceType("acme/path", 1, "thing_widget") {
		t.Error("HasResourceType precedence broken")
	}
	if r.HasResourceType("acme/path", -1, "path_res") {
		t.Error("negative major must report false")
	}
	if r.HasProvider("") || r.HasProvider("bad source!") || r.HasProvider("hashicorp/aws") || !r.HasProvider("acme/path") {
		t.Error("HasProvider broken")
	}
	if r.ProviderMajors("") != nil || r.ProviderMajors("hashicorp/aws") != nil || r.ProviderMajors("bad source!") != nil {
		t.Error("ProviderMajors must be nil for unknown sources")
	}
	if !r.IsSensitiveAttribute("", 0, "path_res", "password") {
		t.Error("empty source must scan providers")
	}
}

func TestSkipsIndex(t *testing.T) {
	t.Parallel()
	if !skipsIndex("list", "3") || skipsIndex("list", "x") || !skipsIndex("set", "0") ||
		!skipsIndex("map", "anything") || skipsIndex("single", "0") || skipsIndex("", "0") {
		t.Fatal("skipsIndex rules broken")
	}
}
