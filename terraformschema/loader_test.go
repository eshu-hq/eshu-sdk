// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const twoProviderDoc = `{"format_version":"1.0","provider_schemas":{
 "registry.terraform.io/hashicorp/kubernetes":{"resource_schemas":{
   "kubernetes_deployment":{"block":{"attributes":{"id":{"type":"string"},"wait":{"type":"bool"}},
     "block_types":{"metadata":{"nesting_mode":"list","block":{"attributes":{"name":{"type":"string"},
       "namespace":{"type":"string"},"id":{"type":"number"}}}}}}}},
   "data_source_schemas":{"kubernetes_secret":{"block":{"attributes":{"data":{"type":["map","string"],"sensitive":true}}}}}},
 "registry.terraform.io/hashicorp/aws":{"resource_schemas":{
   "aws_db_instance":{"block":{"attributes":{"identifier":{"type":"string"},"password":{"type":"string","sensitive":true},
     "password_wo":{"type":"string","write_only":true}}}}}}}}`

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadProviderSchemaPlainAndGzip(t *testing.T) {
	t.Parallel()
	for _, p := range []string{
		writeTemp(t, "two.json", []byte(twoProviderDoc)),
		writeTemp(t, "two.json.gz", gzipBytes(t, []byte(twoProviderDoc))),
	} {
		info, err := LoadProviderSchema(p)
		if err != nil {
			t.Fatalf("LoadProviderSchema(%s): %v", p, err)
		}
		if info.ProviderKey != "registry.terraform.io/hashicorp/aws" || info.ProviderName != "aws" {
			t.Fatalf("provider key/name = %q/%q", info.ProviderKey, info.ProviderName)
		}
		if strings.Join(info.ProviderKeys, ",") != "registry.terraform.io/hashicorp/aws,registry.terraform.io/hashicorp/kubernetes" {
			t.Fatalf("ProviderKeys = %v", info.ProviderKeys)
		}
		if info.FormatVersion != "1.0" || info.ResourceCount() != 2 || info.DataSourceCount() != 1 {
			t.Fatalf("format/counts = %s %d %d", info.FormatVersion, info.ResourceCount(), info.DataSourceCount())
		}
		deploy := info.ResourceTypes["kubernetes_deployment"]
		if deploy["name"].Type != "string" || deploy["namespace"].Type != "string" {
			t.Fatalf("metadata attributes not merged: %+v", deploy)
		}
		if deploy["id"].Type != "string" {
			t.Fatalf("top-level id must win over metadata id: %+v", deploy["id"])
		}
		db := info.ProviderResourceTypes["registry.terraform.io/hashicorp/aws"]["aws_db_instance"]
		if !db["password"].Sensitive || !db["password_wo"].WriteOnly || db["identifier"].Sensitive {
			t.Fatalf("redaction flags lost: %+v", db)
		}
		secret := info.ProviderDataSourceTypes["registry.terraform.io/hashicorp/kubernetes"]["kubernetes_secret"]
		if !secret["data"].Sensitive || !info.DataSourceTypes["kubernetes_secret"]["data"].Sensitive {
			t.Fatalf("data source sensitive flag lost: %+v", secret)
		}
		// ResourceTypes and ProviderResourceTypes are independent copies.
		info.ResourceTypes["aws_db_instance"]["identifier"] = AttributeSchema{Type: "mutated"}
		if db["identifier"].Type != "string" {
			t.Fatal("ResourceTypes shares maps with ProviderResourceTypes")
		}
	}
}

func TestLoadProviderSchemaNilCases(t *testing.T) {
	t.Parallel()
	info, err := LoadProviderSchema(filepath.Join(t.TempDir(), "missing.json"))
	if info != nil || err != nil {
		t.Fatalf("missing file = %v, %v; want nil, nil", info, err)
	}
	empty := writeTemp(t, "empty.json", []byte(`{"format_version":"1.0","provider_schemas":{}}`))
	info, err = LoadProviderSchema(empty)
	if info != nil || err != nil {
		t.Fatalf("empty provider_schemas = %v, %v; want nil, nil", info, err)
	}
	unknown := writeTemp(t, "nofmt.json", []byte(`{"provider_schemas":{"a/b":{}}}`))
	info, err = LoadProviderSchema(unknown)
	if err != nil || info.FormatVersion != "unknown" || info.ResourceCount() != 0 {
		t.Fatalf("no format_version = %+v, %v", info, err)
	}
	var nilInfo *ProviderSchemaInfo
	if nilInfo.ResourceCount() != 0 || nilInfo.DataSourceCount() != 0 {
		t.Fatal("nil info counts must be zero")
	}
}

func TestLoadProviderSchemaErrors(t *testing.T) {
	t.Parallel()
	for name, data := range map[string][]byte{
		"bad.json":      []byte("{"),
		"bad.json.gz":   []byte("not gzip"),
		"trunc.json.gz": gzipBytes(t, []byte(`{"provider_schemas":`)),
		"trail.json":    []byte(`{"provider_schemas":{"a/b":{}}} junk`),
	} {
		if _, err := LoadProviderSchema(writeTemp(t, name, data)); err == nil {
			t.Errorf("LoadProviderSchema(%s) accepted malformed input", name)
		}
	}
	if _, err := LoadProviderSchema(t.TempDir()); err == nil {
		t.Error("LoadProviderSchema(dir) accepted a directory")
	}
}

func TestLoadProviderSchemaFromFS(t *testing.T) {
	t.Parallel()
	fsys := fstest.MapFS{
		"two.json.gz": {Data: gzipBytes(t, []byte(twoProviderDoc))},
		"bad.json":    {Data: []byte("{")},
		"dir/x.json":  {Data: []byte(twoProviderDoc)},
	}
	info, err := LoadProviderSchemaFromFS(fsys, "two.json.gz")
	if err != nil || info.ResourceCount() != 2 {
		t.Fatalf("LoadProviderSchemaFromFS = %+v, %v", info, err)
	}
	info, err = LoadProviderSchemaFromFS(fsys, "missing.json")
	if info != nil || err != nil {
		t.Fatalf("missing = %v, %v", info, err)
	}
	if _, err := LoadProviderSchemaFromFS(fsys, "bad.json"); err == nil {
		t.Fatal("malformed JSON accepted")
	}
	if _, err := LoadProviderSchemaFromFS(fsys, "dir"); err == nil {
		t.Fatal("directory accepted")
	}
	if _, err := LoadProviderSchemaFromFS(nil, "x"); err == nil {
		t.Fatal("nil fs accepted")
	}
}

func TestDecodeDocumentRefusesOversizedInput(t *testing.T) {
	t.Parallel()
	big := bytes.Repeat([]byte(" "), maxDecompressedBytes+16)
	if _, err := decodeDocument(gzipBytes(t, big), "big.json.gz"); err == nil ||
		!strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversized document err = %v", err)
	}
}

func TestEmbeddedBundlesLoadThroughPerFileAPI(t *testing.T) {
	t.Parallel()
	info, err := LoadProviderSchemaFromFS(EmbeddedSchemasFS(), "hashicorp.aws.v5.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if info.ProviderKey != "registry.terraform.io/hashicorp/aws" || info.ResourceCount() < 1500 {
		t.Fatalf("aws v5 info = %s %d", info.ProviderKey, info.ResourceCount())
	}
	if !info.ResourceTypes["aws_db_instance"]["password"].Sensitive {
		t.Fatal("aws_db_instance.password must be sensitive in the embedded v5 bundle")
	}
	if got := InferIdentityKeys(info.ResourceTypes["aws_s3_bucket"]); len(got) != 1 || got[0] != "bucket" {
		t.Fatalf("aws_s3_bucket identity = %v", got)
	}
}
