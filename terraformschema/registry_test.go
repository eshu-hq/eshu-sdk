// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

func TestLoadFromFSIndexedHappyPath(t *testing.T) {
	t.Parallel()
	r := mustLoad(t, thingV2, hashiAws, thingV1, otherThing)
	if got := r.Sources(); !slices.Equal(got, []string{"acme/thing", "hashicorp/aws", "other/thing"}) {
		t.Fatalf("Sources = %v", got)
	}
	if got := r.ProviderMajors("acme/thing"); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("ProviderMajors = %v", got)
	}
	want := []string{"aws_s3_bucket", "thing_new_only", "thing_old_only", "thing_widget"}
	if got := r.ResourceTypes(); !slices.Equal(got, want) {
		t.Fatalf("ResourceTypes = %v", got)
	}
	// Returned slices are copies.
	r.Sources()[0] = "mutated"
	if r.Sources()[0] != "acme/thing" {
		t.Fatal("Sources leaked internal slice")
	}
}

func mutateFS(t *testing.T, fn func(fsys fstest.MapFS)) error {
	t.Helper()
	fsys := buildFS(t, thingV1, thingV2)
	fn(fsys)
	_, err := LoadFromFS(fsys)
	return err
}

func TestLoadFromFSIndexedFailsClosed(t *testing.T) {
	t.Parallel()
	v1 := "acme.thing.v1.json.gz"
	cases := map[string]func(fsys fstest.MapFS){
		"unlisted gz file": func(f fstest.MapFS) {
			f["acme.thing.v3.json.gz"] = f[v1]
		},
		"unlisted json file": func(f fstest.MapFS) {
			f["extra.json"] = &fstest.MapFile{Data: []byte("{}")}
		},
		"listed file missing": func(f fstest.MapFS) { delete(f, v1) },
		"sha mismatch": func(f fstest.MapFS) {
			f[v1] = &fstest.MapFile{Data: append(slices.Clone(f[v1].Data), 0)}
		},
		"corrupt index": func(f fstest.MapFS) {
			f[bundle.IndexFile] = &fstest.MapFile{Data: []byte("[")}
		},
		"wrong provider in bundle": func(f fstest.MapFS) {
			swapBundle(t, f, v1, fixture{
				source: "acme/thing", major: 1, version: "1.4.0", key: "registry.terraform.io/acme/other",
				resources: map[string]string{"x": `{}`},
			})
		},
		"aliased provider in bundle": func(f fstest.MapFS) {
			swapBundle(t, f, v1, fixture{source: "acme/thing", major: 1, version: "1.4.0", key: "registry.terraform.io/snowflake-labs/snowflake"})
		},
		"bad provider key": func(f fstest.MapFS) {
			swapBundle(t, f, v1, fixture{source: "acme/thing", major: 1, version: "1.4.0", key: "not a key"})
		},
		"count mismatch": func(f fstest.MapFS) {
			swapBundle(t, f, v1, fixture{
				source: "acme/thing", major: 1, version: "1.4.0",
				resources: map[string]string{"only_one": `{}`},
			})
		},
		"corrupt gzip listed with matching sha": func(f fstest.MapFS) {
			setBundleBytes(t, f, v1, []byte("not gzip"))
		},
		"two providers in one bundle": func(f fstest.MapFS) {
			doc := `{"provider_schemas":{"registry.terraform.io/acme/thing":{},"registry.terraform.io/acme/x":{}}}`
			gz, _ := bundle.EncodeGzip([]byte(doc))
			setBundleBytes(t, f, v1, gz)
		},
	}
	for name, fn := range cases {
		if err := mutateFS(t, fn); err == nil {
			t.Errorf("%s: LoadFromFS succeeded, want error", name)
		}
	}
}

// swapBundle replaces file's bytes with f's packaging but keeps the index
// entry's identity, re-pinning only the checksum so later checks are reached.
func swapBundle(t *testing.T, fsys fstest.MapFS, file string, f fixture) {
	t.Helper()
	res, err := bundle.Slim(strings.NewReader(string(rawSchemaDoc(t, f))))
	if err != nil {
		t.Fatal(err)
	}
	gz, err := bundle.EncodeGzip(res.JSON)
	if err != nil {
		t.Fatal(err)
	}
	setBundleBytes(t, fsys, file, gz)
}

func setBundleBytes(t *testing.T, fsys fstest.MapFS, file string, data []byte) {
	t.Helper()
	entries, err := bundle.ParseIndex(fsys[bundle.IndexFile].Data)
	if err != nil {
		t.Fatal(err)
	}
	for i := range entries {
		if entries[i].File == file {
			entries[i].SHA256 = bundle.Checksum(data)
		}
	}
	index, err := bundle.MarshalIndex(entries)
	if err != nil {
		t.Fatal(err)
	}
	fsys[file] = &fstest.MapFile{Data: data}
	fsys[bundle.IndexFile] = &fstest.MapFile{Data: index}
}

func TestLoadFromFSUnindexedLegacyDirectory(t *testing.T) {
	t.Parallel()
	gz := func(f fixture) []byte {
		g, err := bundle.EncodeGzip(rawSchemaDoc(t, f))
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	fsys := fstest.MapFS{
		"aws-5.100.0.json.gz":         {Data: gz(hashiAws)},
		"thing.json":                  {Data: rawSchemaDoc(t, thingV2)},
		"acme.thing.v1.json.gz":       {Data: gz(thingV1)},
		"snowflake-1.0.0.json":        {Data: rawSchemaDoc(t, fixture{source: "x/y", key: "registry.terraform.io/snowflake-labs/snowflake", resources: map[string]string{"snowflake_db": `{}`}})},
		"README.md":                   {Data: []byte("ignored")},
		"nested/hashicorp-1.0.0.json": {Data: []byte("{")},
	}
	r, err := LoadFromFS(fsys)
	if err != nil {
		t.Fatalf("LoadFromFS legacy: %v", err)
	}
	if got := r.ProviderMajors("hashicorp/aws"); !slices.Equal(got, []int{5}) {
		t.Fatalf("aws majors = %v", got)
	}
	if got := r.ProviderMajors("acme/thing"); !slices.Equal(got, []int{0, 1}) {
		t.Fatalf("acme/thing majors = %v (unversioned thing.json is major 0)", got)
	}
	if !r.HasResourceType("snowflakedb/snowflake", 0, "snowflake_db") {
		t.Fatal("legacy Snowflake-Labs bundle must serve under its successor")
	}
	res, err := r.Resolve("hashicorp/aws", 5, "aws_s3_bucket")
	if err != nil || res.Mode != ResolutionExact || res.MatchedVersions[0] != "5.100.0" {
		t.Fatalf("legacy exact resolve = %+v, %v", res, err)
	}
}

func TestLoadFromFSUnindexedFailsClosed(t *testing.T) {
	t.Parallel()
	doc := rawSchemaDoc(t, hashiAws)
	cases := map[string]fstest.MapFS{
		"no files":       {"README.md": {Data: []byte("x")}},
		"corrupt gzip":   {"aws-5.0.0.json.gz": {Data: []byte("nope")}},
		"corrupt json":   {"aws-5.0.0.json": {Data: []byte("{")}},
		"empty provider": {"aws-5.0.0.json": {Data: []byte(`{"provider_schemas":{}}`)}},
		"duplicate major": {
			"aws-5.0.0.json": {Data: doc},
			"aws-5.1.0.json": {Data: doc},
		},
		"bad provider key": {"x.json": {Data: []byte(`{"provider_schemas":{"bad key":{}}}`)}},
		"bundle name mismatch": {
			"hashicorp.google.v5.json.gz": {Data: gzipBytes(t, doc)},
		},
		"bundle name two providers": {
			"hashicorp.aws.v5.json.gz": {Data: gzipBytes(t, []byte(twoProviderDoc))},
		},
	}
	for name, fsys := range cases {
		if _, err := LoadFromFS(fsys); err == nil {
			t.Errorf("%s: LoadFromFS succeeded, want error", name)
		}
	}
	if _, err := LoadFromFS(nil); err == nil {
		t.Error("nil fs accepted")
	}
}

func TestLoadFromDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, f := range buildFS(t, thingV1, hashiAws) {
		if err := os.WriteFile(filepath.Join(dir, name), f.Data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := LoadFromDir(dir)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if !r.HasProvider("hashicorp/aws") {
		t.Fatal("hashicorp/aws missing")
	}
	if _, err := LoadFromDir(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("missing dir accepted")
	}
	if _, err := LoadFromDir(filepath.Join(dir, "hashicorp.aws.v5.json.gz")); err == nil {
		t.Fatal("file accepted as dir")
	}
}

func TestDefaultIsCachedAndLoadEmbeddedIsFresh(t *testing.T) {
	t.Parallel()
	a, err := Default()
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	b, _ := Default()
	if a != b {
		t.Fatal("Default must return the cached registry")
	}
	c, err := LoadEmbedded()
	if err != nil || c == a {
		t.Fatalf("LoadEmbedded = %p, %v; want a fresh registry", c, err)
	}
}
